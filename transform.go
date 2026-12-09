package padat

import (
	"context"
	"time"
)

const transformTag = 9

type transformWorkspace struct {
	order, group []int32
	levels       [22]suffixLevel
}

func startCounts(counts []int32) {
	var sum int32
	for i, c := range counts {
		counts[i], sum = sum, sum+c
	}
}

func alphabet() (symbols [256]byte) {
	for i := range symbols {
		symbols[i] = byte(i)
	}
	return symbols
}

func (w *transformWorkspace) encode(ctx context.Context, data []byte, c Config, deadline time.Time) []byte {
	last, primary := w.sortedTransform(ctx, data, deadline)
	if last == nil {
		return nil
	}
	symbols := alphabet()
	positions := alphabet()
	ranks := make([]byte, 0, len(last)/2)
	var runs []byte
	for i := 0; i < len(last); {
		if i&4095 == 0 && searchStopped(ctx, deadline) {
			return nil
		}
		b := last[i]
		pos := int(positions[b])
		ranks = append(ranks, byte(pos))
		i++
		if pos == 0 {
			start := i
			for i < len(last) && last[i] == b {
				i++
			}
			runs = appendInt(runs, i-start+1)
			continue
		}
		for j := pos; j > 0; j-- {
			symbols[j] = symbols[j-1]
			positions[symbols[j]] = byte(j)
		}
		symbols[0], positions[b] = b, 0
	}
	dst := appendInt(nil, primary)
	dst = packRanks(dst, ranks, c)
	return packSection(dst, runs, c.Entropy, c.Mode == "fast")
}

func decodeTransform(ctx context.Context, payload []byte, n int, stats *Stats) ([]byte, error) {
	return (&decodeWorkspace{}).decodeTransform(ctx, payload, n, stats)
}

func (w *decodeWorkspace) decodeTransform(ctx context.Context, payload []byte, n int, stats *Stats) ([]byte, error) {
	c := cursor{data: payload}
	primary := c.u(n)
	stats.MetadataBytes += uint64(c.pos)
	ranks, first, err := w.unpackRanks(ctx, &c, n, stats)
	if err != nil {
		return nil, err
	}
	runs, second, err := sectionInto(ctx, &c, n, true, false, false, stats, &w.lanes[4])
	if err != nil {
		return nil, err
	}
	if !c.done() {
		return nil, ErrFormat
	}
	if first || second {
		stats.EntropyBlocks++
	}
	rl := cursor{data: runs}
	w.transformLast = resize(w.transformLast, n)
	last := w.transformLast
	symbols := alphabet()
	at := 0
	var counts [256]int32
	for i := range ranks.left {
		rank, ok := ranks.next()
		if !ok {
			return nil, ErrFormat
		}
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if at == n {
			return nil, ErrFormat
		}
		b := symbols[rank]
		if rank == 0 {
			length := rl.u(n - at)
			if length == 0 || rl.bad {
				return nil, ErrFormat
			}
			for k := at; k < at+length; k++ {
				last[k] = b
			}
			counts[b] += int32(length)
			at += length
		} else {
			copy(symbols[1:int(rank)+1], symbols[:rank])
			symbols[0] = b
			last[at] = b
			at++
			counts[b]++
		}
	}
	if at != n || !rl.done() {
		return nil, ErrFormat
	}
	startCounts(counts[:])
	w.transformLinks = resize(w.transformLinks, n)
	links := w.transformLinks
	for i, b := range last {
		links[i] = counts[b] + 1
		counts[b]++
	}
	w.output = resize(w.output, n)
	out := w.output
	row := 0
	for i := n - 1; i >= 0; i-- {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if row == primary {
			return nil, ErrFormat
		}
		position := row
		if row > primary {
			position--
		}
		out[i] = last[position]
		row = int(links[position])
	}
	if row != primary {
		return nil, ErrFormat
	}
	return out, nil
}
