package padat

import (
	"context"
	"encoding/binary"
	"math/bits"
)

// rollingIndex indexes input once in reader order. A batch's workers read
// only entries within their immutable input ranges. The ring also holds the
// full history needed by the earliest outstanding block.
type rollingIndex struct {
	head   []uint32
	links  []uint32
	mask   uint64
	window uint32
	epoch  uint64
	next   uint64
	keyLen int
}

// A nearly uniform prefix in the first indexed block favors the smaller table.
// Keep the selected width for this stream so worker scheduling does not affect
// the index. An explicit hash width bypasses this heuristic.
func (c Config) rollingHashBits(first []byte) int {
	if c.adaptiveHash && len(first) >= 16<<10 {
		sample := first[:4096]
		if entropyBits(histogram(sample), len(sample)) > 7.93 {
			return 17
		}
	}
	return max(17, c.MatchHashBits)
}

func newRollingIndex(block, window, workers, hashBits, keyLen int) *rollingIndex {
	span := window + workers*block
	size := 1 << bits.Len(uint(span-1))
	r := &rollingIndex{
		head:   make([]uint32, 1<<hashBits),
		links:  make([]uint32, size),
		mask:   uint64(size - 1),
		window: uint32(window),
		keyLen: keyLen,
	}
	return r
}

type rollingView struct {
	links       []uint32
	start, mask uint64
	keyLen      int
}

const rollingDistanceBits = 21
const rollingDistanceMask = (1 << rollingDistanceBits) - 1

func (r *rollingIndex) add(data []byte, prefix int, start uint64) rollingView {
	base := start - uint64(prefix)
	shift := 32 - bits.TrailingZeros(uint(len(r.head)))
	// Finish the previous block's boundary windows and catch up on any
	// generator-only blocks still within the current history window.
	available := max(base, r.next)
	i := int(available - base)
	// The newest stamp belongs to the same epoch as the first key in
	// almost every block. The tail and epoch boundary use the general loop.
	end := len(data) - 7
	if r.keyLen == 5 && i < end && (available+1)>>32 == (base+uint64(end))>>32 {
		epoch := (available + 1) >> 32
		if epoch != r.epoch {
			clear(r.head)
			r.epoch = epoch
		}
		head, links, mask, window := r.head, r.links, r.mask, r.window
		for ; i < end; i++ {
			keyBytes := binary.LittleEndian.Uint64(data[i:])
			hash := uint32(keyBytes)*0x9e3779b1 + uint32(byte(keyBytes>>32))*0x85ebca77
			key := hash >> shift
			pos := base + uint64(i)
			stamp := uint32(pos + 1)
			prev := head[key]
			head[key] = stamp
			dist := stamp - prev
			entry := hash << rollingDistanceBits
			if prev != 0 && dist <= window {
				entry |= dist
			}
			links[pos&mask] = entry
		}
		r.next = base + uint64(i)
	}
	for ; i+r.keyLen <= len(data); i++ {
		pos := base + uint64(i)
		// The 32-bit table holds positions within the current epoch.
		// Resetting at wrap discards only matches across that boundary.
		stamp := pos + 1
		if epoch := stamp >> 32; epoch != r.epoch {
			clear(r.head)
			r.epoch = epoch
		}
		keyBytes := word(data[i:])
		hash := keyBytes * 0x9e3779b1
		if r.keyLen >= 5 {
			hash += uint32(data[i+4]) * 0x85ebca77
			if r.keyLen == 6 {
				hash += uint32(data[i+5]) * 0xc2b2ae3d
			}
		}
		key := hash >> shift
		prev := r.head[key]
		dist := uint32(stamp) - prev
		r.head[key] = uint32(stamp)
		entry := hash << rollingDistanceBits
		if prev != 0 && dist <= r.window {
			entry |= dist
		}
		r.links[pos&r.mask] = entry
		r.next = pos + 1
	}
	return rollingView{r.links, base, r.mask, r.keyLen}
}

func (v rollingView) lookup(data []byte, at int, cfg parseOptions) (lzMatch, lzMatch) {
	return v.lookupBeyond(data, at, cfg, 0)
}

// A lazy candidate must beat the current match by more than one byte. Probe
// that byte before extending the candidate, without changing the parse.
func (v rollingView) lookupBeyond(data []byte, at int, cfg parseOptions, minimum int) (lzMatch, lzMatch) {
	best, near := lzMatch{at: at}, lzMatch{at: at}
	capLen := min(len(data)-at, cfg.maxLength)
	if capLen < v.keyLen || capLen <= minimum {
		return best, near
	}
	key := word(data[at:])
	pos := v.start + uint64(at)
	node := v.links[pos&v.mask]
	d := int(node & rollingDistanceMask)
	fingerprint := node >> rollingDistanceBits
	lower := min(at, cfg.window)
	longest := minimum
	for seen := 0; seen < cfg.depth && d > 0 && d <= lower; seen++ {
		p := at - d
		prev := v.links[(pos-uint64(d))&v.mask]
		if prev>>rollingDistanceBits == fingerprint && (longest == 0 || data[at+longest] == data[p+longest]) && word(data[p:]) == key {
			length := 4 + matchLength(data[at+4:at+capLen], data[p+4:p+capLen])
			if near.length == 0 {
				near = lzMatch{at, length, d}
			}
			if length > longest {
				best = lzMatch{at, length, d}
				longest = length
			}
			if length == capLen || length >= 96 {
				break
			}
		}
		step := int(prev & rollingDistanceMask)
		if step == 0 {
			break
		}
		d += step
	}
	return best, near
}

func (w *matchWorkspace) parseRolling(ctx context.Context, data []byte, prefix int, cfg parseOptions) ([]lzMatch, uint64) {
	w.matches = w.matches[:0]
	var visits uint64
	nextPoll := prefix
	for at := prefix; at+w.rolling.keyLen <= len(data); {
		if at >= nextPoll {
			if searchStopped(ctx, cfg.deadline) {
				return nil, visits
			}
			nextPoll = at + 4096
		}
		best, near := w.rolling.lookup(data, at, cfg)
		visits++
		if best.length == 0 {
			at++
			continue
		}
		if near.length+1 >= best.length && near.distance < best.distance/8 {
			best = near
		}
		if cfg.parser == LazyParser && best.length < 64 && at+w.rolling.keyLen < len(data) {
			next, _ := w.rolling.lookupBeyond(data, at+1, cfg, best.length+1)
			visits++
			if next.length > best.length+1 {
				best = next
			}
		}
		w.matches = append(w.matches, best)
		at = best.at + best.length
	}
	return w.matches, visits
}

// coverage samples verified four-byte hits from the newest link at evenly
// spaced locations. It is only a candidate screening heuristic.
func (v rollingView) coverage(data []byte, prefix int) float64 {
	var hits, samples int
	for i := prefix; i+v.keyLen <= len(data); i += max(1, (len(data)-prefix)/256) {
		samples++
		d := int(v.links[(v.start+uint64(i))&v.mask] & rollingDistanceMask)
		if d > 0 && d <= i && word(data[i:]) == word(data[i-d:]) {
			hits++
		}
	}
	if samples == 0 {
		return 0
	}
	return float64(hits) / float64(samples)
}

// sampleDepth estimates the gain from chasing older links over the block.
// Match lengths are capped during sampling so a long periodic run does not
// dominate the decision or make the sampling pass expensive.
func (v rollingView) sampleDepth(data []byte, prefix int, cfg parseOptions) int {
	shallow, deep := cfg, cfg
	shallow.depth, shallow.maxLength = 3, 64
	deep.maxLength = 64
	total, gain := 0, 0
	step := max(1, (len(data)-prefix)/192)
	for i := prefix; i+v.keyLen <= len(data); i += step {
		first, _ := v.lookup(data, i, shallow)
		best, _ := v.lookup(data, i, deep)
		total += best.length
		gain += best.length - first.length
	}
	if gain*16 < max(total, 192) {
		return shallow.depth
	}
	return cfg.depth
}
