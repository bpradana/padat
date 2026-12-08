package padat

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"testing"
	"time"
)

func TestGenomeSemanticsAndFitness(t *testing.T) {
	data := mixedInput(12827)
	g, ok := buildGraph(t.Context(), time.Time{}, data)
	if !ok {
		t.Fatal("graph construction stopped")
	}
	rng := rand.New(rand.NewPCG(191, 9))
	a := newPath(g.greedyRange(0, g.end(), nil))
	b, _ := g.beam(t.Context(), time.Time{}, 1)
	for range 120 {
		a = g.mutate(a, rng)
		b = g.crossover(a, b, rng)
		for _, p := range []path{a, b} {
			code := g.marshal(p)
			out, err := execute(t.Context(), code, len(data), nil)
			if err != nil || !bytes.Equal(out, data) {
				t.Fatalf("invalid genome: %v", err)
			}
			var frame bytes.Buffer
			if err := writeBlock(t.Context(), &frame, data, compressedBlock{kind: 1, data: code, logical: len(code)}); err != nil {
				t.Fatal(err)
			}
			if p.cost != len(code) || frameCost(len(data), p.cost) != frame.Len() {
				t.Fatal("fitness differs from actual serialized bytes")
			}
		}
	}
}

func TestDictionaryCandidate(t *testing.T) {
	rng := rand.New(rand.NewPCG(193, 96))
	var parents [9][32]byte
	for i := range parents {
		for j := range parents[i] {
			parents[i][j] = byte(rng.Uint64())
		}
	}
	var data []byte
	for range 140 {
		p := parents[rng.IntN(len(parents))]
		data = append(data, p[:]...)
	}
	code := dictionaryProgram(data)
	var stats programStats
	out, err := execute(t.Context(), code, len(data), &stats)
	if err != nil || !bytes.Equal(out, data) || len(code) >= len(data)/2 || stats.counts[dictionary] == 0 {
		t.Fatalf("dictionary candidate failed: %+v %v", stats, err)
	}
}

type gatedReader struct {
	first *bytes.Reader
	ready <-chan struct{}
	ctx   context.Context
}

func (r gatedReader) Read(p []byte) (int, error) {
	if r.first.Len() > 0 {
		return r.first.Read(p)
	}
	select {
	case <-r.ready:
		return 0, io.EOF
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	}
}

type notifyingWriter struct {
	io.Writer
	ready  chan struct{}
	writes int
}

func (w *notifyingWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == 2 {
		close(w.ready)
	}
	return w.Writer.Write(p)
}

func TestBoundedStreamingBeforeEOF(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ready := make(chan struct{})
	data := mixedInput(4096)
	var frame bytes.Buffer
	reader := gatedReader{bytes.NewReader(data), ready, ctx}
	writer := &notifyingWriter{Writer: &frame, ready: ready}
	if err := Compress(ctx, writer, reader, Config{BlockSize: 4096, Workers: 1, FixedBlocks: true}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Decompress(ctx, &out, &frame, DecodeOptions{}); err != nil || !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("decode: %v", err)
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestReaderErrorPropagation(t *testing.T) {
	failure := fmt.Errorf("reader fault")
	r := io.MultiReader(bytes.NewReader(header[:]), failingReader{failure})
	if err := Decompress(t.Context(), io.Discard, r, DecodeOptions{}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
