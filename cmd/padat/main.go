package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"padat"
	"padat/internal/bench"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: padat <compress|decompress|inspect|verify|benchmark|analyze> [options] <path>")
}

func parse(fs *flag.FlagSet, args []string) (string, error) {
	var flags, paths []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			paths = append(paths, a)
			continue
		}
		flags = append(flags, a)
		name, _, equals := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if option := fs.Lookup(name); option != nil && !equals {
			if b, ok := option.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
				continue
			}
			if i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		}
	}
	if err := fs.Parse(flags); err != nil {
		return "", err
	}
	if len(paths) != 1 || fs.NArg() != 0 {
		fs.Usage()
		return "", fmt.Errorf("%s expects one input path", fs.Name())
	}
	return paths[0], nil
}

func configFlags(fs *flag.FlagSet, c *padat.Config) (strategy, entropy *string) {
	fs.StringVar(&c.Mode, "mode", "", "fast, balanced, high or extreme")
	strategy = fs.String("strategy", "", "adaptive, lz, bwt, planes, raw, entropy, pattern, greedy, beam or evolution")
	entropy = fs.String("entropy", "", "auto, none, huffman, ans or arithmetic")
	fs.IntVar(&c.BlockSize, "block-size", 0, "maximum block size in bytes")
	fs.Func("parser", "LZ parser: greedy, lazy or optimal", func(s string) error { c.Parser = padat.Parser(s); return nil })
	fs.IntVar(&c.WindowSize, "window-size", 0, "maximum dictionary distance in bytes")
	fs.BoolVar(&c.NoHistory, "no-history", false, "disable cross-block dictionary references")
	fs.BoolVar(&c.ClassicLanes, "classic-lanes", false, "default to the original PADT v1 lane features")
	fs.BoolVar(&c.FullSearch, "full-search", false, "disable automatic block screening and early predictor acceptance")
	fs.BoolVar(&c.PackedCommands, "packed-commands", false, "use experimental compact dictionary tokens")
	fs.BoolVar(&c.ProbePredictor, "probe-predictor", false, "compare numerical prediction against sampled dictionary frames")
	fs.BoolVar(&c.AdaptiveDepth, "adaptive-depth", false, "sample whether deeper dictionary chains improve matches")
	fs.BoolVar(&c.ScreenBlocks, "screen-blocks", false, "skip dictionary parsing for strongly incompressible blocks")
	fs.BoolVar(&c.InterleavedEntropy, "interleaved-entropy", false, "use experimental four-state rANS on larger lanes")
	fs.BoolVar(&c.WordEntropy, "word-entropy", false, "use experimental word-renormalized rANS")
	fs.BoolVar(&c.ByteEntropy, "byte-entropy", false, "use byte-renormalized rANS in balanced mode")
	fs.BoolVar(&c.NoRepeatDistance, "no-repeat-distance", false, "ablate recent-distance codes")
	fs.BoolVar(&c.NoTransform, "no-transform", false, "skip block sorting in high and extreme modes")
	fs.IntVar(&c.MatchHashBits, "match-hash-bits", 0, "experimental match hash table width in bits")
	fs.IntVar(&c.MatchKeyBytes, "match-key", 0, "experimental rolling match key width in bytes")
	fs.IntVar(&c.MatchDepth, "match-depth", 0, "maximum dictionary candidates per position")
	fs.IntVar(&c.HistoryStride, "history-stride", 0, "index older history at stride 1, 2, 4 or 8")
	fs.BoolVar(&c.NoPredictor, "no-predictor", false, "skip reversible byte-plane prediction")
	fs.BoolVar(&c.LiteralContext, "literal-context", false, "compare a contextual rANS model for literals")
	fs.BoolVar(&c.FixedBlocks, "fixed-blocks", false, "disable adaptive segmentation")
	fs.IntVar(&c.Population, "population", 0, "population size")
	fs.IntVar(&c.Generations, "generations", 0, "generation limit")
	fs.Float64Var(&c.MutationRate, "mutation", 0, "mutation probability")
	fs.IntVar(&c.Workers, "workers", 0, "maximum parallel workers")
	fs.Int64Var(&c.MemoryBudget, "memory", 0, "encoder memory planning budget in bytes")
	fs.DurationVar(&c.SearchTime, "search-time", 0, "per-block soft search deadline (e.g. 20ms)")
	fs.Uint64Var(&c.Seed, "seed", 0, "deterministic random seed")
	return
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		usage()
		return errors.New("missing command")
	}
	command := args[0]
	if command == "help" || command == "--help" || command == "-h" {
		usage()
		return nil
	}
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	switch command {
	case "benchmark":
		prefix := fs.String("out", "benchmark", "output path prefix for JSON, CSV and Markdown")
		profile := fs.String("matrix", "full", "full, competition, search, entropy, hybrid, dictionary, research, balanced, resource, resource-serial, window-study, frontier, reference-sweep, balanced-tuning, balanced-layout, balanced-variants, balanced-numerical, headroom-zstd, headroom-tuning, headroom-codec, headroom-index, headroom-combined, headroom-segments, headroom-random or headroom-final")
		baseline := fs.String("baseline", "", "compare an existing Padat executable in balanced mode")
		repeat := fs.Int("repeat", 1, "measurement repetitions")
		jobs := fs.Int("jobs", 1, "number of independent benchmark file jobs")
		resume := fs.Bool("resume", false, "checkpoint verified measurements and reuse matching results")
		path, err := parse(fs, args[1:])
		if err != nil {
			return err
		}
		return bench.Run(ctx, path, *prefix, *profile, *baseline, *repeat, *jobs, *resume)
	case "compress", "decompress", "inspect", "verify", "analyze":
	default:
		usage()
		return fmt.Errorf("unknown command %q", command)
	}
	var out, report *string
	var strategy, entropy *string
	var c padat.Config
	var d padat.DecodeOptions
	if command == "compress" || command == "decompress" {
		out = fs.String("o", "-", "output file or - for stdout")
	}
	if command == "compress" {
		strategy, entropy = configFlags(fs, &c)
		report = fs.String("stats", "", "write encoder statistics to a JSON file")
	}
	if command == "decompress" {
		report = fs.String("stats", "", "write decoder allocation telemetry to a JSON file")
	}
	if command == "decompress" || command == "inspect" || command == "verify" {
		fs.Uint64Var(&d.MaxOutput, "max-output", 0, "maximum decoded bytes")
		fs.IntVar(&d.MaxBlock, "max-block", 0, "maximum decoded block bytes")
	}
	path, err := parse(fs, args[1:])
	if err != nil {
		return err
	}
	if report != nil && *report != "" {
		if *report == "-" && *out == "-" {
			return errors.New("--stats and compressed or restored data need separate outputs")
		}
		reportPath, err := filepath.Abs(*report)
		if err != nil {
			return err
		}
		for _, name := range []string{path, *out} {
			other, err := filepath.Abs(name)
			if err != nil {
				return err
			}
			if name != "-" && other == reportPath {
				return errors.New("--stats must use a separate path")
			}
		}
	}
	in := os.Stdin
	if path != "-" {
		in, err = os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
	}
	switch command {
	case "compress":
		c.Strategy, c.Entropy = padat.Strategy(*strategy), padat.Entropy(*entropy)
		var before runtime.MemStats
		if *report != "" {
			runtime.ReadMemStats(&before)
		}
		var stats struct {
			padat.EncodeStats
			Allocations, AllocatedBytes uint64
		}
		err := output(*out, func(w io.Writer) error {
			var err error
			stats.EncodeStats, err = padat.CompressWithStats(ctx, w, in, c)
			return err
		})
		if err != nil || *report == "" {
			return err
		}
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		stats.Allocations = after.Mallocs - before.Mallocs
		stats.AllocatedBytes = after.TotalAlloc - before.TotalAlloc
		return output(*report, func(w io.Writer) error { return json.NewEncoder(w).Encode(stats) })
	case "decompress":
		var before runtime.MemStats
		if *report != "" {
			runtime.ReadMemStats(&before)
		}
		err := output(*out, func(w io.Writer) error { return padat.Decompress(ctx, w, in, d) })
		if err != nil || *report == "" {
			return err
		}
		var after runtime.MemStats
		runtime.ReadMemStats(&after)
		stats := struct{ Allocations, AllocatedBytes uint64 }{after.Mallocs - before.Mallocs, after.TotalAlloc - before.TotalAlloc}
		return output(*report, func(w io.Writer) error { return json.NewEncoder(w).Encode(stats) })
	case "verify":
		if err := padat.Decompress(ctx, io.Discard, in, d); err != nil {
			return err
		}
		_, err := fmt.Fprintln(os.Stdout, "verified")
		return err
	case "inspect":
		s, err := padat.Inspect(ctx, in, d)
		if err != nil {
			return err
		}
		return printJSON(s)
	case "analyze":
		a, err := padat.Analyze(ctx, in)
		if err != nil {
			return err
		}
		return printJSON(a)
	}
	return nil
}

func printJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

// Named outputs are published atomically after successful processing.
func output(path string, write func(io.Writer) error) error {
	if path == "-" {
		return write(os.Stdout)
	}
	target, err := os.CreateTemp(filepath.Dir(path), ".padat-*")
	if err != nil {
		return err
	}
	defer os.Remove(target.Name())
	err = write(target)
	closeErr := target.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(target.Name(), path)
}
