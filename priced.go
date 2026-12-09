package padat

import (
	"context"
	"math"
	"math/bits"
	"slices"
	"time"
)

// Prices use sixteenths of a bit and are estimated from a preliminary parse.
type lanePrices struct {
	literal, command, offset [256]int32
}

func symbolPrices(data []byte) (prices [256]int32) {
	counts := histogram(data)
	for i, n := range counts {
		prices[i] = int32(math.Round(16 * math.Log2(float64(len(data)+256)/float64(n+1))))
	}
	return
}

func pricesFromLanes(b *lzBuffers) lanePrices {
	return lanePrices{symbolPrices(b.literals), symbolPrices(b.commands), symbolPrices(b.offsets)}
}

func (p *lanePrices) commandPrice(gap, length int) int32 {
	code := length - 2
	cost := p.command[(min(gap, 15)<<4)|min(code, 15)]
	for _, n := range [...]int{gap, code} {
		if n >= 15 {
			value := n - 15
			for value >= 128 {
				cost += p.command[byte(value)|128]
				value >>= 7
			}
			cost += p.command[byte(value)]
		}
	}
	return cost
}

type pricePath struct {
	price                int32
	from, distance, last int32
	recent               [3]int32
}

type pricedParser struct {
	paths        []pricePath
	heads, links []uint32
	matches      []lzMatch
}

func (o *pricedParser) parse(ctx context.Context, input []byte, prefix, window, depth int, p lanePrices, deadline time.Time) ([]lzMatch, error) {
	n := len(input) - prefix
	o.paths = resize(o.paths, n+1)
	o.heads = resize(o.heads, 1<<18)
	o.links = resize(o.links, len(input))
	clear(o.heads)
	o.paths[0] = pricePath{}
	for i := 1; i <= n; i++ {
		o.paths[i].price = 1 << 30
	}
	key := func(at int) uint32 { return word(input[at:]) * 0x9e3779b1 >> 14 }
	insert := func(at int, hash uint32) {
		o.links[at], o.heads[hash] = o.heads[hash], uint32(at+1)
	}
	for i := 0; i < prefix && i+4 <= len(input); i++ {
		insert(i, key(i))
	}
	for i := 0; i < n; i++ {
		if i&4095 == 0 {
			if searchStopped(ctx, deadline) {
				return nil, ctx.Err()
			}
		}
		path := o.paths[i]
		at := prefix + i
		if price := path.price + p.literal[input[at]]; price < o.paths[i+1].price {
			o.paths[i+1] = pricePath{price, int32(i), 0, path.last, path.recent}
		}
		if i+4 > n {
			continue
		}
		limit := min(n-i, 512)
		target := word(input[at:])
		hash := key(at)
		nearest := [4]lzMatch{}
		longest := [4]lzMatch{}
		for link, probes := o.heads[hash], 0; probes < depth && link != 0; probes++ {
			pos := int(link) - 1
			distance := at - pos
			if distance > window {
				break
			}
			if word(input[pos:]) == target {
				band := 0
				switch {
				case distance >= 32768:
					band = 3
				case distance >= 2048:
					band = 2
				case distance >= 128:
					band = 1
				}
				if longest[band].length == 0 || longest[band].length < limit && input[at+longest[band].length] == input[pos+longest[band].length] {
					length := 4 + matchLength(input[at+4:at+limit], input[pos+4:pos+limit])
					m := lzMatch{at, length, distance}
					if nearest[band].length == 0 {
						nearest[band] = m
					}
					if length > longest[band].length {
						longest[band] = m
					}
				}
			}
			link = o.links[pos]
		}
		insert(at, hash)

		relax := func(m lzMatch) {
			if m.length < 4 {
				return
			}
			recent := recentOffsets{int(path.recent[0]), int(path.recent[1]), int(path.recent[2])}
			code := recent.push(m.distance)
			width := 0
			if code == 3 {
				width = bits.Len(uint(m.distance)) - 1
				code += width
			}
			base := path.price + p.offset[code] + int32(width*16)
			gap := i - int(path.last)
			relaxLength := func(length int) {
				end := i + length
				price := base + p.commandPrice(gap, length)
				if price < o.paths[end].price {
					o.paths[end] = pricePath{price, int32(i), int32(m.distance), int32(end),
						[3]int32{int32(recent[0]), int32(recent[1]), int32(recent[2])}}
				}
			}
			for _, length := range [...]int{4, 5, 6, 8, 12, 16, 24, 32, 48, 64, 96, 128, 192, 256, 384} {
				if length >= m.length {
					break
				}
				relaxLength(length)
			}
			relaxLength(m.length)
		}
		for j, m := range longest {
			relax(m)
			if nearest[j] != m {
				relax(nearest[j])
			}
		}
		for _, prev := range path.recent {
			d := int(prev)
			if d > 0 && d <= min(at, window) && word(input[at-d:]) == target {
				length := 4 + matchLength(input[at+4:at+limit], input[at-d+4:at-d+limit])
				relax(lzMatch{at, length, d})
			}
		}
	}
	o.matches = o.matches[:0]
	for end := n; end > 0; {
		path := o.paths[end]
		begin := int(path.from)
		if path.distance != 0 {
			o.matches = append(o.matches, lzMatch{prefix + begin, end - begin, int(path.distance)})
		}
		end = begin
	}
	slices.Reverse(o.matches)
	return o.matches, nil
}
