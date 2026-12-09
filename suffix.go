package padat

import (
	"context"
	"time"
)

type suffixLevel struct {
	sType                             []bool
	counts, cursor                    []int32
	landmarks, names, reduced, sorted []int32
}

// inducedSuffixes sorts a sentinel-terminated integer alphabet. A suffix
// is S-type when it sorts before its successor. Landmarks are L-to-S
// transitions. Their names form a smaller suffix problem when ties remain.
func inducedSuffixes(symbols []int32, alphabet int, order []int32, levels []suffixLevel) {
	level := &levels[0]
	n := len(symbols)
	if n == 1 {
		order[0] = 0
		return
	}
	level.sType = resize(level.sType, n)
	sType := level.sType
	sType[n-1] = true
	for i := n - 2; i >= 0; i-- {
		sType[i] = symbols[i] < symbols[i+1] || symbols[i] == symbols[i+1] && sType[i+1]
	}
	isLandmark := func(i int) bool { return i > 0 && sType[i] && !sType[i-1] }

	level.counts = resize(level.counts, alphabet)
	level.cursor = resize(level.cursor, alphabet)
	counts, cursor := level.counts, level.cursor
	clear(counts)
	landmarks := level.landmarks[:0]
	for i, a := range symbols {
		counts[a]++
		if isLandmark(i) {
			landmarks = append(landmarks, int32(i))
		}
	}
	level.landmarks = landmarks
	buckets := func(tail bool) {
		var total int32
		for i, count := range counts {
			if tail {
				total += count
			}
			cursor[i] = total
			if !tail {
				total += count
			}
		}
	}
	induce := func(anchors []int32) {
		for i := range order {
			order[i] = -1
		}
		buckets(true)
		for i := len(anchors) - 1; i >= 0; i-- {
			p := anchors[i]
			a := symbols[p]
			cursor[a]--
			order[cursor[a]] = p
		}
		buckets(false)
		for i := 0; i < n; i++ {
			if p := order[i] - 1; p >= 0 && !sType[p] {
				a := symbols[p]
				order[cursor[a]] = p
				cursor[a]++
			}
		}
		buckets(true)
		for i := n - 1; i >= 0; i-- {
			if p := order[i] - 1; p >= 0 && sType[p] {
				a := symbols[p]
				cursor[a]--
				order[cursor[a]] = p
			}
		}
	}

	induce(landmarks)
	level.names = resize(level.names, (n+1)/2) // Landmarks cannot be adjacent.
	names := level.names
	var previous = -1
	var name int32 = -1
	for _, pos := range order {
		p := int(pos)
		if !isLandmark(p) {
			continue
		}
		same := previous >= 0
		if same {
			for d := 0; ; d++ {
				x, y := previous+d, p+d
				if x >= n || y >= n || symbols[x] != symbols[y] || sType[x] != sType[y] {
					same = false
					break
				}
				if d > 0 && (isLandmark(x) || isLandmark(y)) {
					same = isLandmark(x) && isLandmark(y)
					break
				}
			}
		}
		if !same {
			name++
		}
		names[p/2] = name
		previous = p
	}
	level.reduced = resize(level.reduced, len(landmarks))
	level.sorted = resize(level.sorted, len(landmarks))
	reduced, sorted := level.reduced, level.sorted
	for i, p := range landmarks {
		reduced[i] = names[p/2]
	}
	if int(name)+1 == len(landmarks) {
		for i, label := range reduced {
			sorted[label] = int32(i)
		}
	} else {
		inducedSuffixes(reduced, int(name)+1, sorted, levels[1:])
	}
	for i, p := range sorted {
		sorted[i] = landmarks[p]
	}
	induce(sorted)
}

// sortedTransform omits the virtual sentinel from the last column. The stored
// row identifies the sentinel position among the n+1 rows.
func (w *transformWorkspace) sortedTransform(ctx context.Context, data []byte, deadline time.Time) ([]byte, int) {
	if searchStopped(ctx, deadline) {
		return nil, 0
	}
	n := len(data)
	w.order = resize(w.order, n+1)
	w.group = resize(w.group, n+1)
	for i, b := range data {
		w.group[i] = int32(b) + 1
	}
	w.group[n] = 0
	inducedSuffixes(w.group, 257, w.order, w.levels[:])
	if searchStopped(ctx, deadline) {
		return nil, 0
	}
	last := make([]byte, n)
	primary, written := 0, 0
	for row, suffix := range w.order {
		if suffix == 0 {
			primary = row
		} else {
			last[written] = data[suffix-1]
			written++
		}
	}
	return last, primary
}
