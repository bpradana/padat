//go:build densityoracle

package padat

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

type laneOpportunity struct {
	LZBlocks, FrameBytes              int
	Stored, Models, Envelope, Logical [4]int
	OrderZero, Contextual             [4]float64
}

func oracleOpportunity(out *laneOpportunity, frame []byte, b *lzBuffers, data []byte, prefix int, matches []lzMatch) {
	out.LZBlocks++
	out.FrameBytes += intSize(len(data)-prefix) + intSize(len(frame)) + 5
	stream := cursor{data: frame}
	for i, bytes := range [...][]byte{b.commands, b.literals, b.offsets, b.extra} {
		start := stream.pos
		code := stream.byte()
		size := stream.u(len(frame))
		logical := size
		if code != plain {
			logical = stream.u(MaxBlockSize + 16)
		}
		out.Envelope[i] += stream.pos - start
		out.Stored[i] += size
		out.Logical[i] += logical
		payload := stream.take(size)
		if code == ans || code == interleavedANS || code == wordANS {
			model := cursor{data: payload}
			readModel(&model)
			out.Models[i] += model.pos
		}
		if i == 3 {
			out.OrderZero[i] += float64(len(bytes) * 8)
			out.Contextual[i] += float64(len(bytes) * 8)
		} else {
			out.OrderZero[i] += entropyBits(histogram(bytes), len(bytes)) * float64(len(bytes))
		}
	}
	var literalContext [16][256]int
	var literalCount [16]int
	var distanceContext [16][256]int
	var distanceCount [16]int
	at := prefix
	for j := 0; j <= len(matches); j++ {
		stop := len(data)
		if j < len(matches) {
			stop = matches[j].at
			k := min(stop-at, 15)
			distanceContext[k][b.offsets[j]]++
			distanceCount[k]++
		}
		for i := at; i < stop; i++ {
			k := byte(0)
			if i > prefix {
				k = data[i-1] >> 4
			}
			literalContext[k][data[i]]++
			literalCount[k]++
		}
		if j < len(matches) {
			at = stop + matches[j].length
		}
	}
	out.Contextual[0] = out.OrderZero[0]
	for i := range 16 {
		out.Contextual[1] += entropyBits(literalContext[i], literalCount[i]) * float64(literalCount[i])
		out.Contextual[2] += entropyBits(distanceContext[i], distanceCount[i]) * float64(distanceCount[i])
	}
}

var oracleNames = [...]string{"balanced", "dense-greedy", "priced", "repriced", "bwt", "best-by-block"}

type oracleRow struct {
	Name        string
	Bytes       int
	Stored      map[string]int
	Seconds     float64
	Opportunity laneOpportunity
}

func runDensityOracle(t *testing.T, path string, sample, depth, window int) oracleRow {
	t.Helper()
	start := time.Now()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if sample > 0 && len(data) > sample {
		// Fit the same number of bytes from the beginning of every file.
		data = data[:sample]
	}
	row := oracleRow{Name: filepath.Base(path), Bytes: len(data), Stored: make(map[string]int)}
	cfg, err := (Config{Workers: 1, WindowSize: window}).normalized()
	if err != nil {
		t.Fatal(err)
	}
	var archives [len(oracleNames)]bytes.Buffer
	for i := range archives {
		archives[i].Write([]byte{'P', 'A', 'D', 'T', header[4], 7})
	}
	var baseline, dense matchWorkspace
	var index onlineIndex
	var parsed pricedParser
	var sorter transformWorkspace
	var coded lzBuffers
	reader := bufio.NewReaderSize(bytes.NewReader(data), minBlockSize)
	ctx := t.Context()
	for at := 0; at < len(data); {
		size, err := segmentSize(reader, cfg)
		if err != nil {
			t.Fatal(err)
		}
		size = min(size, len(data)-at)
		raw := data[at : at+size]
		if _, err := reader.Discard(size); err != nil {
			t.Fatal(err)
		}
		prefix := min(at, cfg.WindowSize)
		view := data[at-prefix : at+size]
		options := cfg.matchOptions(time.Time{})
		options.skipNoise = true
		program := adaptiveProgram(raw)
		baseline.online = true
		baseline.screenedRaw = false
		if len(program) == 0 || len(program) > 12 {
			baseline.matches, baseline.onlineVisits, baseline.screenedRaw = index.parse(ctx, baseline.matches[:0], view, prefix, uint64(at), options)
		}
		control, err := selectAdaptive(ctx, cfg, view, prefix, program, &baseline)
		if err != nil {
			t.Fatal(err)
		}
		var candidates [len(oracleNames)]compressedBlock
		for i := range candidates {
			candidates[i] = control
		}
		prefer := func(i int, kind byte, payload []byte) {
			if payload == nil {
				return
			}
			block := compressedBlock{kind: kind, data: payload, logical: len(payload)}
			if blockSizeOnDisk(size, block) < blockSizeOnDisk(size, candidates[i]) {
				candidates[i] = block
			}
		}
		if control.kind == lzTag {
			oracleOpportunity(&row.Opportunity, control.data, &baseline.streams, view, prefix, baseline.matches)
		}
		if len(control.data) >= size/64 && !baseline.screenedRaw {
			options.depth, options.historyStride, options.hashBits = depth, 1, 18
			m, _ := dense.parse(ctx, view, prefix, options)
			prefer(1, lzTag, coded.encode(nil, view, prefix, m, cfg))
			prices := pricesFromLanes(&coded)
			for i := 2; i <= 3; i++ {
				m, err := parsed.parse(ctx, view, prefix, cfg.WindowSize, depth, prices, time.Time{})
				if err != nil {
					t.Fatal(err)
				}
				prefer(i, lzTag, coded.encode(nil, view, prefix, m, cfg))
				prices = pricesFromLanes(&coded)
			}
			prefer(4, transformTag, sorter.encode(ctx, raw, cfg, time.Time{}))
		}
		for i := range len(candidates) - 1 {
			if blockSizeOnDisk(size, candidates[i]) < blockSizeOnDisk(size, candidates[5]) {
				candidates[5] = candidates[i]
			}
		}
		for i, frame := range candidates {
			if err := writeBlock(ctx, &archives[i], raw, frame); err != nil {
				t.Fatal(err)
			}
		}
		at += size
	}
	hash := sha256.Sum256(data)
	for i, name := range oracleNames {
		a := &archives[i]
		a.Write(binary.AppendUvarint([]byte{0}, uint64(len(data))))
		a.Write(hash[:])
		var decoded bytes.Buffer
		if err := Decompress(ctx, &decoded, bytes.NewReader(a.Bytes()), DecodeOptions{}); err != nil || !bytes.Equal(data, decoded.Bytes()) {
			t.Fatalf("%s/%s round trip: %v", path, name, err)
		}
		row.Stored[name] = a.Len()
	}
	row.Seconds = time.Since(start).Seconds()
	return row
}

func TestDensityOracle(t *testing.T) {
	corpus := os.Getenv("PADAT_DENSITY_INPUT")
	out := os.Getenv("PADAT_DENSITY_OUTPUT")
	if corpus == "" || out == "" {
		t.Skip("set PADAT_DENSITY_INPUT and PADAT_DENSITY_OUTPUT")
	}
	parameter := func(name string, value int) int {
		if raw := os.Getenv(name); raw != "" {
			v, err := strconv.Atoi(raw)
			if err != nil || v < 4 || v > MaxWindowSize {
				t.Fatalf("invalid %s: %q", name, raw)
			}
			return v
		}
		return value
	}
	sample := parameter("PADAT_DENSITY_SAMPLE", 1<<20)
	depth := parameter("PADAT_DENSITY_DEPTH", 64)
	window := parameter("PADAT_DENSITY_WINDOW", MaxWindowSize)
	entries, err := os.ReadDir(corpus)
	if err != nil {
		t.Fatal(err)
	}
	var rows []oracleRow
	for _, entry := range entries {
		if !entry.IsDir() {
			row := runDensityOracle(t, filepath.Join(corpus, entry.Name()), sample, depth, window)
			t.Logf("%s: %v in %.1fs", row.Name, row.Stored, row.Seconds)
			rows = append(rows, row)
		}
	}
	raw, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, append(raw, '\n'), 0644); err != nil {
		t.Fatal(err)
	}
}
