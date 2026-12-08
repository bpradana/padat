package padat

import (
	"context"
	"math"
)

const predictorTag = 10

type planeChoice struct {
	width     int
	deltas    byte
	estimated float64
}

// probePlanes estimates symbol cost on evenly spaced, width-aligned windows.
func probePlanes(data []byte, width int) planeChoice {
	var raw, delta [8][256]int
	var counts [8]int
	step := max(128, ((len(data)/8)+7)&^7)
	for start := 0; start < len(data); start += step {
		for i := start; i < min(start+128, len(data)); i++ {
			b, prior := data[i], byte(0)
			if i >= width {
				prior = data[i-width]
			}
			lane := i & (width - 1)
			raw[lane][b]++
			delta[lane][b-prior]++
			counts[lane]++
		}
	}
	p := planeChoice{width: width}
	for i, n := range counts[:width] {
		a, d := entropyBits(raw[i], n), entropyBits(delta[i], n)
		if d+.03 < a {
			p.deltas |= 1 << i
		}
		p.estimated += min(a, d) * float64((len(data)+width-1-i)/width) / 8
	}
	return p
}

func promisingPlanes(data []byte) planeChoice {
	best := planeChoice{estimated: math.Inf(1)}
	for _, width := range [...]int{2, 4, 8} {
		choice := probePlanes(data, width)
		choice.estimated += float64(width * 24)
		if choice.estimated < best.estimated {
			best = choice
		}
	}
	return best
}

func encodePlanes(data []byte, choice planeChoice, c Config, scratch []byte) ([]byte, []byte) {
	return encodePlanesInto(nil, data, choice, c, scratch, nil)
}

func encodePlanesInto(dst, data []byte, choice planeChoice, c Config, scratch []byte, entropy *[]byte) ([]byte, []byte) {
	width := choice.width
	scratch = resize(scratch, (len(data)+width-1)/width)
	dst = append(dst[:0], byte(width), choice.deltas)
	for lane := range width {
		next, prior := 0, byte(0)
		encodeDelta := choice.deltas&(1<<lane) != 0
		for i := lane; i < len(data); i += width {
			b := data[i]
			if encodeDelta {
				scratch[next] = b - prior
			} else {
				scratch[next] = b
			}
			prior = b
			next++
		}
		dst = packSectionChoice(dst, scratch[:next], c.Entropy, c.Mode == "fast", false, c.InterleavedEntropy, c.WordEntropy, entropy)
	}
	return dst, scratch
}

func decodePlanes(ctx context.Context, payload []byte, n int, stats *Stats) ([]byte, error) {
	return (&decodeWorkspace{}).decodePlanes(ctx, payload, n, stats)
}

func (w *decodeWorkspace) decodePlanes(ctx context.Context, payload []byte, n int, stats *Stats) ([]byte, error) {
	c := cursor{data: payload}
	width, flags := int(c.byte()), int(c.byte())
	if c.bad || (width != 2 && width != 4 && width != 8) || flags >= 1<<width {
		return nil, ErrFormat
	}
	stats.MetadataBytes += 2
	w.output = resize(w.output, n)
	out := w.output
	hasEntropy := false
	for lane := range width {
		length := (n + width - 1 - lane) / width
		data, entropy, err := sectionInto(ctx, &c, length, true, false, w.interleaved, w.wordEntropy, stats, &w.lanes[lane])
		if err != nil {
			return nil, err
		}
		if len(data) != length {
			return nil, ErrFormat
		}
		hasEntropy = hasEntropy || entropy
		i := lane
		if flags&(1<<lane) != 0 {
			var prior byte
			for _, b := range data {
				prior += b
				out[i] = prior
				i += width
			}
		} else {
			for _, b := range data {
				out[i] = b
				i += width
			}
		}
	}
	if !c.done() {
		return nil, ErrFormat
	}
	if hasEntropy {
		stats.EntropyBlocks++
	}
	return out, nil
}
