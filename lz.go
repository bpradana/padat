package padat

import (
	"context"
	"encoding/binary"
	"math/bits"
	"slices"
	"time"
)

const (
	lzTag       = 8
	lzPackedTag = 11
)

type bitLane struct {
	data  []byte
	at    int
	value uint64
	count int
	bad   bool
}

func (w *bitLane) put(v uint32, n int) {
	w.value |= uint64(v) << w.count
	w.count += n
	bytes := w.count >> 3
	switch bytes {
	case 1:
		w.data = append(w.data, byte(w.value))
	case 2:
		w.data = append(w.data, byte(w.value), byte(w.value>>8))
	case 3:
		w.data = append(w.data, byte(w.value), byte(w.value>>8), byte(w.value>>16))
	}
	w.value >>= bytes * 8
	w.count &= 7
}

func (w *bitLane) finish() []byte {
	if w.count != 0 {
		w.data = append(w.data, byte(w.value))
	}
	return w.data
}

func (r *bitLane) get(n int) int {
	p := r.at >> 3
	if len(r.data)-p >= 4 {
		chunk := binary.LittleEndian.Uint32(r.data[p:])
		value := chunk >> (r.at & 7)
		r.at += n
		return int(value & (1<<n - 1))
	}
	return r.getTail(n, p)
}

func (r *bitLane) getTail(n, p int) int {
	if n > len(r.data)*8-r.at {
		r.bad = true
		return 0
	}
	var chunk uint32
	for i, b := range r.data[p:] {
		chunk |= uint32(b) << (i * 8)
	}
	value := chunk >> (r.at & 7)
	r.at += n
	return int(value & (1<<n - 1))
}

func (r *bitLane) done() bool {
	left := len(r.data)*8 - r.at
	if r.bad || left < 0 || left >= 8 {
		return false
	}
	return left == 0 || r.data[len(r.data)-1]>>(r.at&7) == 0
}

type recentOffsets [3]int

func (r *recentOffsets) push(distance int) int {
	a, b, c := r[0], r[1], r[2]
	if distance == a {
		return 0
	}
	r[0], r[1] = distance, a
	if b == distance {
		return 1
	}
	r[2] = b
	if c == distance {
		return 2
	}
	return 3
}

func packSection(dst, data []byte, policy Entropy, inexpensive, contextual bool) []byte {
	return packSectionChoice(dst, data, policy, inexpensive, contextual, false, false, nil)
}

func packSectionChoice(dst, data []byte, policy Entropy, inexpensive, contextual, interleaved, wordEntropy bool, scratch *[]byte) []byte {
	codec := plain
	payload := data
	var tail []byte
	choose := func(mode byte, head, bytes []byte) {
		size := len(head) + len(bytes)
		currentSize := len(payload) + len(tail)
		current := currentSize + intSize(currentSize)
		if codec != plain {
			current += intSize(len(data))
		}
		if head != nil && size+intSize(size)+intSize(len(data)) < current {
			codec, payload, tail = mode, head, bytes
		}
	}
	var modelBuffer [788]byte
	staticANS := func() {
		m := makeModel(data)
		modelBytes := m.appendTo(modelBuffer[:0])
		var recycle []byte
		if scratch != nil {
			recycle = *scratch
		}
		var encoded []byte
		if (interleaved || wordEntropy) && len(data) >= 512 {
			var states [4]uint32
			states, encoded = encodeANSFour(data, &m, recycle, wordEntropy)
			for _, state := range states {
				modelBytes = binary.LittleEndian.AppendUint32(modelBytes, state)
			}
			mode := interleavedANS
			if wordEntropy {
				mode = wordANS
			}
			choose(mode, modelBytes, encoded)
		} else {
			var state uint32
			state, encoded = encodeANSState(data, &m, recycle)
			modelBytes = binary.LittleEndian.AppendUint32(modelBytes, state)
			choose(ans, modelBytes, encoded)
		}
		if scratch != nil {
			*scratch = encoded
		}
	}
	if len(data) >= 20 {
		switch policy {
		case EntropyAuto:
			// Avoid paying model setup cost when a near-uniform lane cannot shrink.
			sample := data[:min(len(data), 8192)]
			if entropyBits(histogram(sample), len(sample)) < 7.92 {
				if inexpensive || len(data) < 128 {
					choose(huffman, encodeHuffman(data), nil)
				} else {
					staticANS()
				}
			}
		case EntropyANS:
			staticANS()
		case EntropyArithmetic:
			m := makeModel(data)
			choose(arithmetic, encodeArithmetic(data, &m), nil)
		case EntropyHuffman:
			choose(huffman, encodeHuffman(data), nil)
		}
	}
	if contextual && len(data) >= 1024 && (policy == EntropyAuto || policy == EntropyANS) {
		choose(contextANS, encodeContextANS(data), nil)
	}
	dst = append(dst, codec)
	dst = appendInt(dst, len(payload)+len(tail))
	if codec != plain {
		dst = appendInt(dst, len(data))
	}
	dst = append(dst, payload...)
	return append(dst, tail...)
}

func appendCommand(dst []byte, lit, length int, packed bool) []byte {
	if !packed {
		dst = appendInt(dst, lit)
		if length == 0 {
			return append(dst, 0)
		}
		return appendInt(dst, length-3)
	}
	code := 0
	if length != 0 {
		code = length - 2
	}
	dst = append(dst, byte(min(lit, 15)<<4|min(code, 15)))
	if lit >= 15 {
		dst = appendInt(dst, lit-15)
	}
	if code >= 15 {
		dst = appendInt(dst, code-15)
	}
	return dst
}

func takePackedCommand(c *cursor, left int) (int, int) {
	token := c.byte()
	lit, code := int(token>>4), int(token&15)
	if lit == 15 {
		lit += c.u(left - lit)
	}
	if code == 15 {
		code += c.u(left - lit - code - 2)
	}
	if lit > left {
		c.bad = true
	}
	if code > 0 {
		code += 2
	}
	return lit, code
}

type lzBuffers struct{ commands, literals, offsets, extra, ansScratch []byte }

func (b *lzBuffers) encode(dst, data []byte, prefix int, matches []lzMatch, c Config) []byte {
	if len(matches) == 0 {
		return nil
	}
	cmds, literals, offsets := b.commands[:0], b.literals[:0], b.offsets[:0]
	extra := bitLane{data: b.extra[:0]}
	var recent recentOffsets
	at := prefix
	for _, m := range matches {
		cmds = appendCommand(cmds, m.at-at, m.length, c.PackedCommands)
		literals = append(literals, data[at:m.at]...)
		if id := recent.push(m.distance); !c.NoRepeatDistance && id < 3 {
			offsets = append(offsets, byte(id))
		} else {
			b := bits.Len(uint(m.distance)) - 1
			offsets = append(offsets, byte(b+3))
			extra.put(uint32(m.distance-(1<<b)), b)
		}
		at = m.at + m.length
	}
	cmds = appendCommand(cmds, len(data)-at, 0, c.PackedCommands)
	literals = append(literals, data[at:]...)
	// Offset extras are nearly uniform and can be copied directly.
	dst = slices.Grow(dst[:0], len(cmds)+len(literals)+len(offsets)+len(extra.data)+16)
	for i, lane := range [...][]byte{cmds, literals, offsets} {
		dst = packSectionChoice(dst, lane, c.Entropy, c.Mode == "fast", i == 1 && c.LiteralContext, c.InterleavedEntropy, c.WordEntropy, &b.ansScratch)
	}
	b.commands, b.literals, b.offsets, b.extra = cmds, literals, offsets, extra.finish()

	return packSection(dst, b.extra, EntropyNone, true, false)
}

func section(ctx context.Context, c *cursor, limit int, allowEntropy, allowContext bool, stats *Stats) ([]byte, bool, error) {
	return sectionInto(ctx, c, limit, allowEntropy, allowContext, false, false, stats, nil)
}

func sectionInto(ctx context.Context, c *cursor, limit int, allowEntropy, allowContext, allowInterleaved, allowWords bool, stats *Stats, reuse *[]byte) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	start := c.pos
	codec := c.byte()
	stored := c.u(min(limit, len(c.data)))
	if codec > wordANS || codec == wordANS && !allowWords || codec == contextANS && !allowContext || codec == interleavedANS && !allowInterleaved || !allowEntropy && codec != plain {
		return nil, false, ErrFormat
	}
	if codec == plain {
		header := c.pos - start
		data := c.take(stored)
		if c.bad {
			return nil, false, ErrFormat
		}
		stats.MetadataBytes += uint64(header)
		stats.StructuredPayloadBytes += uint64(stored)
		return data, false, nil
	}
	size := c.u(limit)
	header := c.pos - start
	data := c.take(stored)
	if c.bad || stored == 0 || size <= stored {
		return nil, false, ErrFormat
	}
	if codec == contextANS {
		out, overhead, err := decodeContextANS(data, size)
		if err != nil {
			return nil, false, err
		}
		stats.MetadataBytes += uint64(header)
		stats.EntropyOverheadBytes += uint64(overhead)
		stats.EntropyPayloadBytes += uint64(stored - overhead)
		if stats.Codecs != nil {
			stats.Codecs["context-ans"]++
		}
		return out, true, nil
	}
	var out []byte
	var err error
	overhead := 0
	if codec == ans || codec == interleavedANS || codec == wordANS {
		var scratch []byte
		if reuse != nil {
			scratch = *reuse
		}
		if codec == ans {
			out, overhead, err = decodeANSInto(data, size, scratch)
		} else {
			out, overhead, err = decodeANSFour(data, size, scratch, codec == wordANS)
		}
		if err == nil && reuse != nil {
			*reuse = out
		}
	} else {
		if codec == arithmetic {
			inspect := cursor{data: data}
			if _, ok := readModel(&inspect); !ok {
				return nil, false, ErrFormat
			}
			inspect.u(stored * 8)
			overhead = inspect.pos
		}
		out, err = decodeEntropy(codec, data, size)
	}
	if err != nil {
		return nil, false, err
	}

	stats.MetadataBytes += uint64(header)
	stats.EntropyOverheadBytes += uint64(overhead)
	stats.EntropyPayloadBytes += uint64(stored - overhead)
	if stats.Codecs != nil {
		stats.Codecs[[...]string{"plain", "huffman", "ans", "arithmetic", "context-ans", "interleaved-ans", "word-ans"}[codec]]++
	}
	return out, true, nil
}

type decodeWorkspace struct {
	payload, output []byte
	interleaved     bool
	wordEntropy     bool
	lanes           [8][]byte
}

func decodeLZ(ctx context.Context, payload, history []byte, n int, stats *Stats) ([]byte, error) {
	return (&decodeWorkspace{}).decodeLZ(ctx, payload, historyView{newer: history}, n, stats, false)
}

func (w *decodeWorkspace) decodeLZ(ctx context.Context, payload []byte, history historyView, n int, stats *Stats, packed bool) ([]byte, error) {
	c := cursor{data: payload}
	var lanes [4][]byte
	hasEntropy := false
	maxMatches := n / 4
	if packed {
		maxMatches = n / 3
	}
	for i, limit := range [...]int{n + 16, n, maxMatches, (maxMatches*20 + 7) / 8} {
		data, entropy, err := sectionInto(ctx, &c, limit, i < 3, i == 1, w.interleaved, w.wordEntropy, stats, &w.lanes[i])
		if err != nil {
			return nil, err
		}
		hasEntropy = hasEntropy || entropy
		lanes[i] = data
	}
	if !c.done() {
		return nil, ErrFormat
	}
	if hasEntropy {
		stats.EntropyBlocks++
	}
	cmds := cursor{data: lanes[0]}
	literals, offsets := lanes[1], lanes[2]
	extra := bitLane{data: lanes[3]}
	w.output = resize(w.output, n)
	out := w.output
	at := 0
	var recent recentOffsets
	var matches, historyMatches, repeatDistances uint64
	historySize := history.size()
	for {
		if matches&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		var l, length int
		if packed {
			l, length = takePackedCommand(&cmds, n-at)
		} else {
			l = cmds.u(n - at)
			if code := cmds.u(n - at - l); code != 0 {
				length = code + 3
			}
		}
		if cmds.bad || length > n-at-l {
			return nil, ErrFormat
		}
		if l != 0 {
			if l > len(literals) {
				return nil, ErrFormat
			}
			copy(out[at:at+l], literals[:l])
			literals = literals[l:]
			at += l
		}
		if length == 0 {
			break
		}

		if len(offsets) == 0 {
			return nil, ErrFormat
		}
		code := int(offsets[0])
		offsets = offsets[1:]
		distance := 0
		switch {
		case code < 3:
			distance = recent[code]
			repeatDistances++
			switch code {
			case 1:
				recent[0], recent[1] = recent[1], recent[0]
			case 2:
				recent[0], recent[1], recent[2] = recent[2], recent[0], recent[1]
			}
		case code <= 23:
			width := code - 3
			distance = 1<<width | extra.get(width)
			recent.push(distance)
		default:
			return nil, ErrFormat
		}
		if extra.bad || distance == 0 || distance > min(MaxWindowSize, at+historySize) {
			return nil, ErrFormat
		}
		source := at - distance
		end := at + length
		if source < 0 {
			historyMatches++
			offset := historySize + source
			prev := history.newer
			if offset < len(history.older) {
				prev = history.older[offset:]
			} else {
				prev = prev[offset-len(history.older):]
			}
			if length <= len(prev) {
				copyMatch(out[at:end], prev, length)
				at = end
			} else {
				copied := history.copyFrom(out[at:end], offset)
				at += copied
				source += copied
			}
		}
		remaining := end - at
		if remaining != 0 && remaining <= distance {
			copyMatch(out[at:end], out[source:at], remaining)
			at = end
		} else {
			for at < end {
				at += copy(out[at:end], out[source:at])
			}
		}
		matches++
	}
	if at != n || !cmds.done() || len(literals) != 0 || len(offsets) != 0 || !extra.done() {
		return nil, ErrFormat
	}
	stats.Matches += matches
	stats.HistoryMatches += historyMatches
	stats.RepeatDistances += repeatDistances
	return out, nil
}

// Both slices have been checked to contain n bytes and do not overlap.
func copyMatch(dst, src []byte, n int) {
	switch {
	case n >= 8 && n <= 16:
		binary.LittleEndian.PutUint64(dst, binary.LittleEndian.Uint64(src))
		binary.LittleEndian.PutUint64(dst[n-8:], binary.LittleEndian.Uint64(src[n-8:]))
	case n >= 4 && n < 8:
		binary.LittleEndian.PutUint32(dst, binary.LittleEndian.Uint32(src))
		binary.LittleEndian.PutUint32(dst[n-4:], binary.LittleEndian.Uint32(src[n-4:]))
	default:
		copy(dst, src[:n])
	}
}

func blockSizeOnDisk(n int, b compressedBlock) int {
	payload := len(b.data)
	if b.codec != plain {
		payload += intSize(b.logical)
	}
	return frameCost(n, payload)
}

type blockTraits struct {
	entropy, deltaEntropy, conditional float64
	matches                            bool
}

func probeBlock(data []byte) blockTraits {
	var counts, delta [256]int
	var lanes [16][256]int
	var sizes [16]int
	n := 0
	var prev byte
	// Spread a few thousand observations over the block. Differences and
	// context always use actual byte neighbors.
	for start := 0; start < len(data); start += max(256, len(data)/16) {
		for i := start; i < min(start+256, len(data)); i++ {
			b := data[i]
			if i > 0 {
				prev = data[i-1]
			}
			counts[b]++
			delta[b-prev]++
			lanes[prev>>4][b]++
			sizes[prev>>4]++
			n++
		}
	}
	conditional := 0.0
	for i, s := range sizes {
		conditional += float64(s) * entropyBits(lanes[i], s)
	}
	return blockTraits{entropyBits(counts, n), entropyBits(delta, n), conditional / float64(n), sampledStructure(data)}
}

// Small arithmetic or periodic programs can bypass matching completely.
func adaptiveProgram(data []byte) []byte {
	if len(data) < 4 || detectWithWidth(data[:min(len(data), 512)], true, 4) == nil {
		return nil
	}
	code := detectWithWidth(data, true, 4)
	if code == nil {
		return nil
	}
	return append([]byte{0}, code...)
}

func selectAdaptive(ctx context.Context, c Config, data []byte, prefix int, program []byte, w *matchWorkspace) (compressedBlock, error) {
	raw := data[prefix:]
	best := compressedBlock{data: raw, logical: len(raw)}
	var deadline time.Time
	if c.SearchTime != 0 {
		deadline = time.Now().Add(c.SearchTime)
	}
	choose := func(b compressedBlock) {
		if blockSizeOnDisk(len(raw), b) < blockSizeOnDisk(len(raw), best) {
			best = b
		}
	}
	predicted := false
	predict := func(choice planeChoice) {
		w.planePayload, w.planes = encodePlanesInto(w.planePayload, raw, choice, c, w.planes, &w.streams.ansScratch)
		predicted = true
		choose(compressedBlock{kind: predictorTag, data: w.planePayload, logical: len(w.planePayload)})
	}
	if c.Strategy == Prediction {
		if len(raw) >= 8 {
			predict(promisingPlanes(raw))
		}
		return best, ctx.Err()
	}
	if c.Strategy == BlockSort {
		if payload := w.transform.encode(ctx, raw, c, deadline); payload != nil {
			choose(compressedBlock{kind: transformTag, data: payload, logical: len(payload)})
		}
		return best, ctx.Err()
	}
	adaptive := c.Strategy == Adaptive
	if program != nil {
		choose(compressedBlock{kind: 1, data: program, logical: len(program)})
		if len(program) <= 12 {
			return best, ctx.Err()
		}
	}
	traits := probeBlock(raw)
	if c.Mode == "fast" && adaptive && traits.entropy > 7.93 && traits.conditional > 7.12 && !traits.matches {
		return best, ctx.Err()
	}
	if c.ScreenBlocks && adaptive && w.rolling.links != nil && len(raw) >= 16384 &&
		traits.entropy > 7.93 && traits.conditional > 7.12 && !traits.matches &&
		w.rolling.coverage(data, prefix) < .008 && entropyBits(histogram(raw), len(raw)) > 7.985 {
		return best, ctx.Err()
	}
	cfg := c.matchOptions(deadline)
	if c.AdaptiveDepth && c.MatchDepth == 0 && w.rolling.links != nil && len(raw) >= 16384 {
		cfg.depth = w.rolling.sampleDepth(data, prefix, cfg)
	}
	var plane planeChoice
	if c.ProbePredictor && adaptive && len(raw) >= 64<<10 && !c.NoPredictor && c.Entropy != EntropyNone &&
		w.rolling.links != nil && !searchStopped(ctx, deadline) {
		plane = promisingPlanes(raw)
		rawEstimate := traits.entropy * float64(len(raw)) / 8
		if plane.estimated < rawEstimate*.90 {
			const sampleSize = 4 << 10
			dictBytes := 0
			for _, quarter := range [...]int{1, 3} {
				start := prefix + quarter*len(raw)/4
				sample := data[:start+sampleSize]
				matches, _ := w.parseRolling(ctx, sample, start, cfg)
				payload := w.streams.encode(w.lzPayload[0], sample, start, matches, c)
				if payload == nil {
					dictBytes += sampleSize
				} else {
					w.lzPayload[0] = payload
					dictBytes += min(sampleSize, len(payload))
				}
			}
			threshold := float64(dictBytes) * float64(len(raw)) / (2 * sampleSize) * .90
			if plane.estimated < threshold {
				predict(plane)
				if float64(len(best.data)) < threshold {
					return best, ctx.Err()
				}
			}
		}
	}
	matches, visits := w.parse(ctx, data, prefix, cfg)

	try := func(matches []lzMatch, index int) {
		if payload := w.streams.encode(w.lzPayload[index], data, prefix, matches, c); payload != nil {
			w.lzPayload[index] = payload
			kind := byte(lzTag)
			if c.PackedCommands {
				kind = lzPackedTag
			}
			choose(compressedBlock{kind: kind, data: payload, logical: len(payload)})
		}
	}
	if !searchStopped(ctx, deadline) {
		try(matches, 0)
	}
	if c.Mode == "extreme" && c.Parser == OptimalParser && !searchStopped(ctx, deadline) {
		cfg.parser = LazyParser
		cfg.maxLength = len(data)
		alternative, work := w.parse(ctx, data, prefix, cfg)
		visits += work
		if !searchStopped(ctx, deadline) {
			try(alternative, 1)
		}
	}
	if !predicted && adaptive && c.Mode != "fast" && !c.NoPredictor && len(raw) >= 4096 && c.Entropy != EntropyNone &&
		len(best.data) > len(raw)/12 && !searchStopped(ctx, deadline) {
		if plane.width == 0 {
			plane = promisingPlanes(raw)
		}
		if plane.estimated < float64(len(best.data))*.98 {
			predict(plane)
		}
	}
	if adaptive && (c.Mode == "extreme" || c.Mode == "high") && !c.NoTransform && len(raw) >= 4096 &&
		!searchStopped(ctx, deadline) && traits.entropy < 7.85 && len(best.data) > len(raw)/10 {
		tryFull := true
		if c.Mode == "high" && len(raw) > 24<<10 {
			at := (len(raw) - (24 << 10)) / 2
			sample := raw[at : at+(24<<10)]
			p := w.transform.encode(ctx, sample, c, deadline)
			tryFull = p != nil && float64(len(p))/float64(len(sample)) < float64(len(best.data))/float64(len(raw))*1.035
		}
		if tryFull && !searchStopped(ctx, deadline) {

			if payload := w.transform.encode(ctx, raw, c, deadline); payload != nil {
				choose(compressedBlock{kind: transformTag, data: payload, logical: len(payload)})
			}
		}
	}
	if adaptive && c.Entropy != EntropyNone && !searchStopped(ctx, deadline) && len(raw) >= 32 && len(best.data) > len(raw)/3 {
		encode := func(kind byte, src []byte) {
			mode := c.Entropy
			if mode == EntropyAuto {
				if c.Mode == "fast" {
					mode = EntropyHuffman
				} else {
					mode = EntropyANS
				}
			}
			var codec byte
			var payload []byte
			switch mode {
			case EntropyHuffman:
				codec, payload = huffman, encodeHuffman(src)
			case EntropyANS:
				m := makeModel(src)
				state, scratch := encodeANSState(src, &m, w.streams.ansScratch)
				w.streams.ansScratch = scratch
				payload = binary.LittleEndian.AppendUint32(m.appendTo(w.entropyPayload[kind][:0]), state)
				payload = append(payload, scratch...)
				w.entropyPayload[kind] = payload
				codec = ans
			case EntropyArithmetic:
				m := makeModel(src)
				codec, payload = arithmetic, encodeArithmetic(src, &m)
			}
			choose(compressedBlock{kind: kind, codec: codec, data: payload, logical: len(src)})
		}
		worthModeling := func(estimatedBits float64) bool {
			// The estimate is sampled. Leave a margin around the chosen frame.
			const sampleMargin = 1.08
			return c.Mode != "balanced" || c.FullSearch ||
				estimatedBits*float64(len(raw)) < (8*sampleMargin)*float64(len(best.data))
		}
		if traits.entropy < 7.8 && len(best.data) > len(raw)/2 && worthModeling(traits.entropy) {
			encode(0, raw)
		}
		if traits.deltaEntropy+.50 < min(traits.entropy, 7.85) && worthModeling(traits.deltaEntropy) {
			encode(1, deltaProgram(raw))
		}
	}
	best.stats.iterations = visits
	return best, ctx.Err()
}
