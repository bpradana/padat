package padat

import (
	"context"
	"encoding/binary"
	"math/bits"
	"time"
)

const MaxWindowSize = 1 << 20

type lzMatch struct {
	at, length, distance int
}

type parseOptions struct {
	skipNoise                          bool
	parser                             Parser
	window, depth, hashBits, maxLength int
	historyStride                      int
	deadline                           time.Time
}

type matchWorkspace struct {
	head, chain          []uint32
	priced               pricedParser
	matches              []lzMatch
	transform            transformWorkspace
	streams              lzBuffers
	lzPayload            [3][]byte
	planes, planePayload []byte
	entropyPayload       [2][]byte
	next                 int
	online               bool
	onlineVisits         uint64
	screenedRaw          bool
}

func resize[T any](b []T, size int) []T {
	if cap(b) < size {
		return make([]T, size)
	}
	return b[:size]
}

func word(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }

func matchLength(a, b []byte) int {
	n := len(a)
	i := 0
	for ; i+8 <= n; i += 8 {
		difference := binary.LittleEndian.Uint64(a[i:]) ^ binary.LittleEndian.Uint64(b[i:])
		if difference != 0 {
			return i + bits.TrailingZeros64(difference)/8
		}
	}
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

// lookup maintains monotonically indexed, bounded backward chains.
func (w *matchWorkspace) lookup(data []byte, at int, cfg parseOptions) (lzMatch, lzMatch) {
	best, close := lzMatch{at: at}, lzMatch{at: at}
	if at+4 > len(data) {
		return best, close
	}
	for ; w.next < at; w.next++ {
		// The fastest parser sparsely indexes positions far inside a match.
		if cfg.depth == 1 && w.next < at-8 && w.next&3 != 0 {
			continue
		}
		h := word(data[w.next:]) * 0x9e3779b1 >> (32 - cfg.hashBits)
		if cfg.depth > 1 {
			w.chain[w.next] = w.head[h]
		}
		w.head[h] = uint32(w.next + 1)
	}
	v := word(data[at:])
	key := v * 0x9e3779b1 >> (32 - cfg.hashBits)
	from := w.head[key]
	lower := max(0, at-cfg.window)
	capLen := min(len(data)-at, cfg.maxLength)
	for probes := 0; probes < cfg.depth && from != 0; probes++ {
		p := int(from) - 1
		if p < lower {
			break
		}
		if word(data[p:]) == v && (close.length == 0 || data[at+best.length] == data[p+best.length]) {
			n := 4 + matchLength(data[at+4:at+capLen], data[p+4:p+capLen])
			if close.length == 0 {
				close = lzMatch{at, n, at - p}
			}
			if n > best.length {
				best = lzMatch{at, n, at - p}
			}
			if n == capLen || (cfg.depth <= 12 && n >= 96) {
				break
			}
		}
		if cfg.depth == 1 {
			break
		}
		from = w.chain[p]
	}
	return best, close
}

func (w *matchWorkspace) parse(ctx context.Context, data []byte, prefix int, cfg parseOptions) ([]lzMatch, uint64) {
	w.head = resize(w.head, 1<<cfg.hashBits)
	clear(w.head)
	if cfg.depth > 1 {
		w.chain = resize(w.chain, len(data))
	}
	dense := max(0, prefix-(32<<10))
	stride := max(1, cfg.historyStride)
	w.next = 0
	for w.next < prefix && w.next+4 <= len(data) {
		key := word(data[w.next:]) * 0x9e3779b1 >> (32 - cfg.hashBits)
		if cfg.depth > 1 {
			w.chain[w.next] = w.head[key]
		}
		w.head[key] = uint32(w.next + 1)
		if w.next < dense {
			w.next = min(dense, w.next+stride)
		} else {
			w.next++
		}
	}
	w.matches = w.matches[:0]
	var visits uint64
	for at := prefix; at+4 <= len(data); {
		if visits&255 == 0 && searchStopped(ctx, cfg.deadline) {
			return nil, visits
		}
		best, close := w.lookup(data, at, cfg)
		visits++
		if best.length == 0 {
			at++
			continue
		}
		if close.length+1 >= best.length && close.distance < best.distance/8 {
			best = close
		}
		if cfg.parser == LazyParser && best.length < 64 && at+5 <= len(data) {
			next, _ := w.lookup(data, at+1, cfg)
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
