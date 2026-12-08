package padat

import (
	"context"
	"fmt"
)

type opcode byte

const (
	literal opcode = iota
	repeat
	copyBack
	concat
	slice
	delta
	xor
	stride
	sequence
	tile
	patch
	dictionary
	bitpack
)

var opNames = [...]string{"LITERAL", "REPEAT", "COPY", "CONCAT", "SLICE", "DELTA", "XOR", "STRIDE", "SEQUENCE", "TILE", "PATCH", "DICTIONARY", "BITPACK"}

type programStats struct {
	counts                         [len(opNames)]uint64
	parent, residual, instructions int
}

// execute interprets immutable literal parents and append-only output.
// COPY can overlap, but its source always precedes the byte being written.
func execute(ctx context.Context, data []byte, size int, stats *programStats) ([]byte, error) {
	c := cursor{data: data}
	parentCount := c.u(256)
	var table [256][]byte
	parents := table[:parentCount]
	parentTotal := 0
	for i := range parents {
		n := c.u(min(MaxBlockSize, len(data)) - parentTotal)
		if n == 0 {
			return nil, ErrFormat
		}
		parents[i] = c.take(n)
		parentTotal += n
	}
	if c.bad {
		return nil, ErrFormat
	}
	parentEnd := c.pos
	parent := func() []byte {
		id := c.u(len(parents) - 1)
		if c.bad {
			return nil
		}
		return parents[id]
	}
	out := make([]byte, 0, size)
	for len(out) < size {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		op := opcode(c.byte())
		if int(op) >= len(opNames) || c.bad {
			return nil, ErrFormat
		}
		left := size - len(out)
		before := len(out)
		residual := 0
		switch op {
		case literal:
			n := c.u(left)
			out = append(out, c.take(n)...)
		case repeat:
			n := c.u(left)
			v := c.byte()
			out = append(out, make([]byte, n)...)
			for i := before; i < len(out); i++ {
				out[i] = v
			}
		case copyBack:
			n, distance := c.u(left), c.u(before)
			if distance == 0 {
				return nil, ErrFormat
			}
			out = append(out, make([]byte, n)...)
			src := before - distance
			for written := 0; written < n; {
				written += copy(out[before+written:], out[src:before+written])
			}
		case concat:
			count := c.u(min(256, left))
			for i := 0; i < count; i++ {
				p := parent()
				if len(p) > size-len(out) {
					return nil, ErrFormat
				}
				out = append(out, p...)
			}
		case slice:
			p := parent()
			start := c.u(len(p))
			n := c.u(min(left, len(p)-start))
			out = append(out, p[start:start+n]...)
		case delta:
			n := c.u(left)
			differences := c.take(n)
			var v byte
			for _, d := range differences {
				v += d
				out = append(out, v)
			}
			residual = n
		case xor:
			p := parent()
			n, key := c.u(min(left, len(p))), c.byte()
			for _, v := range p[:n] {
				out = append(out, v^key)
			}
		case stride:
			n := c.u(left)
			lanes := int(c.byte())
			if lanes < 2 || lanes > min(16, n) {
				return nil, ErrFormat
			}
			values := c.take(lanes * 2)
			if c.bad {
				return nil, ErrFormat
			}
			var current [16]byte
			copy(current[:], values[:lanes])
			for i := 0; i < n; i++ {
				lane := i % lanes
				out = append(out, current[lane])
				current[lane] += values[lanes+lane]
			}
		case sequence:
			n := c.u(left)
			v, step := c.byte(), c.byte()
			for i := 0; i < n; i++ {
				out = append(out, v)
				v += step
			}
		case tile, patch:
			n := c.u(left)
			width := c.u(n)
			base := c.take(width)
			if width == 0 || c.bad {
				return nil, ErrFormat
			}
			out = append(out, make([]byte, n)...)
			copy(out[before:], base)
			for written := width; written < n; {
				written += copy(out[before+written:], out[before:before+written])
			}
			if op == patch {
				start := c.pos
				count := c.u(n)
				position := -1
				for i := 0; i < count; i++ {
					position += 1 + c.u(n-position-2)
					if c.bad || position >= n {
						return nil, ErrFormat
					}
					out[before+position] = c.byte()
				}
				residual = c.pos - start
			}
		case dictionary:
			p := parent()
			n := c.u(left)
			if len(p) == 0 || n == 0 || n > left/len(p) {
				return nil, ErrFormat
			}
			length := len(p) * n
			out = append(out, make([]byte, length)...)
			copy(out[before:], p)
			for written := len(p); written < length; {
				written += copy(out[before+written:], out[before:before+written])
			}
		case bitpack:
			n := c.u(left)
			base, width := c.byte(), int(c.byte())
			if width < 1 || width > 7 {
				return nil, ErrFormat
			}
			bits := c.take((n*width + 7) / 8)
			if c.bad {
				return nil, ErrFormat
			}
			if rem := n * width % 8; rem != 0 && bits[len(bits)-1]>>rem != 0 {
				return nil, ErrFormat
			}
			var acc uint32
			available, j := 0, 0
			mask := uint32(1<<width) - 1
			for i := 0; i < n; i++ {
				if available < width {
					acc |= uint32(bits[j]) << available
					j++
					available += 8
				}
				v := int(base) + int(acc&mask)
				if v > 255 {
					return nil, ErrFormat
				}
				out = append(out, byte(v))
				acc >>= width
				available -= width
			}
		}
		if c.bad || len(out) <= before {
			return nil, fmt.Errorf("%w: %s at output offset %d", ErrFormat, opNames[op], before)
		}
		if stats != nil {
			stats.counts[op]++
			stats.residual += residual
		}
	}
	if !c.done() {
		return nil, ErrFormat
	}
	if stats != nil {
		stats.parent = parentEnd
		stats.instructions = len(data) - parentEnd - stats.residual
	}
	return out, nil
}
