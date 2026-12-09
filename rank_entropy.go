package padat

import "context"

func rankContext(last byte) int {
	switch {
	case last == 0:
		return 0
	case last <= 3:
		return 1
	case last <= 15:
		return 2
	default:
		return 3
	}
}

func packRanks(base, ranks []byte, c Config) []byte {
	plain := packSection(append(base, 0), ranks, c.Entropy, c.Mode == "fast")
	if len(ranks) < 2048 || c.Entropy == EntropyNone {
		return plain
	}
	var lanes [4][]byte
	var prev byte
	for _, rank := range ranks {
		k := rankContext(prev)
		lanes[k] = append(lanes[k], rank)
		prev = rank
	}
	alternative := appendInt([]byte{1}, len(ranks))
	for _, lane := range lanes {
		alternative = packSection(alternative, lane, c.Entropy, false)
	}
	if len(alternative) < len(plain)-len(base) {
		return append(base, alternative...)
	}
	return plain
}

type rankReader struct {
	flat      []byte
	lanes     [4][]byte
	left      int
	clustered bool
	prev      byte
}

func (r *rankReader) next() (byte, bool) {
	i := 0
	if r.clustered {
		i = rankContext(r.prev)
		lane := r.lanes[i]
		if len(lane) == 0 {
			return 0, false
		}
		r.prev, r.lanes[i] = lane[0], lane[1:]
	} else {
		r.prev, r.flat = r.flat[0], r.flat[1:]
	}
	return r.prev, true
}

func (w *decodeWorkspace) unpackRanks(ctx context.Context, c *cursor, n int, stats *Stats) (rankReader, bool, error) {
	kind := c.byte()
	stats.MetadataBytes++
	if c.bad || kind > 1 {
		return rankReader{}, false, ErrFormat
	}
	if kind == 0 {
		flat, coded, err := sectionInto(ctx, c, n, true, false, false, stats, &w.lanes[0])
		return rankReader{flat: flat, left: len(flat)}, coded, err
	}
	start := c.pos
	size := c.u(n)
	if size == 0 || c.bad {
		return rankReader{}, false, ErrFormat
	}
	stats.MetadataBytes += uint64(c.pos - start)
	remaining := size
	r := rankReader{left: size, clustered: true}
	entropy := false
	for i := range r.lanes {
		data, coded, err := sectionInto(ctx, c, remaining, true, false, false, stats, &w.lanes[i])
		if err != nil {
			return rankReader{}, false, err
		}
		r.lanes[i] = data
		remaining -= len(data)
		entropy = entropy || coded
	}
	if remaining != 0 {
		return rankReader{}, false, ErrFormat
	}
	return r, entropy, nil
}
