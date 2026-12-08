package padat

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math/rand/v2"
	"os"
	"testing"
	"time"
)

// BenchmarkDecodeArchive isolates decoding from the encoder's CPU samples.
func BenchmarkDecodeArchive(b *testing.B) {
	path := os.Getenv("PADAT_PROFILE_ARCHIVE")
	if path == "" {
		b.Skip("set PADAT_PROFILE_ARCHIVE to an existing archive")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	stats, err := Inspect(b.Context(), bytes.NewReader(data), DecodeOptions{})
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(stats.OriginalBytes))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := Decompress(b.Context(), io.Discard, bytes.NewReader(data), DecodeOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func TestInterleavedEntropy(t *testing.T) {
	for n := 512; n <= 517; n++ {
		data := mixedInput(n)
		model := makeModel(data)
		states, tail := encodeANSFour(data, &model, nil, false)
		code := model.marshal()
		for _, s := range states {
			code = binary.LittleEndian.AppendUint32(code, s)
		}
		code = append(code, tail...)
		actual, _, err := decodeANSFour(code, len(data), nil, false)
		if err != nil || !bytes.Equal(data, actual) {
			t.Fatalf("size %d: %v", n, err)
		}
		if _, _, err := decodeANSFour(code[:len(code)-1], len(data), nil, false); err == nil {
			t.Fatal("accepted truncated lane")
		}
	}
	data := mixedInput(213801)
	frame, _ := roundTrip(t, data, Config{Entropy: EntropyANS, InterleavedEntropy: true, Workers: 2})
	s, err := Inspect(t.Context(), bytes.NewReader(frame), DecodeOptions{})
	if err != nil || s.StoredBytes != uint64(len(frame)) || frame[5]&2 == 0 {
		t.Fatalf("inspect %+v %v", s, err)
	}
}

func TestPackedDictionary(t *testing.T) {
	data := mixedInput(333333)
	frame, _ := roundTrip(t, data, Config{Strategy: Dictionary, Entropy: EntropyANS, PackedCommands: true, InterleavedEntropy: true, Workers: 3, BlockSize: 16384})
	stats, err := Inspect(t.Context(), bytes.NewReader(frame), DecodeOptions{})
	if err != nil || stats.DictionaryBlocks == 0 || stats.StoredBytes != uint64(len(frame)) || frame[5]&2 == 0 {
		t.Fatalf("packed dictionary %+v %v", stats, err)
	}
	frame[5] &^= 2
	if err := Decompress(t.Context(), io.Discard, bytes.NewReader(frame), DecodeOptions{}); err == nil {
		t.Fatal("accepted packed frame without its feature bit")
	}
}

func TestRollingWindowWrap(t *testing.T) {
	var data []byte
	for i := range 190 {
		data = append(data, mixedInput(7823+i%13)...)
	}
	cfg := Config{Strategy: Dictionary, BlockSize: 4096, WindowSize: 19000, Workers: 1}
	first, _ := roundTrip(t, data, cfg)
	cfg.Workers = 4
	parallel, _ := roundTrip(t, data, cfg)
	if !bytes.Equal(first, parallel) {
		t.Fatal("rolling history changed with worker scheduling")
	}
}

func TestDecodedHistoryWrap(t *testing.T) {
	h := decodedHistory{data: make([]byte, MaxWindowSize)}
	block := mixedInput(777321)
	h.add(block)
	h.add(block[169:])
	joined := append(bytes.Clone(block), block[169:]...)
	want := joined[len(joined)-MaxWindowSize:]
	out := make([]byte, len(want))
	if n := h.view().copyFrom(out, 0); n != len(want) || !bytes.Equal(out, want) {
		t.Fatal("wrapped history differs from append-only history")
	}
}

func FuzzPackedDictionary(f *testing.F) {
	cfg, err := (Config{Strategy: Dictionary, Entropy: EntropyANS, PackedCommands: true, InterleavedEntropy: true}).normalized()
	if err != nil {
		f.Fatal(err)
	}
	src := mixedInput(6363)
	var w matchWorkspace
	matches, _ := w.parse(context.Background(), src, 0, cfg.matchOptions(time.Time{}))
	payload := w.streams.encode(nil, src, 0, matches, cfg)
	f.Add(payload, uint16(len(src)))
	f.Fuzz(func(t *testing.T, payload []byte, n uint16) {
		size := int(n) % 8192
		if size == 0 {
			return
		}
		d := decodeWorkspace{interleaved: true}
		if out, err := d.decodeLZ(t.Context(), payload, historyView{}, size, &Stats{}, true); err == nil && len(out) != size {
			t.Fatalf("invalid decoded size %d", len(out))
		}
	})
}

func TestBitLane(t *testing.T) {
	var w bitLane
	parts := []int{0, 20, 3, 19, 1, 8, 20, 5, 7, 20, 16, 2, 18}
	for i, n := range parts {
		w.put(uint32(i*31415)&((1<<n)-1), n)
	}
	stream := w.finish()
	for _, extra := range []bool{false, true} {
		r := bitLane{data: bytes.Clone(stream)}
		if extra {
			r.data = append(r.data, 0)
		}
		for i, n := range parts {
			if got, want := r.get(n), i*31415&((1<<n)-1); got != want {
				t.Fatalf("field %d: got %d, want %d", i, got, want)
			}
		}
		if r.done() == extra {
			t.Fatalf("bad termination with extra byte %v", extra)
		}
	}
}

func TestHistoryAfterGeneratorBlocks(t *testing.T) {
	gen := make([]byte, 4096*13)
	for i := range gen {
		gen[i] = byte(i * 19)
	}
	data := append(bytes.Clone(gen), mixedInput(6*4096)...)
	data = append(data, gen[6000:6000+900]...)
	data = append(data, mixedInput(7000)...)
	cfg := Config{BlockSize: 4096, WindowSize: 16384, Workers: 1}
	serial, _ := roundTrip(t, data, cfg)
	cfg.Workers = 4
	parallel, _ := roundTrip(t, data, cfg)
	if !bytes.Equal(serial, parallel) {
		t.Fatal("skipped blocks changed deterministic history")
	}
}

func TestWordEntropy(t *testing.T) {
	for _, data := range [][]byte{
		bytes.Repeat([]byte{51}, 512),
		bytes.Repeat([]byte{51, 42}, 513),
		mixedInput(512), mixedInput(515), mixedInput(8193),
	} {
		m := makeModel(data)
		states, tail := encodeANSFour(data, &m, nil, true)
		code := m.marshal()
		initial := len(code)
		for _, state := range states {
			code = binary.LittleEndian.AppendUint32(code, state)
		}
		code = append(code, tail...)
		out, _, err := decodeANSFour(code, len(data), nil, true)
		if err != nil || !bytes.Equal(out, data) {
			t.Fatalf("size %d: %v", len(data), err)
		}
		for _, broken := range [][]byte{
			code[:len(code)-1],
			append(bytes.Clone(code), 0, 0),
			code[:initial+15],
		} {
			if _, _, err := decodeANSFour(broken, len(data), nil, true); err == nil {
				t.Fatal("accepted malformed word rANS payload")
			}
		}
		binary.LittleEndian.PutUint32(code[initial:], 1<<31)
		if _, _, err := decodeANSFour(code, len(data), nil, true); err == nil {
			t.Fatal("accepted out-of-range word rANS state")
		}
	}
	cfg := Config{WordEntropy: true, Strategy: Dictionary, Entropy: EntropyANS, Workers: 2}
	archive, _ := roundTrip(t, mixedInput(333333), cfg)
	stats, err := Inspect(t.Context(), bytes.NewReader(archive), DecodeOptions{})
	if err != nil || stats.Codecs["word-ans"] == 0 || archive[5]&4 == 0 {
		t.Fatalf("word entropy not selected: %+v %v", stats, err)
	}
	archive[5] &^= 4
	if err := Decompress(t.Context(), io.Discard, bytes.NewReader(archive), DecodeOptions{}); err == nil {
		t.Fatal("accepted word entropy without its feature bit")
	}
}

func FuzzWordEntropy(f *testing.F) {
	data := mixedInput(2083)
	m := makeModel(data)
	states, tail := encodeANSFour(data, &m, nil, true)
	lane := m.marshal()
	for _, state := range states {
		lane = binary.LittleEndian.AppendUint32(lane, state)
	}
	f.Add(append(lane, tail...), uint16(len(data)))
	f.Fuzz(func(t *testing.T, payload []byte, n uint16) {
		size := int(n)%8192 + 1
		if out, _, err := decodeANSFour(payload, size, nil, true); err == nil && len(out) != size {
			t.Fatalf("invalid decoded size %d", len(out))
		}
	})
}

func TestBalancedTableBudget(t *testing.T) {
	cfg := Config{Workers: 1}
	full, err := cfg.normalized()
	if err != nil || full.MatchHashBits != 19 || full.MatchKeyBytes != 5 {
		t.Fatalf("default matcher: %+v %v", full, err)
	}
	cfg.MemoryBudget = int64(workerMemory + 38*full.BlockSize + 8*full.WindowSize)
	tight, err := cfg.normalized()
	if err != nil || tight.MatchHashBits >= full.MatchHashBits {
		t.Fatalf("constrained matcher: %+v %v", tight, err)
	}
	cfg.MatchHashBits = full.MatchHashBits
	if _, err := cfg.normalized(); err == nil {
		t.Fatal("explicit larger table accepted over budget")
	}
}

func TestAdaptiveRollingHash(t *testing.T) {
	uniform := make([]byte, 16384)
	rng := rand.New(rand.NewPCG(17, 99))
	for i := range uniform {
		uniform[i] = byte(rng.Uint64())
	}
	cfg := Config{BlockSize: len(uniform), FixedBlocks: true, Workers: 1}
	resolved, err := cfg.normalized()
	if err != nil || resolved.rollingHashBits(uniform) != 17 ||
		resolved.rollingHashBits(make([]byte, len(uniform))) != 19 {
		t.Fatalf("adaptive hash choice: %+v %v", resolved, err)
	}
	cfg.MatchHashBits = 19
	explicit, err := cfg.normalized()
	if err != nil || explicit.rollingHashBits(uniform) != 19 {
		t.Fatalf("explicit hash choice: %+v %v", explicit, err)
	}
	cfg.MatchHashBits = 0
	data := append(bytes.Repeat(uniform, 3), mixedInput(len(uniform)*4)...)
	single, _ := roundTrip(t, data, cfg)
	cfg.Workers = 4
	parallel, _ := roundTrip(t, data, cfg)
	if !bytes.Equal(single, parallel) {
		t.Fatal("adaptive rolling hash changed with worker count")
	}
}

func TestRollingIndexAcrossPositionEpoch(t *testing.T) {
	pattern := []byte("the quick brown fox jumps again")
	data := bytes.Repeat(pattern, 7)
	for _, start := range []uint64{0, 1<<32 - 64, 1 << 32} {
		index := newRollingIndex(4096, 4096, 1, 17, 5)
		view := index.add(data, 0, start)
		at := len(pattern) * 4
		best, _ := view.lookup(data, at, parseOptions{window: 4096, depth: 8, maxLength: len(data)})
		if best.distance != len(pattern) || best.length != len(data)-at {
			t.Fatalf("at stream position %d, got %+v", start, best)
		}
	}
}

func TestShortCopiesAcrossHistoryBoundaries(t *testing.T) {
	history := historyView{older: []byte{1, 2, 3, 4, 5}, newer: []byte{6, 7, 8, 9, 10, 11}}
	prefix := append(bytes.Clone(history.older), history.newer...)
	for _, match := range []struct{ distance, length int }{
		{11, 4}, // entirely in the older slice
		{6, 5},  // entirely in the newer slice
		{8, 6},  // crosses the history wrap
		{5, 17}, // crosses into overlapping output
		{10, 3}, // minimum packed match length
	} {
		all := bytes.Clone(prefix)
		for range match.length {
			all = append(all, all[len(all)-match.distance])
		}
		var buffers lzBuffers
		payload := buffers.encode(nil, all, len(prefix), []lzMatch{
			{at: len(prefix), length: match.length, distance: match.distance},
		}, Config{PackedCommands: true, Entropy: EntropyNone})
		var decoder decodeWorkspace
		got, err := decoder.decodeLZ(t.Context(), payload, history, match.length, &Stats{}, true)
		if err != nil || !bytes.Equal(got, all[len(prefix):]) {
			t.Fatalf("distance %d length %d: %x, %v", match.distance, match.length, got, err)
		}
	}
}
