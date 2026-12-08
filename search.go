package padat

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

const grid = 128

type edge struct {
	to   int
	code []byte // nil denotes a literal referencing immutable input
	cost int
}

type graph struct {
	data  []byte
	edges [][]edge
}

func (g graph) offset(node int) int { return min(node*grid, len(g.data)) }
func (g graph) literal(from, to int) edge {
	n := g.offset(to) - g.offset(from)
	return edge{to: to, cost: n + 1 + intSize(n)}
}
func (g graph) end() int { return len(g.edges) - 1 }

func buildGraph(ctx context.Context, deadline time.Time, data []byte) (graph, bool) {
	end := (len(data) + grid - 1) / grid
	g := graph{data: data, edges: make([][]edge, end+1)}
	const maxEdges = 9
	arena := make([]edge, end*maxEdges)
	var last [1 << 16]int
	indexed := 0
	for from := 0; from < end; from++ {
		if from%8 == 0 && searchStopped(ctx, deadline) {
			return graph{}, false
		}
		pos := g.offset(from)
		base := from * maxEdges
		next := arena[base : base : base+maxEdges]
		for _, advance := range [...]int{1, 2, 8, 32, 128} {
			to := min(end, from+advance)
			next = append(next, g.literal(from, to))
			if to == end {
				break
			}
		}
		for _, advance := range [...]int{1, 4, 16} {
			to := min(end, from+advance)
			if code := detect(data[pos:g.offset(to)], false); code != nil {
				next = append(next, edge{to, code, len(code)})
			}
			if to == end {
				break
			}
		}
		for ; indexed < pos; indexed++ {
			if indexed+4 <= len(data) {
				last[matchKey(data[indexed:])] = indexed + 1
			}
		}
		if pos+4 <= len(data) {
			prev := last[matchKey(data[pos:])] - 1
			if prev >= 0 {
				for _, advance := range [...]int{32, 8, 2, 1} {
					to := min(end, from+advance)
					n := g.offset(to) - pos
					if n >= 8 && bytes.Equal(data[pos:pos+n], data[prev:prev+n]) {
						code := instruction(copyBack, n, pos-prev)
						next = append(next, edge{to, code, len(code)})
						break
					}
				}
			}
		}
		g.edges[from] = next
	}
	return g, true
}

type path struct {
	steps []edge
	cost  int
	hash  uint64
}

func newPath(steps []edge) path {
	p := path{steps: steps, cost: 1, hash: 14695981039346656037}
	for _, e := range steps {
		p.cost += e.cost
		p.hash = (p.hash ^ uint64(e.to)) * 1099511628211
		for _, b := range e.code {
			p.hash = (p.hash ^ uint64(b)) * 1099511628211
		}
	}
	return p
}

// Prefix cost includes the dictionary-count byte. Container framing is added
// when ranking completed programs.
func (g graph) marshal(p path) []byte {
	b := make([]byte, 1, p.cost)
	from := 0
	for _, e := range p.steps {
		if e.code == nil {
			data := g.data[g.offset(from):g.offset(e.to)]
			b = append(b, instruction(literal, len(data))...)
			b = append(b, data...)
		} else {
			b = append(b, e.code...)
		}
		from = e.to
	}
	return b
}

func searchStopped(ctx context.Context, deadline time.Time) bool {
	return ctx.Err() != nil || !deadline.IsZero() && time.Now().After(deadline)
}

func (g graph) greedyRange(from, end int, rng *rand.Rand) []edge {
	var steps []edge
	for from < end {
		best, second := g.literal(from, end), edge{}
		bestScore, secondScore := 0.0, -1.0
		for _, e := range g.edges[from] {
			if e.to > end {
				continue
			}
			length := g.offset(e.to) - g.offset(from)
			score := float64(length+1+intSize(length)-e.cost) / float64(length)
			if e.code == nil {
				// Skip to a nearby generator without breaking long literal runs otherwise.
				if e.to < end {
					for _, next := range g.edges[e.to] {
						if next.to <= end && next.code != nil {
							score = 0.01 / float64(e.to-from)
							break
						}
					}
				}
			}
			if score > bestScore || score == bestScore && e.to > best.to {
				second, secondScore = best, bestScore
				best, bestScore = e, score
			} else if score > secondScore {
				second, secondScore = e, score
			}
		}
		if rng != nil && second.to > from && rng.IntN(4) == 0 {
			best = second
		}
		steps = append(steps, best)
		from = best.to
	}
	return steps
}

type beamLink struct {
	previous *beamLink
	edge     edge
	cost     int
}

// Keep the best width prefixes at each frontier. Additive instruction costs
// mean even width one is exact on this graph for unwrapped program size.
func (g graph) beam(ctx context.Context, deadline time.Time, width int) (path, uint64) {
	layers := make([][]*beamLink, len(g.edges))
	layers[0] = []*beamLink{{}}
	var visits uint64
	for i, options := range g.edges[:g.end()] {
		if i%8 == 0 && searchStopped(ctx, deadline) {
			return path{}, visits
		}
		for _, p := range layers[i] {
			for _, e := range options {
				visits++
				frontier := layers[e.to]
				cost := p.cost + e.cost
				if len(frontier) == width && cost >= frontier[len(frontier)-1].cost {
					continue
				}
				node := &beamLink{p, e, cost}
				index, _ := slices.BinarySearchFunc(frontier, cost, func(l *beamLink, c int) int { return l.cost - c })
				frontier = slices.Insert(frontier, index, node)
				layers[e.to] = frontier[:min(width, len(frontier))]
			}
		}
	}
	var steps []edge
	for node := layers[g.end()][0]; node.previous != nil; node = node.previous {
		steps = append(steps, node.edge)
	}
	slices.Reverse(steps)
	return newPath(steps), visits
}

func (g graph) mutate(p path, rng *rand.Rand) path {
	start := rng.IntN(len(p.steps))
	stop := start + 1 + rng.IntN(min(5, len(p.steps)-start))
	from := 0
	if start != 0 {
		from = p.steps[start-1].to
	}
	to := p.steps[stop-1].to
	cut := from + rng.IntN(to-from)
	steps := make([]edge, 0, len(p.steps)+2)
	steps = append(steps, p.steps[:start]...)
	if cut != from {
		steps = append(steps, g.literal(from, cut))
	}
	if rng.IntN(4) == 0 {
		steps = append(steps, g.literal(cut, to))
	} else {
		steps = append(steps, g.greedyRange(cut, to, rng)...)
	}
	return newPath(append(steps, p.steps[stop:]...))
}

func (g graph) crossover(a, b path, rng *rand.Rand) path {
	pivot := rng.IntN(len(a.steps))
	cut := a.steps[pivot].to
	for i, e := range b.steps {
		if e.to < cut {
			continue
		}
		steps := make([]edge, 0, pivot+1+len(b.steps)-i)
		steps = append(steps, a.steps[:pivot+1]...)
		if e.to > cut {
			// A literal bridges different boundaries without changing COPY sources.
			steps = append(steps, g.literal(cut, e.to))
		}
		return newPath(append(steps, b.steps[i+1:]...))
	}
	return a
}

func frameCost(size, payload int) int {
	return intSize(size) + 1 + intSize(payload) + 4 + payload
}

type searchStats struct{ iterations, diversity, generations uint64 }

func (g graph) evolve(ctx context.Context, c Config, deadline time.Time, seed uint64, greedy path) (path, searchStats) {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	pop := []path{greedy, newPath([]edge{g.literal(0, g.end())})}
	best := greedy
	stats := searchStats{}
	compare := func(a, b path) int {
		return frameCost(len(g.data), a.cost) - frameCost(len(g.data), b.cost)
	}
	for len(pop) < c.Population && !searchStopped(ctx, deadline) {
		pop = append(pop, g.mutate(greedy, rng))
		stats.iterations++
	}
	pick := func() path {
		p := pop[rng.IntN(len(pop))]
		for i := 0; i < 2; i++ {
			q := pop[rng.IntN(len(pop))]
			if compare(q, p) < 0 {
				p = q
			}
		}
		return p
	}
	stale := 0
	for generation := 0; generation < c.Generations && !searchStopped(ctx, deadline); generation++ {
		slices.SortStableFunc(pop, compare)
		if compare(pop[0], best) < 0 {
			best = pop[0]
			stale = 0
		} else {
			stale++
		}
		seen := make(map[uint64]struct{}, len(pop))
		for _, p := range pop {
			seen[p.hash] = struct{}{}
		}
		stats.diversity = max(stats.diversity, uint64(len(seen)))
		if stale >= max(3, c.Generations/3) || best.cost <= 4 {
			break
		}
		rate := min(1, c.MutationRate*(1.5-float64(len(seen))/float64(len(pop)))+float64(stale)*.025)
		next := make([]path, 0, c.Population)
		next = append(next, pop[0])
		clear(seen)
		seen[pop[0].hash] = struct{}{}
		for attempt := 0; len(next) < c.Population && attempt < c.Population*3; attempt++ {
			if attempt%8 == 0 && searchStopped(ctx, deadline) {
				break
			}
			p := g.crossover(pick(), pick(), rng)
			if rng.Float64() < rate {
				p = g.mutate(p, rng)
			}
			stats.iterations++
			if _, ok := seen[p.hash]; ok && attempt < c.Population*2 {
				continue
			}
			seen[p.hash] = struct{}{}
			if compare(p, best) < 0 {
				best = p
			}
			next = append(next, p)
		}
		pop = next
		stats.generations++
	}
	return best, stats
}

type compressedBlock struct {
	kind, codec byte
	data        []byte
	logical     int
	stats       searchStats
}

func selectBlock(ctx context.Context, c Config, data []byte, index uint64) (compressedBlock, error) {
	var deadline time.Time
	if c.SearchTime != 0 {
		deadline = time.Now().Add(c.SearchTime)
	}
	best := compressedBlock{data: data, logical: len(data)}
	if c.Strategy == Raw {
		return best, nil
	}
	score := func(b compressedBlock) int {
		extra := 0
		if b.codec != plain {
			extra = intSize(b.logical)
		}
		return frameCost(len(data), len(b.data)+extra)
	}
	choose := func(b compressedBlock) {
		if score(b) < score(best) {
			best = b
		}
	}
	wrap := func(kind byte, data []byte) {
		choose(compressedBlock{kind: kind, data: data, logical: len(data)})
		if len(data) < 16 || c.Entropy == EntropyNone || ctx.Err() != nil {
			return
		}
		put := func(codec byte, payload []byte) {
			choose(compressedBlock{kind: kind, codec: codec, data: payload, logical: len(data)})
		}
		switch c.Entropy {
		case EntropyAuto:
			if entropyBits(histogram(data), len(data)) < 7.95 {
				put(huffman, encodeHuffman(data))
			}
		case EntropyHuffman:
			put(huffman, encodeHuffman(data))
		case EntropyANS:
			m := makeModel(data)
			put(ans, encodeANS(data, &m))
		case EntropyArithmetic:
			m := makeModel(data)
			put(arithmetic, encodeArithmetic(data, &m))
		}
	}
	var stats searchStats
	if c.Strategy != EntropyOnly {
		add := func(program []byte) error {
			if program == nil {
				return nil
			}
			out, err := execute(ctx, program, len(data), nil)
			if err != nil {
				return fmt.Errorf("validate encoder program: %w", err)
			}
			if !bytes.Equal(out, data) {
				return fmt.Errorf("validate encoder program: %w", ErrIntegrity)
			}
			wrap(1, program)
			return nil
		}
		if code := detect(data, true); code != nil {
			if err := add(append([]byte{0}, code...)); err != nil {
				return best, err
			}
		}
		// A tiny whole-block program leaves negligible room for graph search.
		if c.Strategy != Pattern && len(best.data) > 12 && !searchStopped(ctx, deadline) {
			counts := histogram(data)
			// Uniform byte distributions can still contain structure. Screen using
			// adjacent differences and a sample of duplicate four-byte windows.
			if entropyBits(counts, len(data)) < 7.97 || sampledStructure(data) {
				if g, ok := buildGraph(ctx, deadline, data); ok {
					p := newPath(g.greedyRange(0, g.end(), nil))
					if c.Strategy == Beam {
						if b, visits := g.beam(ctx, deadline, 1); len(b.steps) != 0 {
							p = b
							stats.iterations = visits
						}
					}
					if c.Strategy == Evolution {
						p, stats = g.evolve(ctx, c, deadline, c.Seed+index*0x9e3779b97f4a7c15, p)
					}
					if p.cost < len(data) || c.Entropy != EntropyNone {
						if err := add(g.marshal(p)); err != nil {
							return best, err
						}
					}
					if score(best) > len(data)/4 && !searchStopped(ctx, deadline) {
						if err := add(dictionaryProgram(data)); err != nil {
							return best, err
						}
					}
				}
			}
		}
		if c.Entropy != EntropyNone && len(best.data) > 32 && len(data) > 128 && !searchStopped(ctx, deadline) {
			p := deltaProgram(data)
			if entropyBits(histogram(p), len(p))+.15 < entropyBits(histogram(data), len(data)) {
				if err := add(p); err != nil {
					return best, err
				}
			}
		}
	}
	if len(best.data) > 12 {
		wrap(0, data)
	}
	best.stats = stats
	return best, ctx.Err()
}

func sampledStructure(data []byte) bool {
	if len(data) < 128 {
		return true
	}
	var seen [1024]uint16
	var hits int
	for i := 0; i+4 <= min(len(data), 8192); i += 13 {
		key := matchKey(data[i:])
		slot := key % 1024
		if seen[slot] == key+1 {
			hits++
		}
		seen[slot] = key + 1
	}
	return hits >= 12
}
