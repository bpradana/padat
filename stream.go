package padat

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"sync"
)

var header = [6]byte{'P', 'A', 'D', 'T', 1, 0}
var legacyHeader = [6]byte{'E', 'V', 'C', 0, 1, 0}
var crcTable = crc32.MakeTable(crc32.Castagnoli)

// EncodeStats counts search work without persisting encoder-dependent telemetry.
type EncodeStats struct {
	Blocks           uint64
	SearchIterations uint64
	Generations      uint64
	PeakDiversity    uint64
	Workers          int
}

// Stats describes verified container data. Logical byte totals describe
// decoded programs. Physical byte totals account for the entire stored file.
type Stats struct {
	Format                                   string
	Version                                  byte
	OriginalBytes                            uint64
	StoredBytes                              uint64
	Blocks                                   uint64
	RawBlocks                                uint64
	ProgramBlocks                            uint64
	PredictiveBlocks                         uint64
	TransformBlocks                          uint64
	DictionaryBlocks                         uint64
	StructuredPayloadBytes                   uint64
	Matches, RepeatDistances, HistoryMatches uint64
	EntropyBlocks                            uint64
	MinBlock                                 uint64
	MaxBlock                                 uint64
	MetadataBytes                            uint64
	EntropyOverheadBytes                     uint64
	EntropyPayloadBytes                      uint64
	RawPayloadBytes                          uint64
	ProgramPayloadBytes                      uint64
	ParentBytes                              uint64
	ResidualBytes                            uint64
	InstructionBytes                         uint64
	Instructions                             map[string]uint64
	Codecs                                   map[string]uint64
	SHA256                                   string
	Ratio                                    float64
}

type checkedReader struct {
	ctx context.Context
	r   io.Reader
}

func (r checkedReader) Read(b []byte) (int, error) {
	for range 100 {
		if err := r.ctx.Err(); err != nil {
			return 0, err
		}
		n, err := r.r.Read(b)
		if n < 0 || n > len(b) {
			return 0, ErrFormat
		}
		if n != 0 || err != nil || len(b) == 0 {
			return n, err
		}
	}
	return 0, io.ErrNoProgress
}

func write(ctx context.Context, w io.Writer, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func segmentSize(r *bufio.Reader, c Config) (int, error) {
	if c.FixedBlocks || c.BlockSize < 2*minBlockSize {
		return c.BlockSize, nil
	}
	sample, err := r.Peek(minBlockSize)
	if err != nil && err != io.EOF {
		return 0, err
	}
	if len(sample) < minBlockSize {
		return c.BlockSize, nil
	}
	e := entropyBits(histogram(sample), len(sample))
	if c.usesDictionary() {
		if e >= 7.82 && c.Mode != "extreme" {
			return c.BlockSize / 2, nil
		}
		return c.BlockSize, nil
	}
	if e >= 4.8 && e < 7.85 {
		return c.BlockSize / 2, nil
	}
	return c.BlockSize, nil
}

type blockWork struct {
	data    []byte
	buffer  []byte
	prefix  int
	rolling rollingView
	program []byte
	index   uint64
	result  compressedBlock
	scratch matchWorkspace // Retained until this slot is written in input order.
	err     error
	done    chan struct{}
}

// retainHistory keeps the newest tail and is called in input order.
func retainHistory(history, data []byte) []byte {
	limit := cap(history)
	if limit == 0 {
		return history
	}
	if len(data) >= limit {
		return append(history[:0], data[len(data)-limit:]...)
	}
	keep := min(len(history), limit-len(data))
	copy(history[:keep], history[len(history)-keep:])
	return append(history[:keep], data...)
}

// Compress writes one Padat member and returns any input, output or context error.
func Compress(ctx context.Context, w io.Writer, r io.Reader, config Config) error {
	_, err := CompressWithStats(ctx, w, r, config)
	return err
}

// CompressWithStats is Compress with search instrumentation.
func CompressWithStats(ctx context.Context, w io.Writer, r io.Reader, config Config) (EncodeStats, error) {
	var stats EncodeStats
	c, err := config.normalized()
	if err != nil {
		return stats, err
	}
	stats.Workers = c.Workers
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	prefix := header
	window := 0
	if c.usesDictionary() && !c.NoHistory {
		window = c.WindowSize
		prefix[5] = 1
	}
	if c.InterleavedEntropy || c.PackedCommands {
		prefix[5] |= 2
	}
	if c.WordEntropy {
		prefix[5] |= 4
	}
	if err := write(ctx, w, prefix[:]); err != nil {
		return stats, err
	}
	input := bufio.NewReaderSize(checkedReader{ctx, r}, minBlockSize)
	digest := sha256.New()
	var total, index uint64
	work := make(chan *blockWork, c.Workers)
	slots := make([]blockWork, c.Workers)
	var history []byte
	single := c.Workers == 1
	if !single {
		history = make([]byte, 0, window)
	}
	var rolling *rollingIndex
	var group sync.WaitGroup
	for i := range slots {
		slots[i].buffer = make([]byte, c.BlockSize+window)
		slots[i].data = slots[i].buffer[window:]
		slots[i].done = make(chan struct{}, 1)
		group.Go(func() {
			for job := range work {
				if c.usesDictionary() || c.Strategy == BlockSort || c.Strategy == Prediction {
					job.scratch.rolling = job.rolling
					view := job.buffer[window-job.prefix : window+len(job.data)]
					job.result, job.err = selectAdaptive(ctx, c, view, job.prefix, job.program, &job.scratch)
				} else {
					job.result, job.err = selectBlock(ctx, c, job.data, job.index)
				}
				job.done <- struct{}{}
			}
		})
	}
	defer func() { cancel(); close(work); group.Wait() }()
	eof := false
	for !eof {
		used := 0
		for i := range slots {
			if err := ctx.Err(); err != nil {
				return stats, err
			}
			n, err := segmentSize(input, c)
			if err != nil {
				return stats, err
			}
			slot := &slots[i]
			n, err = io.ReadFull(input, slot.data[:n])
			switch err {
			case io.EOF, io.ErrUnexpectedEOF:
				eof = true
			case nil:
			default:
				return stats, err
			}
			if n != 0 {
				if uint64(n) > ^uint64(0)-total {
					return stats, ErrLimit
				}
				slot.data = slot.data[:n]
				if !single {
					slot.prefix = len(history)
					copy(slot.buffer[window-slot.prefix:window], history)
				}
				slot.program = nil
				if c.Strategy == Adaptive {
					slot.program = adaptiveProgram(slot.data)
				}
				slot.rolling = rollingView{}
				if c.rollingHistory && (len(slot.program) == 0 || len(slot.program) > 12) {
					if rolling == nil {
						rolling = newRollingIndex(c.BlockSize, window, c.Workers, c.rollingHashBits(slot.data), max(4, c.MatchKeyBytes))
					}
					view := slot.buffer[window-slot.prefix : window+n]
					slot.rolling = rolling.add(view, slot.prefix, total)
				}
				history = retainHistory(history, slot.data)
				slot.index = index
				index++
				total += uint64(n)
				_, _ = digest.Write(slot.data)
				work <- slot
				used++
			}
			if eof {
				break
			}
		}
		for i := range used {
			slot := &slots[i]
			<-slot.done
			if slot.err != nil {
				return stats, slot.err
			}
			if err := writeBlock(ctx, w, slot.data, slot.result); err != nil {
				return stats, err
			}
			stats.Blocks++
			stats.SearchIterations += slot.result.stats.iterations
			stats.Generations += slot.result.stats.generations
			stats.PeakDiversity = max(stats.PeakDiversity, slot.result.stats.diversity)
			if single && window > 0 {
				end := window + len(slot.data)
				slot.prefix = min(window, slot.prefix+len(slot.data))
				copy(slot.buffer[window-slot.prefix:window], slot.buffer[end-slot.prefix:end])
			}
			slot.data = slot.data[:c.BlockSize]
			slot.result = compressedBlock{}
		}
	}
	trailer := binary.AppendUvarint([]byte{0}, total)
	return stats, write(ctx, w, digest.Sum(trailer))
}

func writeBlock(ctx context.Context, w io.Writer, source []byte, b compressedBlock) error {
	var frame [32]byte
	meta := appendInt(frame[:0], len(source))
	meta = append(meta, b.kind|b.codec<<1)
	payload := len(b.data)
	if b.codec != plain {
		payload += intSize(b.logical)
	}
	meta = appendInt(meta, payload)
	meta = binary.LittleEndian.AppendUint32(meta, crc32.Checksum(source, crcTable))
	if b.codec != plain {
		meta = appendInt(meta, b.logical)
	}
	if err := write(ctx, w, meta); err != nil {
		return err
	}
	return write(ctx, w, b.data)
}

// Decompress verifies one complete Padat or legacy EVC member while streaming its blocks to w.
// A final checksum or trailing-data failure can occur after writes to w.
func Decompress(ctx context.Context, w io.Writer, r io.Reader, options DecodeOptions) error {
	_, err := readContainer(ctx, w, r, options, false)
	return err
}

// Inspect fully verifies a member and reports program and container accounting.
func Inspect(ctx context.Context, r io.Reader, options DecodeOptions) (Stats, error) {
	return readContainer(ctx, io.Discard, r, options, true)
}

func readContainer(ctx context.Context, w io.Writer, r io.Reader, options DecodeOptions, inspect bool) (Stats, error) {
	var stats Stats
	o, err := options.normalized()
	if err != nil {
		return stats, err
	}
	input := bufio.NewReader(checkedReader{ctx, r})
	full := func(b []byte) error {
		_, err := io.ReadFull(input, b)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return fmt.Errorf("%w: truncated stream", ErrFormat)
		}
		return err
	}
	readInt := func() (uint64, int, error) {
		n, size, err := readVar(input)
		if err != nil && ctx.Err() != nil {
			return 0, 0, ctx.Err()
		}
		return n, size, err
	}
	var prefix [6]byte
	if err := full(prefix[:]); err != nil {
		return stats, err
	}
	legacy := prefix == legacyHeader
	flags := prefix[5]
	prefix[5] = 0
	if !legacy && (prefix != header || flags&^byte(7) != 0) {
		return stats, fmt.Errorf("%w: unsupported magic, version or flags", ErrFormat)
	}
	stats.Format, stats.Version = "PADT", prefix[4]
	if legacy {
		stats.Format = "EVC"
	}
	var history decodedHistory
	if !legacy && flags&1 != 0 {
		history.data = make([]byte, MaxWindowSize)
	}
	stats.MetadataBytes = uint64(len(header))
	if inspect {
		stats.Instructions = make(map[string]uint64)
		stats.Codecs = make(map[string]uint64)
	}
	digest := sha256.New()
	decoder := decodeWorkspace{interleaved: !legacy && flags&2 != 0, wordEntropy: !legacy && flags&4 != 0}
	for {
		u, nBytes, err := readInt()
		if err != nil {
			return stats, err
		}
		stats.MetadataBytes += uint64(nBytes)
		if u == 0 {
			break
		}
		if u > uint64(o.MaxBlock) || u > o.MaxOutput-stats.OriginalBytes {
			return stats, ErrLimit
		}
		n := int(u)
		var tag [1]byte
		if err := full(tag[:]); err != nil {
			return stats, err
		}
		packedDictionary := !legacy && flags&2 != 0 && tag[0] == lzPackedTag
		dictionaryBlock := !legacy && tag[0] == lzTag || packedDictionary
		transformBlock := !legacy && tag[0] == transformTag
		predictiveBlock := !legacy && tag[0] == predictorTag
		if tag[0] > 7 && !dictionaryBlock && !transformBlock && !predictiveBlock {
			return stats, ErrFormat
		}
		codec, kind := tag[0]>>1, tag[0]&1
		stored, lenBytes, err := readInt()
		if err != nil {
			return stats, err
		}
		if stored == 0 || stored > u || !dictionaryBlock && !transformBlock && !predictiveBlock && codec == plain && kind == 0 && stored != u {
			return stats, ErrFormat
		}
		var check [4]byte
		if err := full(check[:]); err != nil {
			return stats, err
		}
		stats.MetadataBytes += uint64(5 + lenBytes)
		decoder.payload = resize(decoder.payload, int(stored))
		payload := decoder.payload
		if err := full(payload); err != nil {
			return stats, err
		}
		logical := payload
		if dictionaryBlock {
			stats.DictionaryBlocks++
			logical, err = decoder.decodeLZ(ctx, payload, history.view(), n, &stats, packedDictionary)
			if err != nil {
				return stats, fmt.Errorf("dictionary block %d: %w", stats.Blocks, err)
			}
		} else if predictiveBlock {
			stats.PredictiveBlocks++
			logical, err = decoder.decodePlanes(ctx, payload, n, &stats)
			if err != nil {
				return stats, fmt.Errorf("predictive block %d: %w", stats.Blocks, err)
			}
		} else if transformBlock {
			stats.TransformBlocks++
			logical, err = decodeTransform(ctx, payload, n, &stats)
			if err != nil {
				return stats, fmt.Errorf("transform block %d: %w", stats.Blocks, err)
			}
		} else if codec != plain {
			c := cursor{data: payload}
			limit := n
			if kind == 1 {
				limit = 2*n + 64
			}
			length := c.u(limit)
			if c.bad || length == 0 || kind == 0 && length != n {
				return stats, ErrFormat
			}
			encoded := payload[c.pos:]
			stats.EntropyOverheadBytes += uint64(c.pos)
			if codec == ans || codec == arithmetic {
				modelCursor := cursor{data: encoded}
				if _, ok := readModel(&modelCursor); !ok {
					return stats, ErrFormat
				}
				modelSize := modelCursor.pos
				if codec == ans {
					modelSize += 4
				} else {
					modelCursor.u(len(encoded) * 8)
					modelSize = modelCursor.pos
				}
				if modelSize >= len(encoded) && codec == arithmetic || modelSize > len(encoded) {
					return stats, ErrFormat
				}
				stats.EntropyOverheadBytes += uint64(modelSize)
				stats.EntropyPayloadBytes += uint64(len(encoded) - modelSize)
			} else {
				stats.EntropyPayloadBytes += uint64(len(encoded))
			}
			logical, err = decodeEntropy(codec, encoded, length)
			if err != nil {
				return stats, err
			}
			stats.EntropyBlocks++
			if inspect {
				stats.Codecs[[...]string{"plain", "huffman", "ans", "arithmetic"}[codec]]++
			}
		} else if kind == 0 {
			stats.RawPayloadBytes += stored
		} else {
			stats.ProgramPayloadBytes += stored
		}
		out := logical
		if kind == 1 && !transformBlock && !dictionaryBlock {
			stats.ProgramBlocks++
			var ps programStats
			var measure *programStats
			if inspect {
				measure = &ps
			}
			out, err = execute(ctx, logical, n, measure)
			if err != nil {
				return stats, fmt.Errorf("block %d: %w", stats.Blocks, err)
			}
			if inspect {
				stats.ParentBytes += uint64(ps.parent)
				stats.ResidualBytes += uint64(ps.residual)
				stats.InstructionBytes += uint64(ps.instructions)
				for i, count := range ps.counts {
					if count != 0 {
						stats.Instructions[opNames[i]] += count
					}
				}
			}
		} else if !dictionaryBlock && !transformBlock && !predictiveBlock {
			stats.RawBlocks++
		}
		if crc32.Checksum(out, crcTable) != binary.LittleEndian.Uint32(check[:]) {
			return stats, fmt.Errorf("block %d: %w", stats.Blocks, ErrIntegrity)
		}
		if err := write(ctx, w, out); err != nil {
			return stats, err
		}
		_, _ = digest.Write(out)
		history.add(out)
		stats.OriginalBytes += u
		stats.Blocks++
		if stats.MinBlock == 0 || u < stats.MinBlock {
			stats.MinBlock = u
		}
		stats.MaxBlock = max(stats.MaxBlock, u)
	}
	total, trailerBytes, err := readInt()
	if err != nil {
		return stats, err
	}
	var expected [sha256.Size]byte
	if err := full(expected[:]); err != nil {
		return stats, err
	}
	if total != stats.OriginalBytes || !bytes.Equal(expected[:], digest.Sum(nil)) {
		return stats, ErrIntegrity
	}
	if _, err := input.ReadByte(); err != io.EOF {
		if err != nil {
			return stats, err
		}
		return stats, fmt.Errorf("%w: trailing bytes", ErrFormat)
	}
	stats.SHA256 = hex.EncodeToString(expected[:])
	stats.MetadataBytes += uint64(trailerBytes + sha256.Size)
	stats.StoredBytes = stats.MetadataBytes + stats.EntropyOverheadBytes + stats.EntropyPayloadBytes + stats.RawPayloadBytes + stats.ProgramPayloadBytes + stats.StructuredPayloadBytes
	if stats.OriginalBytes > 0 {
		stats.Ratio = float64(stats.StoredBytes) / float64(stats.OriginalBytes)
	}
	return stats, nil
}

// Analysis summarizes a stream using a frequency table and one read buffer.
type Analysis struct {
	Bytes              uint64
	ShannonBitsPerByte float64
	DistinctBytes      int
	MostFrequentByte   byte
	MostFrequentCount  uint64
	AdjacentEqual      uint64
}

func Analyze(ctx context.Context, r io.Reader) (Analysis, error) {
	var result Analysis
	var counts [256]uint64
	var buf [32 << 10]byte
	var previous byte
	input := checkedReader{ctx, r}
	for {
		n, err := input.Read(buf[:])
		for _, b := range buf[:n] {
			if result.Bytes != 0 && b == previous {
				result.AdjacentEqual++
			}
			counts[b]++
			previous = b
			result.Bytes++
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return result, err
		}
	}
	for b, n := range counts {
		if n > 0 {
			result.DistinctBytes++
			p := float64(n) / float64(result.Bytes)
			result.ShannonBitsPerByte -= p * math.Log2(p)
		}
		if n > result.MostFrequentCount {
			result.MostFrequentCount = n
			result.MostFrequentByte = byte(b)
		}
	}
	return result, nil
}
