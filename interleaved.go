package padat

import (
	"encoding/binary"
	"slices"
)

const (
	interleavedANS byte = 5
	wordANS        byte = 6
	wordANSLower        = 1 << 15
)

// Four independent ANS states share a model and a refill stream. Their
// independent state transitions expose instruction-level parallelism.
func encodeANSFour(data []byte, m *model, tail []byte, words bool) ([4]uint32, []byte) {
	lower, shift := uint32(ansLower), uint(8)
	if words {
		lower, shift = wordANSLower, 16
	}
	states := [4]uint32{lower, lower, lower, lower}
	if _, single := m.singleSymbol(); single {
		return states, tail[:0]
	}
	var inverse [256]uint64
	var threshold [256]uint32
	for symbol, f := range m.freq {
		if f != 0 {
			inverse[symbol] = ((1 << 32) + uint64(f) - 1) / uint64(f)
			threshold[symbol] = (lower >> scaleBits) << shift * f
		}
	}
	tail = slices.Grow(tail[:0], len(data)/2)
	for i := len(data) - 1; i >= 0; i-- {
		s := data[i]
		x := states[i&3]
		for x >= threshold[s] {
			if words {
				tail = append(tail, byte(x>>8), byte(x))
			} else {
				tail = append(tail, byte(x))
			}
			x >>= shift
		}
		f := m.freq[s]
		q := uint32(uint64(x) * inverse[s] >> 32)
		if q*f > x {
			q--
		}
		states[i&3] = (q << scaleBits) + (x - q*f) + m.start[s]
	}
	slices.Reverse(tail)
	return states, tail
}

func ansAdvance(state, entry uint32) uint32 {
	return (entry>>20)*(state>>scaleBits) + (entry>>8)&(scale-1)
}

func renormalizeANS(state uint32, in []byte) (uint32, []byte) {
	if state >= ansLower {
		return state, in
	}
	if len(in) == 0 {
		return 0, nil
	}
	state = state<<8 | uint32(in[0])
	if state >= ansLower {
		return state, in[1:]
	}
	if len(in) < 2 {
		return 0, nil
	}
	return state<<8 | uint32(in[1]), in[2:]
}

func decodeANSFour(data []byte, size int, reuse []byte, words bool) ([]byte, int, error) {
	lower, upper := uint32(ansLower), uint32(ansLower<<8)
	if words {
		lower, upper = wordANSLower, wordANSLower<<16
	}
	c := cursor{data: data}
	m, ok := readModel(&c)
	if !ok {
		return nil, 0, ErrFormat
	}
	initial := c.take(16)
	if c.bad {
		return nil, 0, ErrFormat
	}
	a, b := binary.LittleEndian.Uint32(initial), binary.LittleEndian.Uint32(initial[4:])
	d, e := binary.LittleEndian.Uint32(initial[8:]), binary.LittleEndian.Uint32(initial[12:])
	for _, s := range [...]uint32{a, b, d, e} {
		if s < lower || s >= upper {
			return nil, 0, ErrFormat
		}
	}
	out := resize(reuse, size)
	in := data[c.pos:]
	if s, single := m.singleSymbol(); single {
		if len(in) != 0 || a != lower || b != lower || d != lower || e != lower {
			return nil, 0, ErrFormat
		}
		fillSymbol(out, s)
		return out, c.pos, nil
	}
	table := m.transitions()
	if words {
		if len(in)&1 != 0 || !decodeWordANS(out, in, &table, [4]uint32{a, b, d, e}) {
			return nil, 0, ErrFormat
		}
		return out, c.pos, nil
	}
	i := 0
	for ; i+4 <= len(out); i += 4 {
		p0, p1, p2, p3 := table[a&(scale-1)], table[b&(scale-1)], table[d&(scale-1)], table[e&(scale-1)]
		a, b, d, e = ansAdvance(a, p0), ansAdvance(b, p1), ansAdvance(d, p2), ansAdvance(e, p3)
		dst := out[i : i+4]
		dst[0], dst[1], dst[2], dst[3] = byte(p0), byte(p1), byte(p2), byte(p3)
		if a < ansLower {
			a, in = renormalizeANS(a, in)
		}
		if b < ansLower {
			b, in = renormalizeANS(b, in)
		}
		if d < ansLower {
			d, in = renormalizeANS(d, in)
		}
		if e < ansLower {
			e, in = renormalizeANS(e, in)
		}
		if min(a, b, d, e) == 0 {
			return nil, 0, ErrFormat
		}
	}
	states := [4]uint32{a, b, d, e}
	for j := range out[i:] {
		p := table[states[j]&(scale-1)]
		out[i+j] = byte(p)
		states[j], in = renormalizeANS(ansAdvance(states[j], p), in)
	}
	if len(in) != 0 || states != [4]uint32{ansLower, ansLower, ansLower, ansLower} {
		return nil, 0, ErrFormat
	}
	return out, c.pos, nil
}

// The four states consume at most eight bytes per group. Check that bound once
// for the bulk loop, then validate individual refills at the end of the lane.
func decodeWordANS(out, in []byte, table *[scale]uint32, states [4]uint32) bool {
	a, b, c, d := states[0], states[1], states[2], states[3]
	i := 0
	for ; i+4 <= len(out) && len(in) >= 8; i += 4 {
		p0, p1, p2, p3 := table[a&(scale-1)], table[b&(scale-1)], table[c&(scale-1)], table[d&(scale-1)]
		a, b, c, d = ansAdvance(a, p0), ansAdvance(b, p1), ansAdvance(c, p2), ansAdvance(d, p3)
		dst := out[i : i+4]
		dst[0], dst[1], dst[2], dst[3] = byte(p0), byte(p1), byte(p2), byte(p3)
		refill := binary.LittleEndian.Uint64(in)
		// Valid transitions stay below 2^31. Unsigned subtraction gives
		// each state's refill flag without serially shifting the input.
		pullA, pullB := (a-wordANSLower)>>31, (b-wordANSLower)>>31
		pullC, pullD := (c-wordANSLower)>>31, (d-wordANSLower)>>31
		pullAB := pullA + pullB
		pullABC := pullAB + pullC
		a = a<<(pullA*16) | uint32(uint16(refill))&(0-pullA)
		b = b<<(pullB*16) | uint32(uint16(refill>>(pullA*16)))&(0-pullB)
		c = c<<(pullC*16) | uint32(uint16(refill>>(pullAB*16)))&(0-pullC)
		d = d<<(pullD*16) | uint32(uint16(refill>>(pullABC*16)))&(0-pullD)
		in = in[(pullABC+pullD)*2:]
	}
	states = [4]uint32{a, b, c, d}
	for j := range out[i:] {
		state := states[j&3]
		entry := table[state&(scale-1)]
		out[i+j] = byte(entry)
		state = ansAdvance(state, entry)
		if state < wordANSLower {
			if len(in) < 2 {
				return false
			}
			state = state<<16 | uint32(binary.LittleEndian.Uint16(in))
			in = in[2:]
		}
		states[j&3] = state
	}
	return len(in) == 0 && states == [4]uint32{wordANSLower, wordANSLower, wordANSLower, wordANSLower}
}
