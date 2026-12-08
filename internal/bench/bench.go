package bench

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"padat"
)

type codec struct {
	name, level, exe string
	encode, decode   []string
	native           bool
}

type row struct {
	Group, Dataset, Algorithm, Level                                                                string
	OriginalBytes, CompressedBytes                                                                  int64
	Ratio, EncodeSeconds, DecodeSeconds, EncodeMiBs, DecodeMiBs, EncodeCPUSeconds, DecodeCPUSeconds float64
	EncodePeakRSS, DecodePeakRSS                                                                    int64
	SearchIterations, Generations, PeakDiversity, MetadataBytes, EntropyOverheadBytes               *uint64
	EncodeAllocations, EncodeAllocatedBytes, DecodeAllocations, DecodeAllocatedBytes                *uint64
	SHA256                                                                                          string
	Samples                                                                                         []trialSample `json:",omitempty"`
}

type trialSample struct {
	EncodeWallSeconds, DecodeWallSeconds float64
	EncodeCPUSeconds, DecodeCPUSeconds   float64
	EncodePeakRSS, DecodePeakRSS         int64
}

type report struct {
	NativeFormat string
	Repetitions  int
	Jobs         int
	Rows         []row
	Unavailable  []string
}

func external(name, level string, enc, dec []string) codec {
	return codec{name: name, level: level, exe: name, encode: enc, decode: dec}
}

func matrix(profile, self string) ([]codec, error) {
	var list []codec
	add := func(name, level string, args ...string) {
		enc := []string{"compress", "--workers", "1", "--seed", "42"}
		if strings.HasPrefix(profile, "balanced-") {
			enc = append(enc, "--classic-lanes", "--full-search")
		}
		enc = append(enc, args...)
		list = append(list, codec{name, level, self, enc, []string{"decompress"}, true})
	}
	if profile == "full" || profile == "competition" {
		add("padat", "fast", "--mode", "fast")
		add("padat", "balanced", "--mode", "balanced")
		add("padat", "high", "--mode", "high")
		add("padat", "extreme", "--mode", "extreme")
		for _, lev := range []struct{ name, low, high string }{
			{"gzip", "1", "9"}, {"zstd", "1", "9"}, {"brotli", "1", "9"},
			{"lz4", "1", "9"}, {"xz", "0", "6"}, {"bzip2", "1", "9"},
		} {
			for _, level := range []string{lev.low, lev.high} {
				enc := []string{"-" + level, "-c"}
				dec := []string{"-d", "-c"}
				switch lev.name {
				case "gzip":
					enc = append(enc, "-n")
				case "zstd":
					enc = append(enc, "-q", "-T1")
					dec = append(dec, "-q")
				case "brotli":
					enc = []string{"-q", level, "-c"}
				case "lz4":
					enc = append(enc, "-q", "-T1")
					dec = append(dec, "-q")
				case "xz":
					enc = append(enc, "-T1")
				}
				list = append(list, external(lev.name, level, enc, dec))
			}
		}
	}
	if profile == "full" || profile == "search" {
		for _, v := range []struct{ name, strategy, entropy string }{
			{"A", "raw", "none"}, {"B", "entropy", "huffman"}, {"C", "pattern", "none"},
			{"D", "greedy", "none"}, {"E", "evolution", "none"}, {"F", "evolution", "auto"}, {"beam", "beam", "none"},
		} {
			add("ablation", v.name, "--strategy", v.strategy, "--entropy", v.entropy)
		}
	}
	if profile == "full" || profile == "entropy" {
		for _, name := range []string{"huffman", "arithmetic", "ans"} {
			add("entropy", name, "--strategy", "entropy", "--entropy", name, "--fixed-blocks")
		}
	}
	if profile == "hybrid" {
		for _, strategy := range []string{"greedy", "beam", "evolution"} {
			add("hybrid", strategy, "--strategy", strategy, "--entropy", "auto")
		}
	}
	if profile == "dictionary" {
		add("dictionary", "balanced", "--mode", "balanced")
		add("dictionary", "dense-history", "--mode", "balanced", "--history-stride", "1")
		add("dictionary", "sparse-history", "--mode", "balanced", "--history-stride", "4")
		add("dictionary", "no-predictor", "--mode", "balanced", "--no-predictor")
		add("dictionary", "planes", "--mode", "balanced", "--strategy", "planes")
		add("dictionary", "no-history", "--mode", "balanced", "--no-history")
		add("dictionary", "no-repeat", "--mode", "balanced", "--no-repeat-distance")
		add("dictionary", "plain-lanes", "--mode", "balanced", "--strategy", "lz", "--entropy", "none")
		add("dictionary", "lz-ans", "--mode", "balanced", "--strategy", "lz", "--entropy", "ans")
		add("dictionary", "greedy", "--mode", "balanced", "--parser", "greedy")
		add("dictionary", "optimal", "--mode", "balanced", "--parser", "optimal")
		add("dictionary", "literal-context", "--mode", "balanced", "--literal-context")
		add("dictionary", "extreme-no-bwt", "--mode", "extreme", "--no-transform")
		add("dictionary", "extreme", "--mode", "extreme")
		add("dictionary", "bwt", "--mode", "high", "--strategy", "bwt")
	}
	if profile == "research" {
		add("padat", "high", "--mode", "high")
		add("padat", "extreme", "--mode", "extreme")
		for _, level := range []string{"3", "5"} {
			list = append(list, external("zpaq", level, nil, nil))
		}
	}
	if profile == "balanced" || profile == "frontier" || profile == "headroom-final" || profile == "resource" || profile == "resource-serial" {
		add("padat", "balanced", "--mode", "balanced")
	}
	if profile == "frontier" || profile == "reference-sweep" {
		for _, level := range []string{"1", "3", "6", "9", "12", "15"} {
			list = append(list, external("zstd", level, []string{"-" + level, "-c", "-q", "-T1"}, []string{"-dc", "-q"}))
		}
		for _, level := range []string{"1", "3", "6", "9", "12"} {
			list = append(list, external("lz4", level, []string{"-" + level, "-c", "-q", "-T1"}, []string{"-dc", "-q"}))
		}
		for _, level := range []string{"1", "3", "5", "7", "9"} {
			list = append(list, external("brotli", level, []string{"-q", level, "-c"}, []string{"-dc"}))
		}
		for _, level := range []string{"1", "3", "6", "9"} {
			list = append(list, external("bzip2", level, []string{"-" + level, "-c"}, []string{"-dc"}))
		}
		for _, level := range []string{"0", "2", "4", "6"} {
			list = append(list, external("xz", level, []string{"-" + level, "-c", "-T1"}, []string{"-dc"}))
		}
		list = append(list,
			external("zstd", "9-small-window", []string{"-9", "-c", "-q", "-T1", "--zstd=windowLog=17,chainLog=16,hashLog=16"}, []string{"-dc", "-q", "-M4MB"}),
			external("lz4", "9-64KiB", []string{"-9", "-c", "-q", "-T1", "-B4", "-BI"}, []string{"-dc", "-q"}),
			external("brotli", "6-small-window", []string{"-q", "6", "-w", "17", "-c"}, []string{"-dc"}),
			external("xz", "6-16MiB", []string{"-6", "-c", "-T1", "--memlimit-compress=16MiB"}, []string{"-dc", "--memlimit-decompress=16MiB"}),
		)
	}

	if profile == "window-study" {
		add("padat", "balanced")
		add("padat-trial", "768KiB", "--window-size", "786432")
		add("padat-trial", "1MiB", "--window-size", "1048576")
		add("padat-trial", "1MiB-depth12", "--window-size", "1048576", "--match-depth", "12")
	}

	if profile == "resource-serial" {
		for _, window := range []struct{ name, parameters string }{
			{"512KiB", "windowLog=19,hashLog=16,chainLog=16"},
			{"1MiB", "windowLog=20,hashLog=17,chainLog=17"},
		} {
			for _, level := range []string{"6", "8"} {
				list = append(list, external("zstd", level+"-"+window.name+"-serial", []string{
					"-" + level, "-c", "-q", "--single-thread", "--zstd=" + window.parameters,
				}, []string{"-dc", "-q", "-M4MB"}))
			}
		}
	}

	if profile == "resource" {
		for _, level := range []string{"3", "6", "8"} {
			list = append(list, external("zstd", level+"-1MiB", []string{
				"-" + level, "-c", "-q", "-T1", "--zstd=windowLog=20,hashLog=17,chainLog=17",
			}, []string{"-dc", "-q", "-M4MB"}))
		}
		for _, level := range []string{"fastest", "default", "better"} {
			list = append(list, codec{name: "klauspost", level: level + "-1MiB", exe: "padat-klauspost",
				encode: []string{"-level", level, "-window", "1048576"}, decode: []string{"-d", "-window", "1048576"}})
		}
		list = append(list,
			external("lz4", "3", []string{"-3", "-c", "-q", "-T1"}, []string{"-dc", "-q"}),
			external("gzip", "6", []string{"-6", "-c", "-n"}, []string{"-dc"}),
			external("brotli", "6-128KiB", []string{"-q", "6", "-w", "17", "-c"}, []string{"-dc"}),
			external("xz", "2-16MiB", []string{"-2", "-c", "-T1", "--memlimit-compress=16MiB"}, []string{"-dc", "--memlimit-decompress=16MiB"}),
		)
	}

	if profile == "headroom-zstd" || profile == "headroom-final" {
		levels := []string{"1", "5", "6"}
		if profile == "headroom-zstd" {
			levels = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "12", "15"}
		}
		for _, level := range levels {
			list = append(list, external("zstd", level, []string{"-" + level, "-c", "-q", "-T1"}, []string{"-dc", "-q"}))
		}
		type reference struct{ name, level, parameters, limit string }
		constrained := []reference{
			{"6-1MiB-window", "-6", "windowLog=20,hashLog=17,chainLog=17", "-M4MB"},
			{"8-1MiB-window", "-8", "windowLog=20,hashLog=17,chainLog=17", "-M4MB"},
			{"9-1MiB-window", "-9", "windowLog=20,hashLog=17,chainLog=17", "-M4MB"},
		}
		if profile == "headroom-zstd" {
			constrained = append(constrained,
				reference{"9-2MiB-window", "-9", "windowLog=21,hashLog=19,chainLog=19", "-M8MB"},
				reference{"12-4MiB-window", "-12", "windowLog=22,hashLog=19,chainLog=19", "-M8MB"},
			)
		}
		for _, entry := range constrained {
			list = append(list, external("zstd", entry.name, []string{entry.level, "-c", "-q", "-T1", "--zstd=" + entry.parameters}, []string{"-dc", "-q", entry.limit}))
		}
	}
	if profile == "headroom-tuning" {
		add("padat-trial", "word-ans", "--word-entropy")
		add("padat", "balanced")
		add("padat-trial", "window-256KiB", "--window-size", "262144")
		add("padat-trial", "window-768KiB", "--window-size", "786432")
		add("padat-trial", "window-1MiB", "--window-size", "1048576")
		add("padat-trial", "greedy", "--parser", "greedy")
		add("padat-trial", "optimal", "--parser", "optimal")
		add("padat-trial", "context", "--literal-context")
		add("padat-trial", "huffman", "--entropy", "huffman")
		add("padat-trial", "adaptive-depth", "--adaptive-depth")
	}

	if profile == "headroom-codec" {
		add("padat", "balanced")
		add("padat-trial", "word-ans", "--word-entropy")
		add("padat-trial", "key-5", "--match-key", "5")
		add("padat-trial", "key-6", "--match-key", "6")
		add("padat-trial", "depth-5", "--match-depth", "5")
		add("padat-trial", "word-depth-5", "--word-entropy", "--match-depth", "5")
	}

	if profile == "headroom-index" {
		add("padat", "balanced")
		add("padat-trial", "hash-18", "--match-hash-bits", "18")
		add("padat-trial", "hash-19", "--match-hash-bits", "19")
		add("padat-trial", "hash-20", "--match-hash-bits", "20")
		add("padat-trial", "hash-19-deeper", "--match-hash-bits", "19", "--match-depth", "12")
		add("padat-trial", "hash-19-window-768KiB", "--match-hash-bits", "19", "--window-size", "786432")
	}

	if profile == "headroom-combined" {
		add("padat", "balanced")
		add("padat-trial", "word-key5-hash19", "--word-entropy", "--match-key", "5", "--match-hash-bits", "19")
		add("padat-trial", "word-key5-hash19-depth5", "--word-entropy", "--match-key", "5", "--match-hash-bits", "19", "--match-depth", "5")
		add("padat-trial", "word-key5-hash19-depth12", "--word-entropy", "--match-key", "5", "--match-hash-bits", "19", "--match-depth", "12")
		add("padat-trial", "word-key5-hash19-window768", "--word-entropy", "--match-key", "5", "--match-hash-bits", "19", "--window-size", "786432")
	}

	if profile == "headroom-random" {
		add("padat", "balanced")
		add("padat-trial", "forced-hash-19", "--match-hash-bits", "19")
	}

	if profile == "headroom-segments" {
		base := []string{"--word-entropy", "--match-key", "5", "--match-hash-bits", "19"}
		add("padat", "default-segments", base...)
		add("padat-trial", "128KiB", append(slices.Clone(base), "--block-size", "131072")...)
		add("padat-trial", "384KiB", append(slices.Clone(base), "--block-size", "393216")...)
		add("padat-trial", "fixed", append(slices.Clone(base), "--fixed-blocks")...)
		add("padat-trial", "adaptive-depth", append(slices.Clone(base), "--adaptive-depth")...)
	}

	if profile == "balanced-tuning" {
		add("padat", "balanced")
		add("padat-trial", "block-local", "--history-stride", "2")
		add("padat-trial", "depth-3", "--match-depth", "3")
		add("padat-trial", "depth-5", "--match-depth", "5")
		add("padat-trial", "greedy", "--parser", "greedy")
		add("padat-trial", "short-window", "--window-size", "262144")
		add("padat-trial", "interleaved", "--interleaved-entropy")
		add("padat-trial", "depth-3-interleaved", "--match-depth", "3", "--interleaved-entropy")
	}

	if profile == "balanced-layout" {
		add("padat", "balanced")
		add("padat-trial", "packed", "--packed-commands")
		add("padat-trial", "screen", "--screen-blocks")
		add("padat-trial", "adaptive-depth", "--adaptive-depth")
		add("padat-trial", "packed-interleaved", "--packed-commands", "--interleaved-entropy")
		add("padat-trial", "packed-screen", "--packed-commands", "--screen-blocks")
		add("padat-trial", "all", "--packed-commands", "--interleaved-entropy", "--screen-blocks", "--adaptive-depth")
	}

	if profile == "balanced-variants" {
		add("padat", "balanced", "--packed-commands", "--interleaved-entropy")
		add("padat-trial", "screen", "--packed-commands", "--interleaved-entropy", "--screen-blocks")
		add("padat-trial", "depth", "--packed-commands", "--interleaved-entropy", "--adaptive-depth")
		add("padat-trial", "short-window", "--packed-commands", "--interleaved-entropy", "--window-size", "262144")
	}

	if profile == "balanced-numerical" {
		add("padat", "balanced", "--packed-commands", "--interleaved-entropy", "--screen-blocks")
		add("padat-trial", "sampled-predictor", "--packed-commands", "--interleaved-entropy", "--screen-blocks", "--probe-predictor")
	}

	if len(list) == 0 {
		return nil, fmt.Errorf("unknown benchmark matrix %q", profile)
	}
	return list, nil
}

type measure struct {
	wall, cpu float64
	rss       int64
}

func timed(ctx context.Context, exe string, args []string, in, out string) (measure, error) {
	input, err := os.Open(in)
	if err != nil {
		return measure{}, err
	}
	defer input.Close()
	output, err := os.Create(out)
	if err != nil {
		return measure{}, err
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = input, output, os.Stderr
	start := time.Now()
	err = cmd.Run()
	elapsed := time.Since(start).Seconds()
	closeErr := output.Close()
	if err != nil {
		return measure{}, err
	}
	if closeErr != nil {
		return measure{}, closeErr
	}
	return measure{elapsed, (cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()).Seconds(), peakRSS(cmd.ProcessState)}, nil
}

func fingerprint(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return n, fmt.Sprintf("%x", h.Sum(nil)), err
}

func equalFiles(a, b string) (bool, error) {
	x, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer x.Close()
	y, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer y.Close()
	var p, q [32 << 10]byte
	for {
		n, e := io.ReadFull(x, p[:])
		m, f := io.ReadFull(y, q[:])
		if e != nil && e != io.EOF && e != io.ErrUnexpectedEOF {
			return false, e
		}
		if f != nil && f != io.EOF && f != io.ErrUnexpectedEOF {
			return false, f
		}
		if n != m || !slices.Equal(p[:n], q[:m]) {
			return false, nil
		}
		if e != nil || f != nil {
			return e == f, nil
		}
	}
}

func inspect(ctx context.Context, path string) (padat.Stats, error) {
	f, err := os.Open(path)
	if err != nil {
		return padat.Stats{}, err
	}
	defer f.Close()
	return padat.Inspect(ctx, f, padat.DecodeOptions{})
}

func sample(ctx context.Context, c codec, scratch, file, group, name string, size int64, hash string, reps int) (row, error) {
	archive, restore := filepath.Join(scratch, "archive"), filepath.Join(scratch, "restore")
	telemetry, decodeStats := filepath.Join(scratch, "telemetry"), filepath.Join(scratch, "decode-telemetry")
	if c.name == "zpaq" {
		archive += ".zpaq"
	}
	r := row{Group: group, Dataset: name, Algorithm: c.name, Level: c.level, OriginalBytes: size, SHA256: hash}
	var encode, decode []float64
	for i := 0; i < reps; i++ {
		e, d := c.encode, c.decode
		if c.native {
			e = append(slices.Clone(e), "--stats", telemetry, "-")
			d = append(slices.Clone(d), "--max-output", strconv.FormatInt(max(size, 1), 10), "--stats", decodeStats, "-")
		}
		var em, dm measure
		var err error
		if c.name == "zpaq" {
			em, dm, err = timedZpaq(ctx, c, scratch, file, archive, restore)
			if err != nil {
				return r, err
			}
		} else {
			em, err = timed(ctx, c.exe, e, file, archive)
			if err != nil {
				return r, fmt.Errorf("encode: %w", err)
			}
			dm, err = timed(ctx, c.exe, d, archive, restore)
			if err != nil {
				return r, fmt.Errorf("decode: %w", err)
			}
		}
		info, err := os.Stat(archive)
		if err != nil {
			return r, err
		}
		if i > 0 && r.CompressedBytes != info.Size() {
			return r, fmt.Errorf("unstable compressed size")
		}
		r.CompressedBytes = info.Size()
		n, actual, err := fingerprint(restore)
		if err != nil {
			return r, err
		}
		same, err := equalFiles(file, restore)
		if err != nil {
			return r, err
		}
		if !same || n != size || actual != hash {
			return r, fmt.Errorf("round-trip mismatch")
		}
		r.Samples = append(r.Samples, trialSample{
			EncodeWallSeconds: em.wall, DecodeWallSeconds: dm.wall,
			EncodeCPUSeconds: em.cpu, DecodeCPUSeconds: dm.cpu,
			EncodePeakRSS: em.rss, DecodePeakRSS: dm.rss,
		})
		encode = append(encode, em.wall)
		decode = append(decode, dm.wall)
		r.EncodeCPUSeconds += em.cpu / float64(reps)
		r.DecodeCPUSeconds += dm.cpu / float64(reps)
		r.EncodePeakRSS = max(r.EncodePeakRSS, em.rss)
		r.DecodePeakRSS = max(r.DecodePeakRSS, dm.rss)
	}
	slices.Sort(encode)
	slices.Sort(decode)
	r.EncodeSeconds = medianSorted(encode)
	r.DecodeSeconds = medianSorted(decode)
	if size > 0 {
		r.Ratio = float64(r.CompressedBytes) / float64(size)
		r.EncodeMiBs = float64(size) / (1 << 20) / r.EncodeSeconds
		r.DecodeMiBs = float64(size) / (1 << 20) / r.DecodeSeconds
	}
	if c.native {
		b, err := os.ReadFile(telemetry)
		if err != nil {
			return r, err
		}
		var s struct {
			padat.EncodeStats
			Allocations, AllocatedBytes uint64
		}
		if err := json.Unmarshal(b, &s); err != nil {
			return r, err
		}
		m, err := inspect(ctx, archive)
		if err != nil {
			return r, err
		}
		r.SearchIterations, r.Generations, r.PeakDiversity = &s.SearchIterations, &s.Generations, &s.PeakDiversity
		r.MetadataBytes, r.EntropyOverheadBytes = &m.MetadataBytes, &m.EntropyOverheadBytes
		samples, err := os.ReadFile(decodeStats)
		if err != nil {
			return r, err
		}
		var ds struct{ Allocations, AllocatedBytes uint64 }
		if err := json.Unmarshal(samples, &ds); err != nil {
			return r, err
		}
		r.EncodeAllocations, r.EncodeAllocatedBytes = &s.Allocations, &s.AllocatedBytes
		r.DecodeAllocations, r.DecodeAllocatedBytes = &ds.Allocations, &ds.AllocatedBytes
	}
	return r, nil
}

func medianSorted(times []float64) float64 {
	return (times[(len(times)-1)/2] + times[len(times)/2]) / 2
}

func writeCSV(path string, rows []row) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.Write(strings.Fields("group dataset algorithm level original_bytes compressed_bytes ratio encode_seconds decode_seconds encode_mib_s decode_mib_s encode_cpu_s decode_cpu_s encode_peak_rss_bytes decode_peak_rss_bytes search_iterations generations peak_diversity metadata_bytes entropy_overhead_bytes encode_allocations encode_allocated_bytes decode_allocations decode_allocated_bytes sha256")); err != nil {
		return err
	}
	decimal := func(v float64) string { return strconv.FormatFloat(v, 'f', 8, 64) }
	integer := func(v int64) string { return strconv.FormatInt(v, 10) }
	nullable := func(v *uint64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatUint(*v, 10)
	}
	for _, r := range rows {
		if err := w.Write([]string{r.Group, r.Dataset, r.Algorithm, r.Level, integer(r.OriginalBytes), integer(r.CompressedBytes), decimal(r.Ratio), decimal(r.EncodeSeconds), decimal(r.DecodeSeconds), decimal(r.EncodeMiBs), decimal(r.DecodeMiBs), decimal(r.EncodeCPUSeconds), decimal(r.DecodeCPUSeconds), integer(r.EncodePeakRSS), integer(r.DecodePeakRSS), nullable(r.SearchIterations), nullable(r.Generations), nullable(r.PeakDiversity), nullable(r.MetadataBytes), nullable(r.EntropyOverheadBytes), nullable(r.EncodeAllocations), nullable(r.EncodeAllocatedBytes), nullable(r.DecodeAllocations), nullable(r.DecodeAllocatedBytes), r.SHA256}); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func markdown(r report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Benchmark results\n\n%d run(s) per file and setting with up to %d concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.\n\n", r.Repetitions, r.Jobs)
	fmt.Fprintf(&b, "Native container format is %s.\n\n", r.NativeFormat)
	if len(r.Unavailable) > 0 {
		fmt.Fprintf(&b, "Unavailable tools: %s.\n\n", strings.Join(r.Unavailable, ", "))
	}
	type key struct{ group, algorithm, level string }
	values := make(map[key]row)
	limits := make(map[string]float64)
	var keys []key
	for _, v := range r.Rows {
		k := key{v.Group, v.Algorithm, v.Level}
		a, ok := values[k]
		if !ok {
			keys = append(keys, k)
		}
		a.OriginalBytes += v.OriginalBytes
		a.CompressedBytes += v.CompressedBytes
		a.EncodeSeconds += v.EncodeSeconds
		a.DecodeSeconds += v.DecodeSeconds
		a.EncodePeakRSS = max(a.EncodePeakRSS, v.EncodePeakRSS)
		a.DecodePeakRSS = max(a.DecodePeakRSS, v.DecodePeakRSS)
		values[k] = a
		if v.Algorithm == "padat" && v.Level == "balanced" {
			limits[v.Group] += v.EncodeSeconds
		}
	}
	fmt.Fprintln(&b, "| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |")
	fmt.Fprintln(&b, "|---|---|---|---:|---:|---:|---:|---:|---:|---:|")
	for _, k := range keys {
		a := values[k]
		mib := float64(a.OriginalBytes) / (1 << 20)
		ratio := 0.0
		if a.OriginalBytes != 0 {
			ratio = float64(a.CompressedBytes) / float64(a.OriginalBytes)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %.5f | %.2f | %.2f | %.1f | %.1f |\n", k.group, k.algorithm, k.level, a.OriginalBytes, a.CompressedBytes, ratio, mib/a.EncodeSeconds, mib/a.DecodeSeconds, float64(a.EncodePeakRSS)/(1<<20), float64(a.DecodePeakRSS)/(1<<20))
	}
	if len(limits) > 0 {
		fmt.Fprint(&b, "\n## Matched compression-time ceilings\n\nBest measured conventional level per group within the aggregate Padat balanced encoding time.\n\n")
		fmt.Fprintln(&b, "| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |")
		fmt.Fprintln(&b, "|---|---:|---:|---|---:|---:|")
		groups := make([]string, 0, len(limits))
		for group := range limits {
			groups = append(groups, group)
		}
		slices.Sort(groups)
		for _, group := range groups {
			budget := limits[group]
			a := values[key{group, "padat", "balanced"}]
			var best key
			for _, k := range keys {
				v := values[k]
				if k.group == group && k.algorithm != "padat" && k.algorithm != "ablation" && k.algorithm != "entropy" && v.EncodeSeconds <= budget &&
					(best.algorithm == "" || v.CompressedBytes < values[best].CompressedBytes) {
					best = k
				}
			}
			if best.algorithm == "" {
				fmt.Fprintf(&b, "| %s | %.4f | %d | — | — | — |\n", group, budget, a.CompressedBytes)
				continue
			}
			v := values[best]
			fmt.Fprintf(&b, "| %s | %.4f | %d | %s %s | %.4f | %d |\n", group, budget, a.CompressedBytes, best.algorithm, best.level, v.EncodeSeconds, v.CompressedBytes)
		}
	}

	fmt.Fprint(&b, "\n## Size, encode time and decode time frontier\n\nA setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.\n\n")
	fmt.Fprintln(&b, "| Group | Codec | Setting | Stored bytes | Encode s | Decode s |")
	fmt.Fprintln(&b, "|---|---|---|---:|---:|---:|")
	for _, k := range keys {
		a := values[k]
		dominated := slices.ContainsFunc(keys, func(other key) bool {
			if other.group != k.group {
				return false
			}
			v := values[other]
			return v.CompressedBytes <= a.CompressedBytes && v.EncodeSeconds <= a.EncodeSeconds && v.DecodeSeconds <= a.DecodeSeconds &&
				(v.CompressedBytes < a.CompressedBytes || v.EncodeSeconds < a.EncodeSeconds || v.DecodeSeconds < a.DecodeSeconds)
		})
		if !dominated {
			fmt.Fprintf(&b, "| %s | %s | %s | %d | %.4f | %.4f |\n", k.group, k.algorithm, k.level, a.CompressedBytes, a.EncodeSeconds, a.DecodeSeconds)
		}
	}
	return b.String()
}
