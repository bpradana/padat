package padat

import (
	"context"
	"encoding/binary"
	"math/bits"
)

const (
	onlineBucketBits   = 17
	onlineWays         = 4
	onlineLazyLimit    = 48
	onlineInsertStep   = 2
	onlinePositionBits = 21
)

// The low 21 bits encode a modular position. The high bits reject hash
// collisions before touching history. Every surviving candidate must still
// pass the actual distance and byte comparisons, including after a wrap.
const positionMask uint32 = (1 << onlinePositionBits) - 1

// The input dispatcher owns the persistent buckets. Workers receive only
// reconstructed match records, so scheduling does not change the parse.
type onlineIndex struct {
	short [][onlineWays]uint32
	long  []uint32
	next  uint64
	epoch uint64
}

func onlineKeys(data []byte) (uint32, uint32) {
	v := binary.LittleEndian.Uint64(data)
	return uint32(v)*0x9e3779b1 + uint32(byte(v>>32))*0x85ebca77,
		(uint32(v) ^ uint32(v>>32)*0x1e35a7bd) * 0x9e3779b1
}

func (m *onlineIndex) add(data []byte, absolute uint64) {
	short, long := onlineKeys(data)
	m.put(short, long, absolute)
}

func (m *onlineIndex) put(short, long uint32, absolute uint64) {
	if epoch := (absolute + 1) >> 32; epoch != m.epoch {
		clear(m.short)
		clear(m.long)
		m.epoch = epoch
	}
	stamp := uint32(absolute+1) & positionMask
	shortStamp := stamp | short<<onlinePositionBits
	slot := &m.short[short>>(32-onlineBucketBits)]
	*slot = [onlineWays]uint32{shortStamp, slot[0], slot[1], slot[2]}
	m.long[long>>(32-onlineBucketBits)] = stamp | long<<onlinePositionBits
}

// Approximate the offset-lane price in quarter bits. A recent distance
// uses a short class without raw offset bits.
func onlinePrice(distance int, recent recentOffsets) int {
	if distance == recent[0] {
		return 3
	}
	if distance == recent[1] || distance == recent[2] {
		return 7
	}
	return bits.Len(uint(distance))*4 + 5
}

func (m *onlineIndex) lookup(data []byte, at int, base uint64, cfg parseOptions, minimum int, key, largeKey uint32) lzMatch {
	limit := min(len(data)-at, cfg.maxLength)
	best := lzMatch{at: at}
	if minimum >= limit || (base+uint64(at)+1)>>32 != m.epoch {
		return best
	}
	target := data[at : at+limit]
	short := m.short[key>>(32-onlineBucketBits)]
	candidates := [onlineWays + 1]uint32{short[0], m.long[largeKey>>(32-onlineBucketBits)], short[1], short[2], short[3]}
	maxDistance := uint32(min(at, cfg.window))
	stamp := uint32(base + uint64(at) + 1)
	wordKey := word(target)
	for i, prior := range candidates[:min(cfg.depth, len(candidates))] {
		d := (stamp - prior) & positionMask
		fingerprint := key << onlinePositionBits
		if i == 1 {
			fingerprint = largeKey << onlinePositionBits
		}
		if prior == 0 || prior&^positionMask != fingerprint || d == 0 || d > maxDistance ||
			i != 0 && (prior^candidates[0])&positionMask == 0 || i > 1 && (prior^candidates[1])&positionMask == 0 {
			continue
		}
		p := at - int(d)
		if word(data[p:]) != wordKey || data[p+minimum] != target[minimum] {
			continue
		}
		length := 4 + matchLength(target[4:], data[p+4:p+limit])
		if length > minimum {
			best = lzMatch{at, length, int(d)}
			minimum = length
			if length == limit || length >= 96 {
				break
			}
		}
	}
	return best
}

func (m *onlineIndex) lookupCost(data []byte, at int, base uint64, cfg parseOptions, minimum int, key, largeKey uint32, recent recentOffsets, literalPrice int) lzMatch {
	limit := min(len(data)-at, cfg.maxLength)
	best := lzMatch{at: at}
	if minimum >= limit || (base+uint64(at)+1)>>32 != m.epoch {
		return best
	}
	target := data[at : at+limit]
	short := m.short[key>>(32-onlineBucketBits)]
	candidates := [onlineWays + 1]uint32{short[0], m.long[largeKey>>(32-onlineBucketBits)], short[1], short[2], short[3]}
	maxDistance := uint32(min(at, cfg.window))
	stamp := uint32(base + uint64(at) + 1)
	wordKey := word(target)
	score := minimum*literalPrice - 1000
	for i, prior := range candidates[:min(cfg.depth, len(candidates))] {
		d := (stamp - prior) & positionMask
		fingerprint := key << onlinePositionBits
		if i == 1 {
			fingerprint = largeKey << onlinePositionBits
		}
		if prior == 0 || prior&^positionMask != fingerprint || d == 0 || d > maxDistance ||
			i != 0 && (prior^candidates[0])&positionMask == 0 || i > 1 && (prior^candidates[1])&positionMask == 0 {
			continue
		}
		p := at - int(d)
		// Test only a length that might beat the best score, allowing
		// cheaper distances to compete with slightly longer matches.
		required := max(minimum, best.length-4)
		if d > 2048 && best.distance != 0 && int(d) > best.distance/4 &&
			int(d) != recent[0] && int(d) != recent[1] && int(d) != recent[2] {
			required = max(required, best.length)
		}
		required = min(limit-1, required)
		if word(data[p:]) != wordKey || data[p+required] != target[required] {
			continue
		}
		length := 4 + matchLength(target[4:], data[p+4:p+limit])
		candidate := length*literalPrice - onlinePrice(int(d), recent)
		if length > minimum && candidate > score {
			best = lzMatch{at, length, int(d)}
			score = candidate
			if length == limit || length >= 96 {
				break
			}
		}
	}
	return best
}

func (m *onlineIndex) parse(ctx context.Context, dst []lzMatch, data []byte, prefix int, start uint64, cfg parseOptions) ([]lzMatch, uint64, bool) {
	if m.short == nil {
		m.short = make([][onlineWays]uint32, 1<<onlineBucketBits)
		m.long = make([]uint32, 1<<onlineBucketBits)
	}
	base := start - uint64(prefix)
	end := len(data) - 7
	for i := int(max(base, m.next) - base); i < min(prefix, end); i++ {
		m.add(data[i:], base+uint64(i))
	}
	if cfg.skipNoise && len(data)-prefix >= 16<<10 && m.noise(data, prefix, base, end, cfg) {
		for at := prefix; at < end; at += 4 {
			if (at-prefix)&4095 == 0 && ctx.Err() != nil {
				return nil, 0, false
			}
			m.add(data[at:], base+uint64(at))
		}
		m.next = base + uint64(end)
		return dst, 0, true
	}

	var visits uint64
	var recent recentOffsets
	literalPrice := max(12, int(entropyBits(histogram(data[prefix:min(len(data), prefix+512)]), min(512, len(data)-prefix))*4))
	nextPoll := prefix
	for at := prefix; at < end; {
		if at >= nextPoll {
			if err := ctx.Err(); err != nil {
				return nil, visits, false
			}
			nextPoll = at + 4096
		}
		key, longKey := onlineKeys(data[at:])
		best := m.lookupCost(data, at, base, cfg, 4, key, longKey, recent, literalPrice)
		visits++
		m.put(key, longKey, base+uint64(at))
		next := at + 1
		if best.length == 0 {
			at = next
			continue
		}
		if cfg.parser == LazyParser && best.length < onlineLazyLimit && next < end {
			short, long := onlineKeys(data[next:])
			threshold := best.length + 1
			if best.length < 24 && best.distance >= 512 {
				threshold = max(4, best.length-2)
			}
			alt := m.lookup(data, next, base, cfg, threshold, short, long)
			visits++
			if alt.length > 0 && (alt.length > best.length+2 ||
				alt.length*literalPrice-onlinePrice(alt.distance, recent) >
					best.length*literalPrice-onlinePrice(best.distance, recent)+literalPrice/2) {
				best = alt
			}
		}
		at = best.at + best.length
		recent.push(best.distance)
		stop := min(at, end)
		for i := next; i < stop; {
			m.add(data[i:], base+uint64(i))
			if i+8 < stop && best.length >= 28 {
				i += onlineInsertStep
			} else {
				i++
			}
		}
		dst = append(dst, best)
	}
	m.next = base + uint64(max(0, end))
	return dst, visits, false
}

func (m *onlineIndex) noise(data []byte, prefix int, base uint64, end int, cfg parseOptions) bool {
	raw := data[prefix:]
	var counts [256]int
	for i := range 4096 {
		counts[raw[i]]++
		counts[raw[len(raw)/2+i]]++
		counts[raw[len(raw)-4096+i]]++
	}
	if entropyBits(counts, 12288) < 7.97 || sampledStructure(raw) {
		return false
	}
	// Four-byte matches arise by chance in random history. Verify a longer
	// match at sample positions before dropping the parser.
	step := max(1, (end-prefix)/64)
	for i := prefix; i < end; i += step {
		a, b := onlineKeys(data[i:])
		if m.lookup(data, i, base, cfg, 7, a, b).length != 0 {
			return false
		}
	}
	return true
}
