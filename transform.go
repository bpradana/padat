package padat

import (
	"context"
	"time"
)

const transformTag = 9

type transformWorkspace struct {
	order, group, shifted, next, counts []int32
}

// bwt sorts cyclic rotations by doubling their known prefix lengths. Counting
// sort over equivalence classes keeps each pass linear.
func (w *transformWorkspace) bwt(ctx context.Context, data []byte, deadline time.Time) ([]byte, int) {
	n := len(data)
	if n == 0 {
		return nil, 0
	}
	w.order = resize(w.order, n)
	w.group = resize(w.group, n)
	w.shifted = resize(w.shifted, n)
	w.next = resize(w.next, n)
	w.counts = resize(w.counts, max(256, n))
	counts := w.counts[:256]
	clear(counts)
	for _, b := range data {
		counts[b]++
	}
	startCounts(counts)
	for i, b := range data {
		w.order[counts[b]] = int32(i)
		counts[b]++
	}
	classes := int32(1)
	w.group[w.order[0]] = 0
	for i := 1; i < n; i++ {
		if data[w.order[i]] != data[w.order[i-1]] {
			classes++
		}
		w.group[w.order[i]] = classes - 1
	}
	for shift := int32(1); shift < int32(n) && classes < int32(n); shift *= 2 {
		if searchStopped(ctx, deadline) {
			return nil, 0
		}
		counts = w.counts[:classes]
		clear(counts)
		for i, p := range w.order {
			start := p - shift
			if start < 0 {
				start += int32(n)
			}
			w.shifted[i] = start
			counts[w.group[start]]++
		}
		startCounts(counts)
		for _, p := range w.shifted {
			group := w.group[p]
			w.order[counts[group]] = p
			counts[group]++
		}
		classes = 1
		w.next[w.order[0]] = 0
		prev := w.order[0]
		prevEnd := prev + shift
		if prevEnd >= int32(n) {
			prevEnd -= int32(n)
		}
		for _, p := range w.order[1:] {
			end := p + shift
			if end >= int32(n) {
				end -= int32(n)
			}
			if w.group[p] != w.group[prev] || w.group[end] != w.group[prevEnd] {
				classes++
			}
			w.next[p] = classes - 1
			prev, prevEnd = p, end
		}
		w.group, w.next = w.next, w.group
	}
	primary := 0
	last := make([]byte, n)
	for i, start := range w.order {
		if start == 0 {
			primary = i
			last[i] = data[n-1]
		} else {
			last[i] = data[start-1]
		}
	}
	return last, primary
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
	last, primary := w.bwt(ctx, data, deadline)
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
	dst = packSection(dst, ranks, c.Entropy, c.Mode == "fast", false)
	return packSection(dst, runs, c.Entropy, c.Mode == "fast", false)
}

func decodeTransform(ctx context.Context, payload []byte, n int, stats *Stats) ([]byte, error) {
	c := cursor{data: payload}
	primary := c.u(n - 1)
	stats.MetadataBytes += uint64(c.pos)
	ranks, first, err := section(ctx, &c, n, true, false, stats)
	if err != nil {
		return nil, err
	}
	runs, second, err := section(ctx, &c, n, true, false, stats)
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
	last := make([]byte, n)
	symbols := alphabet()
	at := 0
	var counts [256]int32
	for i, rank := range ranks {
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
	links := make([]int32, n)
	for i, b := range last {
		links[i] = counts[b]
		counts[b]++
	}
	out := make([]byte, n)
	row := int32(primary)
	for i := n - 1; i >= 0; i-- {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		out[i] = last[row]
		row = links[row]
	}
	return out, nil
}
