package padat

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"io"
	"math"
	"math/bits"
	"slices"
	"sync"
)

const (
	plain byte = iota
	huffman
	ans
	arithmetic
)

const scaleBits = 12
const scale = 1 << scaleBits
const ansLower = 1 << 23

func histogram(b []byte) (counts [256]int) {
	for _, v := range b {
		counts[v]++
	}
	return
}

func entropyBits(counts [256]int, n int) float64 {
	if n == 0 {
		return 0
	}
	sum := 0.0
	for _, count := range counts {
		if count != 0 {
			sum += float64(count) * math.Log2(float64(n)/float64(count))
		}
	}
	return sum / float64(n)
}

type model struct {
	freq  [256]uint32
	start [256]uint32
}

func makeModel(data []byte) model {
	return normalizedModel(histogram(data), len(data))
}

func normalizedModel(counts [256]int, n int) model {
	var m model
	var sum uint32
	symbols := make([]int, 0, 256)
	for i, count := range counts {
		if count != 0 {
			m.freq[i] = max(1, uint32(uint64(count)*scale/uint64(n)))
			sum += m.freq[i]
			symbols = append(symbols, i)
		}
	}
	// Put rounding adjustments on frequent symbols in deterministic order.
	slices.SortStableFunc(symbols, func(i, j int) int { return counts[j] - counts[i] })
	for i := 0; sum != scale; i++ {
		s := symbols[i%len(symbols)]
		if sum < scale {
			m.freq[s]++
			sum++
		} else if m.freq[s] > 1 {
			m.freq[s]--
			sum--
		}
	}
	m.index()
	return m
}

func (m *model) index() uint32 {
	var sum uint32
	for i, f := range m.freq {
		m.start[i] = sum
		sum += f
	}
	return sum
}

func (m *model) marshal() []byte { return m.appendTo(nil) }

func (m *model) appendTo(b []byte) []byte {
	n := 0
	var present [32]byte
	for i, f := range m.freq {
		if f != 0 {
			n++
			present[i>>3] |= 1 << (i & 7)
		}
	}
	dense := n > len(present)
	if dense {
		b = append(b, 0)
		b = append(b, present[:]...)
	} else {
		b = append(b, byte(n))
	}
	for symbol, f := range m.freq {
		if f != 0 {
			if !dense {
				b = append(b, byte(symbol))
			}
			b = binary.AppendUvarint(b, uint64(f))
		}
	}
	return b
}

func readModel(c *cursor) (model, bool) {
	var m model
	count := int(c.byte())
	if count > 32 || c.bad {
		return m, false
	}
	if count == 0 {
		present := c.take(32)
		if c.bad {
			return m, false
		}
		for i, mask := range present {
			for mask != 0 {
				bit := bits.TrailingZeros8(mask)
				mask &= mask - 1
				f := c.u(scale)
				if f == 0 {
					return m, false
				}
				m.freq[8*i+bit] = uint32(f)
				count++
			}
		}
		if count <= 32 {
			return m, false
		}
	} else {
		prev := -1
		for range count {
			symbol, f := int(c.byte()), c.u(scale)
			if symbol <= prev || f == 0 {
				return m, false
			}
			m.freq[symbol] = uint32(f)
			prev = symbol
		}
	}
	valid := !c.bad && m.index() == scale
	return m, valid
}

func (m *model) lookup() (table [scale]byte) {
	for s, f := range m.freq {
		for i := m.start[s]; i < m.start[s]+f; i++ {
			table[i] = byte(s)
		}
	}
	return
}

// A one-symbol model neither reads renormalization bytes nor changes state.
func (m *model) singleSymbol() (byte, bool) {
	for i, f := range m.freq {
		if f != 0 {
			return byte(i), f == scale
		}
	}
	return 0, false
}

func fillSymbol(out []byte, s byte) {
	if s == 0 {
		clear(out)
	} else if len(out) != 0 {
		out[0] = s
		for filled := 1; filled < len(out); {
			filled += copy(out[filled:], out[:filled])
		}
	}
}

func encodeANS(data []byte, m *model) []byte {
	state, tail := encodeANSState(data, m, nil)
	return append(binary.LittleEndian.AppendUint32(m.marshal(), state), tail...)
}

func encodeANSState(data []byte, m *model, tail []byte) (uint32, []byte) {
	if _, single := m.singleSymbol(); single {
		return ansLower, tail[:0]
	}
	var inverse [256]uint64
	var thresholds [256]uint32
	for i, f := range m.freq {
		if f == 0 {
			continue
		}
		inverse[i] = ((1 << 32) + uint64(f) - 1) / uint64(f)
		thresholds[i] = (ansLower >> scaleBits) << 8 * f
	}
	state := uint32(ansLower)
	tail = slices.Grow(tail[:0], len(data)/2)
	for i := len(data) - 1; i >= 0; i-- {
		s := data[i]
		f := m.freq[s]
		for state >= thresholds[s] {
			tail = append(tail, byte(state))
			state >>= 8
		}
		q := uint32(uint64(state) * inverse[s] >> 32)
		if q*f > state {
			q--
		}
		state = (q << scaleBits) + (state - q*f) + m.start[s]
	}
	slices.Reverse(tail)
	return state, tail
}

func decodeANS(data []byte, size int) ([]byte, error) {
	out, _, err := decodeANSInto(data, size, nil)
	return out, err
}

// One indexed load supplies the symbol, interval slot, and frequency.
// Single-symbol models have their own path, so every frequency fits 12 bits.
func (m *model) transitions() (table [scale]uint32) {
	for symbol, f := range m.freq {
		if f == 0 {
			continue
		}
		base := f<<20 | uint32(symbol)
		for d := uint32(0); d < f; d++ {
			table[m.start[symbol]+d] = base | d<<8
		}
	}
	return
}

func decodeANSInto(data []byte, size int, reuse []byte) ([]byte, int, error) {
	c := cursor{data: data}
	m, ok := readModel(&c)
	if !ok {
		return nil, 0, ErrFormat
	}
	initial := c.take(4)
	if c.bad {
		return nil, 0, ErrFormat
	}
	state := binary.LittleEndian.Uint32(initial)
	if state < ansLower || state >= ansLower<<8 {
		return nil, 0, ErrFormat
	}
	out := resize(reuse, size)
	in := data[c.pos:]
	if s, single := m.singleSymbol(); single {
		if state != ansLower || len(in) != 0 {
			return nil, 0, ErrFormat
		}
		fillSymbol(out, s)
		return out, c.pos, nil
	}
	table := m.transitions()
	for i := range out {
		entry := table[state&(scale-1)]
		out[i] = byte(entry)
		state = (entry>>20)*(state>>scaleBits) + (entry>>8)&(scale-1)
		for state < ansLower {
			if len(in) == 0 {
				return nil, 0, ErrFormat
			}
			state = state<<8 | uint32(in[0])
			in = in[1:]
		}
	}
	if len(in) != 0 || state != ansLower {
		return nil, 0, ErrFormat
	}
	return out, c.pos, nil
}

// The reference arithmetic coder is exposed for controlled entropy experiments.
func encodeArithmetic(data []byte, m *model) []byte {
	var low, high uint64 = 0, 0xffffffff
	var pending int
	var bits []byte
	nBits := 0
	write := func(bit byte) {
		if nBits%8 == 0 {
			bits = append(bits, 0)
		}
		bits[len(bits)-1] |= bit << (7 - nBits%8)
		nBits++
	}
	emit := func(bit byte) {
		write(bit)
		for pending > 0 {
			write(bit ^ 1)
			pending--
		}
	}
	for _, s := range data {
		length := high - low + 1
		start := uint64(m.start[s])
		high, low = low+length*(start+uint64(m.freq[s]))/scale-1, low+length*start/scale
		for {
			switch {
			case high < 1<<31:
				emit(0)
			case low >= 1<<31:
				emit(1)
				low -= 1 << 31
				high -= 1 << 31
			case low >= 1<<30 && high < 3<<30:
				pending++
				low -= 1 << 30
				high -= 1 << 30
			default:
				goto next
			}
			low <<= 1
			high = high<<1 | 1
		}
	next:
	}
	pending++
	if low < 1<<30 {
		emit(0)
	} else {
		emit(1)
	}
	return append(appendInt(m.marshal(), nBits), bits...)
}

func decodeArithmetic(data []byte, size int) ([]byte, error) {
	c := cursor{data: data}
	m, ok := readModel(&c)
	if !ok {
		return nil, ErrFormat
	}
	nBits := c.u(len(data) * 8)
	bits := c.take((nBits + 7) / 8)
	if nBits < 2 || !c.done() {
		return nil, ErrFormat
	}
	i := 0
	read := func() uint64 {
		i++
		if i > nBits {
			return 0
		}
		return uint64(bits[(i-1)/8] >> (7 - (i-1)%8) & 1)
	}
	var low, high, value uint64 = 0, 0xffffffff, 0
	for j := 0; j < 32; j++ {
		value = value<<1 | read()
	}
	table := m.lookup()
	out := make([]byte, size)
	for k := range out {
		length := high - low + 1
		if value < low || value > high {
			return nil, ErrFormat
		}
		slot := ((value-low+1)*scale - 1) / length
		s := table[slot]
		out[k] = s
		start := uint64(m.start[s])
		high, low = low+length*(start+uint64(m.freq[s]))/scale-1, low+length*start/scale
		for {
			switch {
			case high < 1<<31:
			case low >= 1<<31:
				low -= 1 << 31
				high -= 1 << 31
				value -= 1 << 31
			case low >= 1<<30 && high < 3<<30:
				low -= 1 << 30
				high -= 1 << 30
				value -= 1 << 30
			default:
				goto next
			}
			low <<= 1
			high = high<<1 | 1
			value = value<<1 | read()
		}
	next:
	}
	// Canonical re-encoding checks the termination bits and padding.
	if !bytes.Equal(data, encodeArithmetic(out, &m)) {
		return nil, ErrFormat
	}
	return out, nil
}

var flatePool = sync.Pool{New: func() any {
	w, err := flate.NewWriter(io.Discard, flate.HuffmanOnly)
	if err != nil {
		panic(err)
	} // constant validated by the standard library
	return w
}}

func encodeHuffman(data []byte) []byte {
	var b bytes.Buffer
	w := flatePool.Get().(*flate.Writer)
	w.Reset(&b)
	// bytes.Buffer never returns a write error.
	_, _ = w.Write(data)
	_ = w.Close()
	w.Reset(io.Discard)
	flatePool.Put(w)
	return b.Bytes()
}

func decodeEntropy(codec byte, data []byte, size int) ([]byte, error) {
	switch codec {
	case ans:
		return decodeANS(data, size)
	case arithmetic:
		return decodeArithmetic(data, size)
	case huffman:
		r := bytes.NewReader(data)
		fr := flate.NewReader(r)
		defer fr.Close()
		out := make([]byte, size)
		if _, err := io.ReadFull(fr, out); err != nil {
			return nil, ErrFormat
		}
		var extra [1]byte
		if n, err := fr.Read(extra[:]); n != 0 || err != io.EOF || r.Len() != 0 {
			return nil, ErrFormat
		}
		return out, nil
	default:
		return nil, ErrFormat
	}
}
