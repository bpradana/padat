package padat

import (
	"context"
	"encoding/binary"
	"math"
)

const clusteredLiterals byte = 8
const literalSampleLimit = 4096

var sampleMass = func() (table [literalSampleLimit + 1]float64) {
	for i := 1; i < len(table); i++ {
		table[i] = float64(i) * math.Log2(float64(i))
	}
	return table
}()

type literalSample struct {
	count [256]int
	size  int
	cost  float64
}

func (s *literalSample) modelCost() float64 {
	var mass float64
	symbols := 0
	for _, n := range s.count {
		mass += sampleMass[n]
		if n != 0 {
			symbols++
		}
	}
	s.cost = sampleMass[s.size] - mass
	return float64(min(symbols, 32) + symbols + 16)
}

type literalClusterEncoder struct {
	groups       [4][]byte
	wire, bundle []byte
}

func literalContext(data []byte, at, prefix int) byte {
	if at == prefix {
		return 0
	}
	return data[at-1] >> 4
}

func trainLiteralClusters(data []byte, prefix, count int, matches []lzMatch) (mapping [16]byte, clusters int) {
	var samples [16]literalSample
	step := (count + literalSampleLimit - 1) / literalSampleLimit
	at, next := prefix, prefix
	var whole literalSample
	for m := range len(matches) + 1 {
		stop := len(data)
		if m < len(matches) {
			stop = matches[m].at
		}
		for ; next < stop; next += step {
			ctx, b := literalContext(data, next, prefix), data[next]
			samples[ctx].count[b]++
			samples[ctx].size++
			whole.count[b]++
			whole.size++
		}
		if m < len(matches) {
			at = stop + matches[m].length
			next = at + next - stop
		}
	}
	scale := float64(count) / float64(whole.size)
	original := whole.modelCost() + whole.cost*scale/8
	active := 0
	var costs [16]float64
	var total float64
	for i := range samples {
		if s := &samples[i]; s.size > 0 {
			active++
			costs[i] = s.modelCost() + s.cost*scale/8
			total += costs[i]
		}
		mapping[i] = byte(i)
	}
	if active < 2 || original-total < 32 {
		return mapping, 0
	}

	var pairs [16][16]float64
	update := func(i, j int) {
		a, b := &samples[i], &samples[j]
		merged := literalSample{size: a.size + b.size}
		for s := range merged.count {
			merged.count[s] = a.count[s] + b.count[s]
		}
		pairs[i][j] = merged.modelCost() + merged.cost*scale/8 - costs[i] - costs[j]
	}
	for i := range samples {
		if samples[i].size != 0 {
			for j := i + 1; j < len(samples); j++ {
				if samples[j].size != 0 {
					update(i, j)
				}
			}
		}
	}
	for active > 2 {
		best, a, b := math.Inf(1), -1, -1
		for i := range samples {
			if samples[i].size == 0 {
				continue
			}
			for j := i + 1; j < len(samples); j++ {
				if samples[j].size != 0 && pairs[i][j] < best {
					best, a, b = pairs[i][j], i, j
				}
			}
		}
		if active <= 4 && best >= 0 {
			break
		}
		for i := range samples[a].count {
			samples[a].count[i] += samples[b].count[i]
		}
		samples[a].size += samples[b].size
		samples[b].size = 0
		costs[a] = samples[a].modelCost() + samples[a].cost*scale/8
		for i := range mapping {
			if mapping[i] == byte(b) {
				mapping[i] = byte(a)
			}
			if i != a && samples[i].size > 0 {
				update(min(a, i), max(a, i))
			}
		}
		active--
		total += best
	}
	if original-total < 32 {
		return mapping, 0
	}
	var labels [16]byte
	for i := range samples {
		if samples[i].size != 0 {
			labels[i] = byte(clusters)
			clusters++
		}
	}
	for i := range mapping {
		mapping[i] = labels[mapping[i]]
	}
	return mapping, clusters
}

func (w *literalClusterEncoder) encode(data []byte, prefix, count int, matches []lzMatch, c Config, scratch *[]byte) []byte {
	mapping, clusters := trainLiteralClusters(data, prefix, count, matches)
	if clusters == 0 {
		return nil
	}
	for i, lane := range w.groups {
		w.groups[i] = lane[:0]
	}
	at := prefix
	for m := range len(matches) + 1 {
		stop := len(data)
		if m < len(matches) {
			stop = matches[m].at
		}
		for ; at < stop; at++ {
			k := mapping[literalContext(data, at, prefix)]
			w.groups[k] = append(w.groups[k], data[at])
		}
		if m < len(matches) {
			at = stop + matches[m].length
		}
	}
	var packed uint32
	for i, k := range mapping {
		packed |= uint32(k) << (i * 2)
	}
	wire := binary.LittleEndian.AppendUint32(append(w.wire[:0], byte(clusters)), packed)
	for _, lane := range w.groups[:clusters] {
		wire = packSectionChoice(wire, lane, c.Entropy, false, c.InterleavedEntropy, c.WordEntropy, scratch)
	}
	w.wire = wire
	if len(wire) >= count {
		return nil
	}
	w.bundle = appendInt(appendInt(append(w.bundle[:0], clusteredLiterals), len(wire)), count)
	w.bundle = append(w.bundle, wire...)
	return w.bundle
}

type literalClusterDecoder struct {
	mapping [16]byte
	queues  [4][]byte
}

func (w *decodeWorkspace) readLiteralClusters(ctx context.Context, src *cursor, n int, stats *Stats) (literalClusterDecoder, error) {
	var result literalClusterDecoder
	start := src.pos
	src.byte()
	length := src.u(n)
	remaining := src.u(n)
	overhead := src.pos - start
	frame := cursor{data: src.take(length)}
	count := int(frame.byte())
	mapping := frame.take(4)
	if src.bad || frame.bad || count < 2 || count > 4 || length >= remaining {
		return result, ErrFormat
	}
	bits := binary.LittleEndian.Uint32(mapping)
	for i := range result.mapping {
		k := byte(bits & 3)
		if int(k) >= count {
			return result, ErrFormat
		}
		result.mapping[i] = k
		bits >>= 2
	}
	for i := range count {
		data, _, err := sectionInto(ctx, &frame, remaining, true, w.interleaved, w.wordEntropy, stats, &w.literalLanes[i])
		if err != nil {
			return result, err
		}
		remaining -= len(data)
		result.queues[i] = data
	}
	if remaining != 0 || !frame.done() {
		return result, ErrFormat
	}
	stats.MetadataBytes += uint64(overhead + 5)
	if stats.Codecs != nil {
		stats.Codecs["clustered-literals"]++
	}
	return result, nil
}

func (c *literalClusterDecoder) copy(out []byte, at, length int) bool {
	previous := byte(0)
	if at > 0 {
		previous = out[at-1]
	}
	for i := at; i < at+length; i++ {
		k := c.mapping[previous>>4]
		lane := c.queues[k]
		if len(lane) == 0 {
			return false
		}
		previous = lane[0]
		c.queues[k] = lane[1:]
		out[i] = previous
	}
	return true
}

func (c *literalClusterDecoder) done() bool {
	for _, lane := range c.queues {
		if len(lane) != 0 {
			return false
		}
	}
	return true
}
