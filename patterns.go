package padat

import (
	"bytes"
	"encoding/binary"
	"math/bits"
)

func instruction(op opcode, operands ...int) []byte {
	b := []byte{byte(op)}
	for _, n := range operands {
		b = appendInt(b, n)
	}
	return b
}

func packed(data []byte, low, width int) []byte {
	b := append(instruction(bitpack, len(data)), byte(low), byte(width))
	var acc uint32
	used := 0
	for _, v := range data {
		acc |= uint32(int(v)-low) << used
		used += width
		if used >= 8 {
			b = append(b, byte(acc))
			acc >>= 8
			used -= 8
		}
	}
	if used != 0 {
		b = append(b, byte(acc))
	}
	return b
}

func arithmeticPattern(data []byte, lanes int) []byte {
	if len(data) < 3*lanes {
		return nil
	}
	var steps [16]byte
	for i := 0; i < lanes; i++ {
		steps[i] = data[lanes+i] - data[i]
		if data[2*lanes+i]-data[lanes+i] != steps[i] {
			return nil
		}
	}
	for lane := 0; lane < lanes; lane++ {
		step := steps[lane]
		for i := 3*lanes + lane; i < len(data); i += lanes {
			if data[i]-data[i-lanes] != step {
				return nil
			}
		}
	}
	if lanes == 1 {
		if steps[0] == 0 {
			return append(instruction(repeat, len(data)), data[0])
		}
		return append(instruction(sequence, len(data)), data[0], steps[0])
	}
	b := append(instruction(stride, len(data)), byte(lanes))
	b = append(b, data[:lanes]...)
	return append(b, steps[:lanes]...)
}

func tiled(data []byte, width, maxPatch int) []byte {
	if width*3 > len(data) {
		return nil
	}
	if bytes.Equal(data[width:], data[:len(data)-width]) {
		return append(instruction(tile, len(data), width), data[:width]...)
	}
	count, previous := 0, -1
	var scratch [384]byte
	residual := scratch[:0]
	offset := 0
	for i := width; i < len(data); i++ {
		matches := data[i] == data[offset]
		offset++
		if offset == width {
			offset = 0
		}
		if matches {
			continue
		}
		count++
		if count > maxPatch {
			return nil
		}
		residual = append(appendInt(residual, i-previous-1), data[i])
		previous = i
	}
	b := append(instruction(patch, len(data), width), data[:width]...)
	return append(appendInt(b, count), residual...)
}

func likelyPeriods(data []byte) [3]int {
	var periods [3]int
	found := 0
	for width := 1; width <= min(64, len(data)/4); width++ {
		end := min(len(data), width+48)
		maxMisses := (end - width) / 8
		misses := 0
		for i := width; i < end; i++ {
			if data[i] != data[i-width] {
				misses++
				if misses > maxMisses {
					break
				}
			}
		}
		if misses <= maxMisses {
			periods[found] = width
			found++
			if found == len(periods) {
				break
			}
		}
	}
	return periods
}

func detect(data []byte, whole bool) []byte {
	return detectWithWidth(data, whole, 7)
}

func detectWithWidth(data []byte, whole bool, maxWidth int) []byte {
	if len(data) < 4 {
		return nil
	}
	var best []byte
	consider := func(b []byte) {
		if b != nil && len(b) < len(data)+1+intSize(len(data)) && (best == nil || len(b) < len(best)) {
			best = b
		}
	}
	consider(arithmeticPattern(data, 1))
	if best != nil {
		return best
	}
	for _, lanes := range [...]int{2, 3, 4, 8, 16} {
		consider(arithmeticPattern(data, lanes))
	}
	for _, width := range likelyPeriods(data) {
		if width == 0 {
			break
		}
		consider(tiled(data, width, min(128, len(data)/20)))
	}
	if best != nil && len(best) < len(data)/4 {
		return best
	}
	if whole || len(data) <= 256 {
		low, high := data[0], data[0]
		for _, v := range data[1:] {
			low = min(low, v)
			high = max(high, v)
		}
		width := bits.Len8(high - low)
		if width > 0 && width <= maxWidth {
			consider(packed(data, int(low), width))
		}
	}
	return best
}

func deltaProgram(data []byte) []byte {
	b := make([]byte, 0, len(data)+6)
	b = append(b, 0)
	b = append(b, instruction(delta, len(data))...)
	var prev byte
	for _, v := range data {
		b = append(b, v-prev)
		prev = v
	}
	return b
}

func dictionaryProgram(data []byte) []byte {
	const strideSize = 32
	if len(data) < strideSize*4 {
		return nil
	}
	// Select literals seen at least twice. Sample aligned windows to bound search.
	type key [strideSize]byte
	seen := make(map[key]int, min(len(data)/strideSize, 512))
	for i := 0; i+strideSize <= len(data) && i < strideSize*512; i += strideSize {
		seen[key(data[i:i+strideSize])]++
	}
	ids := make(map[key]int)
	var parents []key
	var ops []byte
	start := 0
	for i := 0; i+strideSize <= len(data); {
		p := key(data[i : i+strideSize])
		if seen[p] < 2 {
			i += strideSize
			continue
		}
		id, ok := ids[p]
		if !ok {
			if len(parents) == 64 {
				i += strideSize
				continue
			}
			id = len(parents)
			ids[p] = id
			parents = append(parents, p)
		}
		if i > start {
			ops = append(ops, instruction(literal, i-start)...)
			ops = append(ops, data[start:i]...)
		}
		end := i + strideSize
		for end+strideSize <= len(data) && bytes.Equal(data[i:i+strideSize], data[end:end+strideSize]) {
			end += strideSize
		}
		ops = append(ops, instruction(dictionary, id, (end-i)/strideSize)...)
		i, start = end, end
	}
	if len(parents) == 0 {
		return nil
	}
	if start < len(data) {
		ops = append(ops, instruction(literal, len(data)-start)...)
		ops = append(ops, data[start:]...)
	}
	b := appendInt(nil, len(parents))
	for _, p := range parents {
		b = appendInt(b, len(p))
		b = append(b, p[:]...)
	}
	return append(b, ops...)
}

func matchKey(data []byte) uint16 {
	return uint16(binary.LittleEndian.Uint32(data) * 2654435761 >> 16)
}
