package padat

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"math/rand/v2"
	"sync"
	"testing"
	"testing/quick"
	"time"
)

func TestInstructions(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []byte
		want []byte
		op   opcode
	}{
		{"literal", []byte{0, 0, 3, 'a', 'b', 'c'}, []byte("abc"), literal},
		{"repeat", []byte{0, 1, 5, 'z'}, []byte("zzzzz"), repeat},
		{"copy-overlap", []byte{0, 0, 2, 'a', 'b', 2, 5, 2}, []byte("abababa"), copyBack},
		{"concat", []byte{2, 2, 'a', 'b', 1, 'X', 3, 3, 0, 1, 0}, []byte("abXab"), concat},
		{"slice", []byte{1, 4, 'a', 'b', 'c', 'd', 4, 0, 1, 2}, []byte("bc"), slice},
		{"delta-overflow", []byte{0, 5, 4, 254, 2, 3, 255}, []byte{254, 0, 3, 2}, delta},
		{"xor", []byte{1, 3, 8, 9, 10, 6, 0, 3, 8}, []byte{0, 1, 2}, xor},
		{"stride-tail", []byte{0, 7, 7, 2, 1, 13, 2, 3}, []byte{1, 13, 3, 16, 5, 19, 7}, stride},
		{"sequence-wrap", []byte{0, 8, 4, 250, 3}, []byte{250, 253, 0, 3}, sequence},
		{"tile-tail", []byte{0, 9, 8, 3, 'a', 'b', 'c'}, []byte("abcabcab"), tile},
		{"patch", []byte{0, 10, 9, 2, 'a', 'b', 2, 0, 'X', 3, 'Y'}, []byte("XbabYbaba"), patch},
		{"dictionary", []byte{1, 2, 'a', 'b', 11, 0, 3}, []byte("ababab"), dictionary},
		{"bitpack", append([]byte{0}, packed([]byte{4, 5, 7, 6, 4, 6, 7, 4, 5}, 4, 2)...), []byte{4, 5, 7, 6, 4, 6, 7, 4, 5}, bitpack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stats programStats
			got, err := execute(t.Context(), tc.body, len(tc.want), &stats)
			if err != nil || !bytes.Equal(got, tc.want) || stats.counts[tc.op] != 1 ||
				stats.parent+stats.residual+stats.instructions != len(tc.body) {
				t.Fatalf("decoded %x with %+v, error %v, want %x", got, stats, err, tc.want)
			}
		})
	}
}

func TestInvalidPrograms(t *testing.T) {
	for _, data := range [][]byte{
		{0, 255}, {0, 2, 1, 1}, {0, 4, 1, 1, 1}, {1, 1, 'a', 4, 0, 2, 1}, {0, 2, 1, 0},
		{0, 1, 0, 4}, {0, 1, 5, 4}, {0, 7, 4, 17}, {0, 7, 4, 2, 1}, {0, 9, 4, 5},
		{0, 10, 4, 1, 'a', 2, 3, 'b', 0, 'c'}, {1, 2, 'a', 'b', 11, 0, 3},
		{0, 12, 4, 255, 1, 1}, {0, 12, 4, 0, 0}, {0, 12, 4, 0, 3, 0, 0xff},
		{0, 0, 0x84, 0, 'a', 'b', 'c', 'd'}, {0, 1, 4, 5, 6}, {5}, {0, 3, 2, 0, 0},
		{0x80, 0}, {0, 6, 0, 1, 2}, {0, 5, 4, 1, 2, 3},
	} {
		if _, err := execute(t.Context(), data, 4, nil); !errors.Is(err, ErrFormat) {
			t.Errorf("%x: %v", data, err)
		}
	}
}

func TestEntropyCoders(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 3))
	for _, n := range []int{1, 2, 64, 4096, 17003} {
		for _, alphabet := range []int{1, 3, 256} {
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(rng.IntN(alphabet))
			}
			m := makeModel(data)
			for _, c := range []struct {
				code   byte
				packed []byte
			}{
				{huffman, encodeHuffman(data)}, {ans, encodeANS(data, &m)}, {arithmetic, encodeArithmetic(data, &m)},
			} {
				out, err := decodeEntropy(c.code, c.packed, n)
				if err != nil || !bytes.Equal(out, data) {
					t.Fatalf("coder %d for %d/%d: %v", c.code, n, alphabet, err)
				}
				if _, err := decodeEntropy(c.code, c.packed[:len(c.packed)-1], n); err == nil {
					t.Errorf("coder %d accepted truncation", c.code)
				}
				if _, err := decodeEntropy(c.code, append(bytes.Clone(c.packed), 0), n); err == nil {
					t.Errorf("coder %d accepted suffix", c.code)
				}
			}
		}
	}
}

func TestLargeFrequencyModel(t *testing.T) {
	data := bytes.Repeat([]byte{0, 0, 0, 1}, 1<<18)
	m := makeModel(data)
	if m.freq[0] != 3072 || m.freq[1] != 1024 || m.start[1] != 3072 {
		t.Fatalf("incorrect frequency normalization: %v %v %v", m.freq[0], m.freq[1], m.start[1])
	}
	out, err := decodeANS(encodeANS(data, &m), len(data))
	if err != nil || !bytes.Equal(data, out) {
		t.Fatalf("large model round trip: %v", err)
	}
}

func mixedInput(n int) []byte {
	b := make([]byte, n)
	rng := rand.New(rand.NewPCG(25, 60))
	for i := range b {
		switch (i / 384) % 5 {
		case 0:
			b[i] = 235
		case 1:
			b[i] = byte(rng.IntN(5) + 103)
		case 2:
			b[i] = byte(i/4*(1+i%4) + i%4*13)
		case 3:
			b[i] = byte(i * 13)
		case 4:
			b[i] = byte(i % 11)
		}
	}
	return b
}

func roundTrip(t *testing.T, in []byte, c Config) (archive []byte, stats EncodeStats) {
	t.Helper()
	var packed, out bytes.Buffer
	stats, err := CompressWithStats(t.Context(), &packed, bytes.NewReader(in), c)
	if err != nil {
		t.Fatal(err)
	}
	if err := Decompress(t.Context(), &out, bytes.NewReader(packed.Bytes()), DecodeOptions{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), in) || sha256.Sum256(out.Bytes()) != sha256.Sum256(in) {
		t.Fatal("round trip mismatch")
	}
	return packed.Bytes(), stats
}

func TestRoundTripMatrix(t *testing.T) {
	data := mixedInput(40000)
	for _, s := range []Strategy{Raw, EntropyOnly, Pattern, Greedy, Beam, Evolution} {
		t.Run(string(s), func(t *testing.T) {
			for _, e := range []Entropy{EntropyNone, EntropyHuffman, EntropyANS, EntropyArithmetic} {
				frame, _ := roundTrip(t, data, Config{Strategy: s, Entropy: e, BlockSize: 8192, Workers: 1})
				stats, err := Inspect(t.Context(), bytes.NewReader(frame), DecodeOptions{})
				if err != nil || stats.StoredBytes != uint64(len(frame)) || stats.OriginalBytes != uint64(len(data)) ||
					stats.StoredBytes != stats.MetadataBytes+stats.RawPayloadBytes+stats.ProgramPayloadBytes+stats.EntropyPayloadBytes+stats.EntropyOverheadBytes {
					t.Fatalf("%s: inspect %+v: %v", e, stats, err)
				}
			}
		})
	}
}

func TestEmptyAndRandom(t *testing.T) {
	packed, _ := roundTrip(t, nil, Config{})
	if len(packed) != 40 {
		t.Fatalf("empty size %d", len(packed))
	}
	rng := rand.New(rand.NewPCG(22, 9))
	for _, n := range []int{1, 17, 127, 4096, 65536, 133799} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint64())
		}
		packed, _ := roundTrip(t, b, Config{})
		s, err := Inspect(t.Context(), bytes.NewReader(packed), DecodeOptions{})
		if err != nil || s.ProgramBlocks != 0 || s.EntropyBlocks != 0 {
			t.Fatalf("random fallback size %d: %+v %v", n, s, err)
		}
	}
}

func TestProperty(t *testing.T) {
	rng := rand.New(rand.NewPCG(15, 125))
	err := quick.Check(func(n uint16, alphabet uint8, seed uint64) bool {
		data := make([]byte, int(n)%12000)
		g := rand.New(rand.NewPCG(seed, seed+1))
		for i := range data {
			data[i] = byte(g.IntN(int(alphabet) + 1))
		}
		frame, _ := roundTrip(t, data, Config{Seed: rng.Uint64(), BlockSize: 4096, Workers: 1})
		return len(frame) <= len(data)+128
	}, &quick.Config{MaxCount: 90})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeterminismAndConcurrency(t *testing.T) {
	input := mixedInput(260000)
	c := Config{Mode: "high", Strategy: Evolution, Seed: 42, BlockSize: 8192, FixedBlocks: true, Workers: 1}
	want, stats := roundTrip(t, input, c)
	if stats.SearchIterations == 0 || stats.Generations == 0 || stats.PeakDiversity < 2 {
		t.Fatalf("no evolutionary telemetry: %+v", stats)
	}
	var wg sync.WaitGroup
	for _, workers := range []int{1, 2, 3, 8} {
		wg.Go(func() {
			local := c
			local.Workers = workers
			var actual bytes.Buffer
			if err := Compress(t.Context(), &actual, bytes.NewReader(input), local); err != nil || !bytes.Equal(actual.Bytes(), want) {
				t.Errorf("%d workers produced different output: %v", workers, err)
			}
		})
	}
	wg.Wait()
}

type drip struct{ r io.Reader }

func (d drip) Read(p []byte) (int, error) { return d.r.Read(p[:min(37, len(p))]) }

type endless struct{}

func (endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(i % 37)
	}
	return len(p), nil
}

func TestLargeStreaming(t *testing.T) {
	const size = 19 << 20
	r, w := io.Pipe()
	hash := sha256.New()
	errs := make(chan error, 1)
	go func() {
		err := Compress(t.Context(), w, io.TeeReader(drip{io.LimitReader(endless{}, size)}, hash), Config{Mode: "fast", Workers: 3})
		_ = w.CloseWithError(err)
		errs <- err
	}()
	defer r.Close()
	out := sha256.New()
	if err := Decompress(t.Context(), out, drip{r}, DecodeOptions{MaxOutput: size}); err != nil {
		t.Fatal(err)
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(hash.Sum(nil), out.Sum(nil)) {
		t.Fatal("stream hash mismatch")
	}
}

type shortWriter struct{}

func (shortWriter) Write(b []byte) (int, error) { return len(b) / 2, nil }

type stalledReader struct{}

func (stalledReader) Read([]byte) (int, error) { return 0, nil }

type cancelReader struct{ cancel context.CancelFunc }

func (r cancelReader) Read(p []byte) (int, error) { r.cancel(); return min(1, len(p)), nil }

func TestCancellationAndIO(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	if err := Compress(ctx, io.Discard, cancelReader{cancel}, Config{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Decompress(ctx, io.Discard, bytes.NewReader(nil), DecodeOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := Compress(t.Context(), shortWriter{}, bytes.NewReader(nil), Config{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	if err := Compress(t.Context(), io.Discard, stalledReader{}, Config{}); !errors.Is(err, io.ErrNoProgress) {
		t.Fatal(err)
	}
	roundTrip(t, mixedInput(1<<16), Config{Mode: "extreme", SearchTime: time.Nanosecond})
}

func TestMalformedAndLimits(t *testing.T) {
	packed, _ := roundTrip(t, mixedInput(17000), Config{BlockSize: 8192, FixedBlocks: true, Entropy: EntropyNone})
	for _, at := range []int{0, 3, 4, 5, 7, 9, 16, len(packed) - 10} {
		b := bytes.Clone(packed)
		b[at] ^= 0x80
		if err := Decompress(t.Context(), io.Discard, bytes.NewReader(b), DecodeOptions{}); err == nil {
			t.Errorf("undetected corruption at %d", at)
		}
	}
	for _, n := range []int{0, 2, 6, 17, len(packed) - 1} {
		if err := Decompress(t.Context(), io.Discard, bytes.NewReader(packed[:n]), DecodeOptions{}); err == nil {
			t.Errorf("accepted truncated length %d", n)
		}
	}
	for _, b := range [][]byte{
		append(bytes.Clone(packed), 0),
		append(bytes.Clone(header[:]), 0x81, 0),
		append(bytes.Clone(header[:]), bytes.Repeat([]byte{255}, 11)...),
		append(appendInt(bytes.Clone(header[:]), 10), 0, 11, 0, 0, 0, 0),
		append(appendInt(bytes.Clone(header[:]), 10), 3, 2, 0, 0, 0, 0, 100, 0),
	} {
		if err := Decompress(t.Context(), io.Discard, bytes.NewReader(b), DecodeOptions{}); err == nil {
			t.Errorf("accepted %x", b)
		}
	}
	for _, opts := range []DecodeOptions{{MaxOutput: 16384}, {MaxBlock: 4096}} {
		if err := Decompress(t.Context(), io.Discard, bytes.NewReader(packed), opts); !errors.Is(err, ErrLimit) {
			t.Fatalf("%+v: %v", opts, err)
		}
	}
	var bomb bytes.Buffer
	bomb.Write(header[:])
	bomb.Write(binary.AppendUvarint(nil, 1<<40))
	if err := Decompress(t.Context(), io.Discard, &bomb, DecodeOptions{}); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
	if _, err := decodeEntropy(huffman, encodeHuffman(bytes.Repeat([]byte{0}, 1<<17)), 32); !errors.Is(err, ErrFormat) {
		t.Fatal(err)
	}
}

func TestEncoderBudget(t *testing.T) {
	base := Config{BlockSize: 4096, Workers: 12, Population: 10, Strategy: Evolution}
	limit := int64(workerMemory + (blockMemoryFactor+base.Population*2)*base.BlockSize)
	base.MemoryBudget = limit
	_, s := roundTrip(t, mixedInput(29000), base)
	if s.Workers != 1 {
		t.Fatal(s.Workers)
	}
	base.MemoryBudget--
	if err := Compress(t.Context(), io.Discard, bytes.NewReader(nil), base); !errors.Is(err, ErrConfig) {
		t.Fatal(err)
	}
}

func FuzzContainer(f *testing.F) {
	for _, data := range [][]byte{nil, []byte("test"), mixedInput(1900), bytes.Repeat([]byte("abc"), 2000)} {
		var packed bytes.Buffer
		if err := Compress(context.Background(), &packed, bytes.NewReader(data), Config{Workers: 1}); err != nil {
			f.Fatal(err)
		}
		f.Add(packed.Bytes())
	}
	for _, mode := range []Entropy{EntropyHuffman, EntropyANS, EntropyArithmetic} {
		var packed bytes.Buffer
		data := mixedInput(4000)
		if err := Compress(context.Background(), &packed, bytes.NewReader(data), Config{Strategy: EntropyOnly, Entropy: mode, Workers: 1}); err != nil {
			f.Fatal(err)
		}
		f.Add(packed.Bytes())
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		var out bytes.Buffer
		opts := DecodeOptions{MaxOutput: 1 << 15, MaxBlock: 1 << 15}
		if err := Decompress(t.Context(), &out, bytes.NewReader(b), opts); err == nil {
			s, err := Inspect(t.Context(), bytes.NewReader(b), opts)
			if err != nil || s.OriginalBytes != uint64(out.Len()) || s.StoredBytes != uint64(len(b)) {
				t.Fatalf("inspect %+v: %v", s, err)
			}
		}
	})
}

func FuzzProgram(f *testing.F) {
	for _, b := range [][]byte{{0, 1, 4, 0}, {0, 12, 4, 12, 2, 0}, {1, 1, 16, 4, 0, 0, 1}, {0, 10, 10, 1, 0, 1, 4, 2}} {
		for _, size := range []uint16{0, 3, 9} {
			f.Add(b, size)
		}
	}
	f.Fuzz(func(t *testing.T, b []byte, n uint16) {
		size := 1 + int(n)%4096
		if out, err := execute(t.Context(), b, size, nil); err == nil && len(out) != size {
			t.Fatalf("%d != %d", len(out), size)
		}
	})
}

func BenchmarkEncodeMixed(b *testing.B) {
	data := mixedInput(512 << 10)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if err := Compress(b.Context(), io.Discard, bytes.NewReader(data), Config{Workers: 1, BlockSize: 32768, FixedBlocks: true}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeMixed(b *testing.B) {
	data := mixedInput(512 << 10)
	var packed bytes.Buffer
	if err := Compress(b.Context(), &packed, bytes.NewReader(data), Config{Workers: 1}); err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if err := Decompress(b.Context(), io.Discard, bytes.NewReader(packed.Bytes()), DecodeOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}
