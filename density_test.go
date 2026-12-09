package padat

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestInducedSuffixOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(13, 111))
	var levels [22]suffixLevel
	for _, alphabet := range []int{2, 3, 16, 257} {
		for n := 1; n <= 130; n++ {
			symbols := make([]int32, n)
			expected := make([]int32, n)
			for i := range n - 1 {
				symbols[i] = 1 + int32(rng.IntN(alphabet-1))
				expected[i] = int32(i)
			}
			expected[n-1] = int32(n - 1)
			slices.SortFunc(expected, func(a, b int32) int {
				for a < int32(n) && b < int32(n) && symbols[a] == symbols[b] {
					a++
					b++
				}
				if a == int32(n) || b == int32(n) {
					return cmp.Compare(int32(n)-a, int32(n)-b)
				}
				return cmp.Compare(symbols[a], symbols[b])
			})
			actual := make([]int32, n)
			inducedSuffixes(symbols, alphabet, actual, levels[:])
			if !slices.Equal(expected, actual) {
				t.Fatalf("length %d, alphabet %d: got %v, want %v", n, alphabet, actual, expected)
			}
		}
	}
}

func TestClusteredLiteralsFollowRestoredOutput(t *testing.T) {
	input := make([]byte, 40<<10)
	rng := rand.New(rand.NewPCG(23, 95))
	for i := range input {
		family := [...]byte{0x10, 0x30, 0x60, 0xb0}[(i/128)%4]
		input[i] = family | byte(rng.IntN(10))
	}
	// The first literal after the match must use the byte produced by the
	// match as context. The last literal before the match has another family.
	copy(input[1024:1088], input[128:192])
	matches := []lzMatch{{at: 1024, length: 64, distance: 896}}
	var coder lzBuffers
	c := Config{Entropy: EntropyANS, WordEntropy: true, InterleavedEntropy: true}
	payload := coder.encode(nil, input, 0, matches, c)
	stats := Stats{Codecs: make(map[string]uint64)}
	decoder := decodeWorkspace{wordEntropy: true, interleaved: true}
	out, err := decoder.decodeLZ(t.Context(), payload, historyView{}, len(input), &stats)
	if err != nil || !bytes.Equal(input, out) || stats.Codecs["clustered-literals"] != 1 {
		t.Fatalf("clustered dictionary round trip: %+v, error %v", stats.Codecs, err)
	}
	for _, n := range []int{0, 1, len(payload) / 2, len(payload) - 1} {
		if _, err := decoder.decodeLZ(t.Context(), payload[:n], historyView{}, len(input), &Stats{}); !errors.Is(err, ErrFormat) {
			t.Fatalf("invalid clustered truncation at %d: %v", n, err)
		}
	}
}

func TestPricedParserRoundTrip(t *testing.T) {
	pattern := []byte("offset models trade a cheaper reference against extra literals\n")
	data := make([]byte, 0, 24<<10)
	for i := 0; i < 300; i++ {
		data = append(data, pattern[i%5:]...)
		data = append(data, byte(i))
	}
	_, stats := roundTrip(t, data, Config{Workers: 1, Strategy: Dictionary, Parser: OptimalParser, BlockSize: 8192})
	if stats.SearchIterations < uint64(len(data)) {
		t.Fatalf("priced search did not run: %+v", stats)
	}
}

func TestRejectPreviousDensityWire(t *testing.T) {
	archive, _ := roundTrip(t, bytes.Repeat([]byte("member"), 200), Config{})
	prior := bytes.Clone(archive)
	prior[4]--
	if err := Decompress(t.Context(), io.Discard, bytes.NewReader(prior), DecodeOptions{}); !errors.Is(err, ErrFormat) {
		t.Fatalf("expected unsupported version error, got %v", err)
	}
}

func TestContextualRankModel(t *testing.T) {
	rng := rand.New(rand.NewPCG(91, 43))
	ranks := make([]byte, 32<<10)
	for i := range ranks {
		if i/128%2 == 0 {
			ranks[i] = byte(rng.IntN(4))
		} else {
			ranks[i] = 80 + byte(rng.IntN(25))
		}
	}
	wire := packRanks(nil, ranks, Config{Entropy: EntropyANS})
	if len(wire) == 0 || wire[0] != 1 {
		t.Fatal("expected a contextual rank payload")
	}
	frame := cursor{data: wire}
	var decoder decodeWorkspace
	decoded, _, err := decoder.unpackRanks(t.Context(), &frame, len(ranks), &Stats{})
	if err != nil || decoded.left != len(ranks) || !frame.done() {
		t.Fatalf("unpack ranks: %v", err)
	}
	for i, expect := range ranks {
		if got, ok := decoded.next(); !ok || got != expect {
			t.Fatalf("rank %d: got %d, want %d", i, got, expect)
		}
	}
}
