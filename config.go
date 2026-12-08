package padat

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"
)

const (
	MaxBlockSize  = 1 << 20
	minBlockSize  = 4 << 10
	defaultMemory = 128 << 20
	defaultOutput = uint64(64) << 30
	// Includes graph edges, parents, entropy scratch and live genomes.
	blockMemoryFactor = 48
	workerMemory      = 2 << 20
)

var (
	ErrFormat    = errors.New("padat: invalid format")
	ErrIntegrity = errors.New("padat: checksum mismatch")
	ErrLimit     = errors.New("padat: resource limit")
	ErrConfig    = errors.New("padat: invalid configuration")
)

type Strategy string

const (
	Adaptive    Strategy = "adaptive"
	Dictionary  Strategy = "lz"
	BlockSort   Strategy = "bwt"
	Prediction  Strategy = "planes"
	Raw         Strategy = "raw"
	EntropyOnly Strategy = "entropy"
	Pattern     Strategy = "pattern"
	Greedy      Strategy = "greedy"
	Beam        Strategy = "beam"
	Evolution   Strategy = "evolution"
)

type Parser string

const (
	GreedyParser  Parser = "greedy"
	LazyParser    Parser = "lazy"
	OptimalParser Parser = "optimal"
)

type Entropy string

const (
	EntropyAuto       Entropy = "auto"
	EntropyNone       Entropy = "none"
	EntropyHuffman    Entropy = "huffman"
	EntropyANS        Entropy = "ans"
	EntropyArithmetic Entropy = "arithmetic"
)

// Config controls compression. A zero Config selects balanced defaults.
// A zero tunable selects the preset value. Use EntropyNone to disable entropy.
type Config struct {
	Mode               string
	Strategy           Strategy
	Entropy            Entropy
	BlockSize          int
	FixedBlocks        bool
	Population         int
	Generations        int
	MutationRate       float64
	Workers            int
	MemoryBudget       int64
	SearchTime         time.Duration // Per block. Zero uses only deterministic work limits.
	Seed               uint64
	Parser             Parser
	WindowSize         int
	NoHistory          bool
	NoRepeatDistance   bool
	InterleavedEntropy bool
	WordEntropy        bool
	ByteEntropy        bool // Use byte-renormalized lanes in balanced mode.
	PackedCommands     bool
	ClassicLanes       bool // Keep the original PADT v1 lane features.
	FullSearch         bool // Disable automatic block screening and early predictor acceptance.
	ScreenBlocks       bool
	AdaptiveDepth      bool
	ProbePredictor     bool
	NoTransform        bool
	LiteralContext     bool
	NoPredictor        bool
	HistoryStride      int
	MatchDepth         int
	MatchKeyBytes      int
	MatchHashBits      int
	rollingHistory     bool
	adaptiveHash       bool
}

func (c Config) normalized() (Config, error) {
	if c.Mode == "" {
		c.Mode = "balanced"
	}
	presets := map[string]struct {
		pop, generations int
		mutation         float64
	}{
		"fast": {4, 2, .25}, "balanced": {10, 10, .35},
		"high": {18, 26, .40}, "extreme": {32, 72, .45},
	}
	p, ok := presets[c.Mode]
	if !ok {
		return c, fmt.Errorf("%w: mode %q", ErrConfig, c.Mode)
	}
	if c.Strategy == "" {
		c.Strategy = Adaptive
	}
	switch c.Strategy {
	case Adaptive, Dictionary, BlockSort, Prediction, Raw, EntropyOnly, Pattern, Greedy, Beam, Evolution:
	default:
		return c, fmt.Errorf("%w: strategy %q", ErrConfig, c.Strategy)
	}
	if c.Entropy == "" {
		c.Entropy = EntropyAuto
	}
	switch c.Entropy {
	case EntropyAuto, EntropyNone, EntropyHuffman, EntropyANS, EntropyArithmetic:
	default:
		return c, fmt.Errorf("%w: entropy %q", ErrConfig, c.Entropy)
	}
	sizes := map[string]int{"fast": 128 << 10, "balanced": 256 << 10, "high": 512 << 10, "extreme": 1 << 20}
	windows := map[string]int{"fast": 128 << 10, "balanced": 512 << 10, "high": 1 << 20, "extreme": 1 << 20}
	if c.BlockSize == 0 {
		c.BlockSize = 64 << 10
		if c.usesDictionary() || c.Strategy == BlockSort || c.Strategy == Prediction {
			c.BlockSize = sizes[c.Mode]
		}
	}
	if c.WindowSize == 0 {
		c.WindowSize = windows[c.Mode]
	}
	if c.HistoryStride == 0 {
		c.rollingHistory = c.Mode == "balanced" && c.usesDictionary() && !c.NoHistory && c.SearchTime == 0
		c.HistoryStride = 1
		switch c.Mode {
		case "fast":
			c.HistoryStride = 4
		case "balanced":
			c.HistoryStride = 2
		}
	}
	switch c.HistoryStride {
	case 1, 2, 4, 8:
	default:
		return c, fmt.Errorf("%w: history stride must be 1, 2, 4 or 8", ErrConfig)
	}
	if c.Parser == "" {
		c.Parser = LazyParser
		if c.Mode == "fast" {
			c.Parser = GreedyParser
		}
		if c.Mode == "extreme" {
			c.Parser = OptimalParser
		}
	}
	switch c.Parser {
	case GreedyParser, LazyParser, OptimalParser:
	default:
		return c, fmt.Errorf("%w: parser %q", ErrConfig, c.Parser)
	}
	if c.Population == 0 {
		c.Population = p.pop
	}
	if c.Generations == 0 {
		c.Generations = p.generations
	}
	if c.MutationRate == 0 {
		c.MutationRate = p.mutation
	}
	if c.Workers == 0 {
		c.Workers = min(4, runtime.GOMAXPROCS(0))
	}
	if c.MemoryBudget == 0 {
		c.MemoryBudget = defaultMemory
	}
	if c.BlockSize < minBlockSize || c.BlockSize > MaxBlockSize || c.WindowSize < 4 || c.WindowSize > MaxWindowSize || c.Population < 2 || c.Population > 64 ||
		c.MatchHashBits != 0 && (c.MatchHashBits < 17 || c.MatchHashBits > 20) || c.MatchKeyBytes != 0 && (c.MatchKeyBytes < 4 || c.MatchKeyBytes > 6) || c.MatchDepth < 0 || c.MatchDepth > 64 || c.Generations < 1 || c.Generations > 256 || math.IsNaN(c.MutationRate) || c.MutationRate < 0 || c.MutationRate > 1 ||
		c.Workers < 1 || c.Workers > 128 || c.SearchTime < 0 {
		return c, fmt.Errorf("%w: compression option outside supported range", ErrConfig)
	}
	if c.Parser == OptimalParser {
		c.rollingHistory = false
	}
	if c.Mode == "balanced" && c.usesDictionary() {
		if !c.ClassicLanes {
			c.PackedCommands, c.InterleavedEntropy = true, true
			if !c.ByteEntropy && (c.Entropy == EntropyANS || c.Entropy == EntropyAuto) {
				c.WordEntropy = true
			}
			if c.rollingHistory && c.MatchKeyBytes == 0 {
				c.MatchKeyBytes = 5
			}
		}
		if !c.FullSearch && c.Strategy == Adaptive {
			c.ScreenBlocks, c.ProbePredictor = true, true
		}
	}

	if c.WordEntropy && (c.ClassicLanes || c.ByteEntropy) {
		return c, fmt.Errorf("%w: word entropy conflicts with byte entropy or classic lanes", ErrConfig)
	}

	// Scratch grows with block size and population. Reduce concurrency first.
	perWorker := int64(workerMemory + (blockMemoryFactor+c.Population*2)*c.BlockSize)
	if c.usesDictionary() {
		perWorker = int64(workerMemory + 38*c.BlockSize + 8*c.WindowSize)
		if c.rollingHistory && !c.ClassicLanes && c.MatchHashBits == 0 {
			const largerTable = 19
			if c.MemoryBudget >= perWorker+int64(4*((1<<largerTable)-(1<<17))) {
				c.MatchHashBits = largerTable
				c.adaptiveHash = c.ScreenBlocks
			}
		}
		if c.MatchHashBits > 17 {
			perWorker += int64(4 * ((1 << c.MatchHashBits) - (1 << 17)))
		}
		if (c.Mode == "extreme" || c.Mode == "high") && c.Strategy == Adaptive && !c.NoTransform {
			perWorker += int64(20 * c.BlockSize)
		}
	}
	workers := c.MemoryBudget / perWorker
	if workers < 1 {
		return c, fmt.Errorf("%w: budget requires at least %d bytes", ErrConfig, perWorker)
	}
	if workers < int64(c.Workers) {
		c.Workers = int(workers)
	}
	return c, nil
}

func (c Config) usesDictionary() bool { return c.Strategy == Adaptive || c.Strategy == Dictionary }

func (c Config) matchOptions(deadline time.Time) parseOptions {
	opts := parseOptions{parser: c.Parser, window: c.WindowSize, deadline: deadline, maxLength: c.BlockSize, hashBits: 17, depth: 8, historyStride: c.HistoryStride}
	switch c.Mode {
	case "fast":
		opts.hashBits, opts.depth = 15, 1
	case "high":
		opts.hashBits, opts.depth = 18, 20
	case "extreme":
		opts.hashBits, opts.depth = 19, 48
	}
	if c.MatchHashBits != 0 {
		opts.hashBits = c.MatchHashBits
	}
	if c.MatchDepth != 0 {
		opts.depth = c.MatchDepth
	}
	if opts.parser == OptimalParser {
		opts.maxLength = 512
	}
	return opts
}

// DecodeOptions bounds streamed output. Zero fields use the defaults.
type DecodeOptions struct {
	MaxOutput uint64
	MaxBlock  int
}

func (o DecodeOptions) normalized() (DecodeOptions, error) {
	if o.MaxOutput == 0 {
		o.MaxOutput = defaultOutput
	}
	if o.MaxBlock == 0 {
		o.MaxBlock = MaxBlockSize
	}
	if o.MaxBlock < 1 || o.MaxBlock > MaxBlockSize {
		return o, fmt.Errorf("%w: invalid decode block limit", ErrConfig)
	}
	return o, nil
}
