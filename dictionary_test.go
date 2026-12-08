package padat

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

func TestLegacyEVCFixture(t *testing.T) {
	frame, err := os.ReadFile("testdata/legacy-sequence.evc")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Decompress(t.Context(), &out, bytes.NewReader(frame), DecodeOptions{}); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 393216 {
		t.Fatal(out.Len())
	}
	for i, b := range out.Bytes() {
		if b != byte(i*13+917) {
			t.Fatalf("wrong legacy byte at %d", i)
		}
	}
	stats, err := Inspect(t.Context(), bytes.NewReader(frame), DecodeOptions{})
	if err != nil || stats.Format != "EVC" || stats.Version != 1 || stats.StoredBytes != uint64(len(frame)) {
		t.Fatalf("%+v %v", stats, err)
	}
}

func TestDictionaryHistoryAndModes(t *testing.T) {
	rng := rand.New(rand.NewPCG(65, 7))
	b := make([]byte, 4096)
	for i := range b {
		b[i] = byte(rng.Uint64())
	}
	in := bytes.Repeat(b, 11)
	for _, mode := range []string{"fast", "balanced", "high", "extreme"} {
		t.Run(mode, func(t *testing.T) {
			cfg := Config{Mode: mode, Strategy: Dictionary, Workers: 1, BlockSize: 4096, FixedBlocks: true}
			archive, _ := roundTrip(t, in, cfg)
			s, err := Inspect(t.Context(), bytes.NewReader(archive), DecodeOptions{})
			if err != nil || s.Format != "PADT" || s.StoredBytes != uint64(len(archive)) || s.HistoryMatches == 0 || s.DictionaryBlocks == 0 {
				t.Fatalf("dictionary stats %+v %v", s, err)
			}
			cfg.Workers = 4
			repeat, _ := roundTrip(t, in, cfg)
			if !bytes.Equal(archive, repeat) {
				t.Fatal("parallel encoding changed output")
			}
			cfg.NoHistory = true
			frame, _ := roundTrip(t, in, cfg)
			if len(frame) < len(archive)*3 {
				t.Fatal("cross-frame dictionary made no meaningful difference")
			}
		})
	}
}

func TestMatchLanes(t *testing.T) {
	history := []byte("abcdef")
	in := []byte("abcdefXYZabcdef")
	data := append(bytes.Clone(history), in...)
	seq := []lzMatch{{6, 6, 6}, {15, 6, 9}}
	frame := (&lzBuffers{}).encode(nil, data, len(history), seq, Config{Entropy: EntropyNone})
	out, err := decodeLZ(t.Context(), frame, history, len(in), &Stats{})
	if err != nil || !bytes.Equal(out, []byte("abcdefXYZabcdef")) {
		t.Fatalf("%q %v", out, err)
	}
	for i := range frame {
		if _, err := decodeLZ(t.Context(), frame[:i], history, len(in), &Stats{}); !errors.Is(err, ErrFormat) {
			t.Fatalf("accepted truncation %d: %v", i, err)
		}
	}
	if _, err := decodeLZ(t.Context(), frame, nil, len(in), &Stats{}); !errors.Is(err, ErrFormat) {
		t.Fatal("missing history accepted")
	}
}

func TestRecentDistanceLane(t *testing.T) {
	data := []byte("abcdabcd!abcd!abcd")
	seq := []lzMatch{{4, 4, 4}, {9, 4, 5}, {14, 4, 5}}
	frame := (&lzBuffers{}).encode(nil, data, 0, seq, Config{Entropy: EntropyNone})
	var stats Stats
	out, err := decodeLZ(t.Context(), frame, nil, len(data), &stats)
	if err != nil || !bytes.Equal(out, data) || stats.RepeatDistances != 1 {
		t.Fatalf("repeat distance stats %+v %v", stats, err)
	}
}

func FuzzDictionaryBlock(f *testing.F) {
	data := bytes.Repeat([]byte("test-sequence"), 10)
	w := matchWorkspace{}
	matches, _ := w.parse(context.Background(), data, 0, parseOptions{parser: GreedyParser, window: 4096, depth: 1, hashBits: 10, maxLength: 4096})
	f.Add((&lzBuffers{}).encode(nil, data, 0, matches, Config{Entropy: EntropyNone}), uint16(len(data)))
	f.Fuzz(func(t *testing.T, p []byte, n uint16) {
		n = n % 8192
		b, err := decodeLZ(t.Context(), p, nil, int(n), &Stats{})
		if err == nil && len(b) != int(n) {
			t.Fatalf("decoded length %d", len(b))
		}
	})
}

func BenchmarkEncodeCorpus(b *testing.B) {
	path := os.Getenv("PADAT_PROFILE_INPUT")
	if path == "" {
		b.Skip("set PADAT_PROFILE_INPUT to a representative input file")
	}
	source, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	mode := os.Getenv("PADAT_PROFILE_MODE")
	for b.Loop() {
		if err := Compress(b.Context(), io.Discard, bytes.NewReader(source), Config{Mode: mode, Workers: 1}); err != nil {
			b.Fatal(err)
		}
	}
}

func TestBWTAndPredictivePlanes(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 7))
	for _, n := range []int{1, 2, 7, 19, 128, 991, 4096, 8345} {
		random := make([]byte, n)
		for i := range random {
			random[i] = byte(rng.Uint64())
		}
		for _, data := range [][]byte{random, bytes.Repeat([]byte{7}, n), bytes.Repeat([]byte("orange "), n/7+1)[:n]} {
			var work transformWorkspace
			code := work.encode(t.Context(), data, Config{Entropy: EntropyANS}, time.Time{})
			result, err := decodeTransform(t.Context(), code, n, &Stats{})
			if err != nil || !bytes.Equal(data, result) {
				t.Fatalf("BWT mismatch at %d: %v", n, err)
			}
			for _, width := range []int{2, 4, 8} {
				planes, _ := encodePlanes(data, planeChoice{width: width, deltas: byte((1 << width) - 1)}, Config{Entropy: EntropyANS}, nil)
				result, err := decodePlanes(t.Context(), planes, n, &Stats{})
				if err != nil || !bytes.Equal(data, result) {
					t.Fatalf("planes mismatch at %d: %v", n, err)
				}
			}
		}
	}
	for _, s := range []Strategy{BlockSort, Prediction} {
		data := mixedInput(90023)
		if s == Prediction {
			for i := range data {
				if i%2 == 0 {
					data[i] = 0
				}
			}
		}
		f, _ := roundTrip(t, data, Config{Strategy: s, BlockSize: 32768, Workers: 2})
		stats, err := Inspect(t.Context(), bytes.NewReader(f), DecodeOptions{})
		if err != nil || stats.StoredBytes != uint64(len(f)) || stats.TransformBlocks+stats.PredictiveBlocks == 0 {
			t.Fatalf("missing transform stats for %s: %+v %v", s, stats, err)
		}
	}
}

func TestContextualANS(t *testing.T) {
	rng := rand.New(rand.NewPCG(10, 7))
	data := make([]byte, 30000)
	var prior byte
	for i := range data {
		prior = (prior & 0xf0) | byte(rng.IntN(6))
		if i%80 == 0 {
			prior += 0x10
		}
		data[i] = prior
	}
	packed := encodeContextANS(data)
	if len(packed) == 0 {
		t.Fatal("expected a beneficial model")
	}
	out, header, err := decodeContextANS(packed, len(data))
	if err != nil || !bytes.Equal(data, out) || header < 6 {
		t.Fatalf("contextual ANS: %v", err)
	}
	for _, n := range []int{0, 1, 2, header - 1, len(packed) - 1} {
		if _, _, err := decodeContextANS(packed[:n], len(data)); !errors.Is(err, ErrFormat) {
			t.Fatalf("accepted truncation %d: %v", n, err)
		}
	}
}

func FuzzTransforms(f *testing.F) {
	src := bytes.Repeat([]byte{10, 0, 9, 0, 8, 0}, 20)
	w := transformWorkspace{}
	f.Add(w.encode(context.Background(), src, Config{Entropy: EntropyANS}, time.Time{}), uint16(len(src)-1), false)
	p, _ := encodePlanes(src, planeChoice{width: 2, deltas: 1}, Config{Entropy: EntropyANS}, nil)
	f.Add(p, uint16(len(src)-1), true)
	f.Fuzz(func(t *testing.T, p []byte, n uint16, predictive bool) {
		size := 1 + int(n)%8192
		decode := decodeTransform
		if predictive {
			decode = decodePlanes
		}
		if out, err := decode(t.Context(), p, size, &Stats{}); err == nil && len(out) != size {
			t.Fatal(len(out))
		}
	})
}

func BenchmarkDecodeCorpus(b *testing.B) {
	path := os.Getenv("PADAT_PROFILE_INPUT")
	if path == "" {
		b.Skip("set PADAT_PROFILE_INPUT to a representative input file")
	}
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	var archive bytes.Buffer
	if err := Compress(b.Context(), &archive, bytes.NewReader(src), Config{Mode: os.Getenv("PADAT_PROFILE_MODE"), Workers: 1}); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		if err := Decompress(b.Context(), io.Discard, bytes.NewReader(archive.Bytes()), DecodeOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func TestLegacyEntropyFixture(t *testing.T) {
	frame, err := os.ReadFile("testdata/legacy-mixed.evc")
	if err != nil {
		t.Fatal(err)
	}
	stats, err := Inspect(t.Context(), bytes.NewReader(frame), DecodeOptions{})
	if err != nil || stats.Format != "EVC" || stats.ProgramBlocks == 0 || stats.EntropyBlocks == 0 ||
		stats.SHA256 != "9acbbf1059fc5ca50daf20e8484aaac8b2f4b29fada1d01e0820f8adcac5f2d6" {
		t.Fatalf("legacy mixed verification: %+v %v", stats, err)
	}
}

func TestStructuredResourceValidation(t *testing.T) {
	type decode func(context.Context, []byte, int, *Stats) ([]byte, error)
	for _, check := range []struct {
		fn   decode
		data []byte
	}{
		{decodeTransform, []byte{10}},                   // primary row at size 8
		{decodePlanes, []byte{3, 0}},                    // unsupported width
		{decodePlanes, []byte{2, 4}},                    // unused flag bit
		{decodePlanes, []byte{2, 0, huffman, 1, 99, 0}}, // oversize expanded lane
		{func(ctx context.Context, p []byte, n int, s *Stats) ([]byte, error) {
			return decodeLZ(ctx, p, nil, n, s)
		},
			[]byte{0, 4, 0, 1, 4, 0, 0, 4, 1, 2, 3, 4, 0, 1, 0, 0, 0}}, // uninitialized recent distance
	} {
		if _, err := check.fn(t.Context(), check.data, 8, &Stats{}); !errors.Is(err, ErrFormat) {
			t.Fatalf("malformed payload %x: %v", check.data, err)
		}
	}
}
