package padat

import (
	"encoding/binary"
	"slices"
)

// The high nibble of the preceding literal selects a static model. A single
// interleaved ANS state avoids a separate byte stream for every context.
const contextANS byte = 4

func encodeContextANS(data []byte) []byte {
	var counts [16][256]int
	var total [16]int
	var previous byte
	for _, b := range data {
		context := previous >> 4
		counts[context][b]++
		total[context]++
		previous = b
	}
	orderZero := histogram(data)
	estimated := float64(len(data)) * entropyBits(orderZero, len(data))
	overhead := 6
	for i, n := range total {
		if n == 0 {
			continue
		}
		estimated -= float64(n) * entropyBits(counts[i], n)
		overhead++
		for _, freq := range counts[i] {
			if freq != 0 {
				overhead += 2
			}
		}
	}
	if estimated/8 < float64(overhead+16) {
		return nil
	}
	models := [16]model{}
	prefix := []byte{0, 0}
	var mask uint16
	for i, n := range total {
		if n == 0 {
			continue
		}
		mask |= 1 << i
		models[i] = normalizedModel(counts[i], n)
		prefix = append(prefix, models[i].marshal()...)
	}
	binary.LittleEndian.PutUint16(prefix, mask)
	state := uint32(ansLower)
	tail := make([]byte, 0, len(data)/2)
	for i := len(data) - 1; i >= 0; i-- {
		context := byte(0)
		if i != 0 {
			context = data[i-1] >> 4
		}
		m := &models[context]
		s := data[i]
		f := m.freq[s]
		for state >= (ansLower>>scaleBits)<<8*f {
			tail = append(tail, byte(state))
			state >>= 8
		}
		q := state / f
		state = q*scale + (state - q*f) + m.start[s]
	}
	slices.Reverse(tail)
	return append(binary.LittleEndian.AppendUint32(prefix, state), tail...)
}

func decodeContextANS(data []byte, size int) ([]byte, int, error) {
	c := cursor{data: data}
	prefix := c.take(2)
	if c.bad {
		return nil, 0, ErrFormat
	}
	mask := binary.LittleEndian.Uint16(prefix)
	if mask&1 == 0 {
		return nil, 0, ErrFormat
	}
	var models [16]model
	var tables [16][scale]byte
	for i := range models {
		if mask&(1<<i) == 0 {
			continue
		}
		m, ok := readModel(&c)
		if !ok {
			return nil, 0, ErrFormat
		}
		models[i] = m
		tables[i] = m.lookup()
	}
	initial := c.take(4)
	if c.bad {
		return nil, 0, ErrFormat
	}
	state := binary.LittleEndian.Uint32(initial)
	if state < ansLower || state >= ansLower<<8 {
		return nil, 0, ErrFormat
	}
	overhead := c.pos
	out := make([]byte, size)
	var prior byte
	var used uint16
	for i := range out {
		k := prior >> 4
		if mask&(1<<k) == 0 {
			return nil, 0, ErrFormat
		}
		used |= 1 << k
		slot := state & (scale - 1)
		s := tables[k][slot]
		m := &models[k]
		state = m.freq[s]*(state>>scaleBits) + slot - m.start[s]
		for state < ansLower {
			state = state<<8 | uint32(c.byte())
			if c.bad {
				return nil, 0, ErrFormat
			}
		}
		out[i] = s
		prior = s
	}
	if !c.done() || state != ansLower || used != mask {
		return nil, 0, ErrFormat
	}
	return out, overhead, nil
}
