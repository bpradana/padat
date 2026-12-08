# Research direction

The latest measured baseline and active targets are listed in [Benchmarks](BENCHMARKS.md). Research ideas below describe open questions rather than shipping features.

Padat evaluates compression algorithms by measured stored size, encoding and decoding speed, and memory use. The predecessor research is preserved as historical EVC v1 evidence. That study found a small gain for evolutionary search over deterministic greedy search and no advantage over beam search in the entropy-matched comparisons. The Padat default therefore uses LZ parsing and lets alternative representations compete when their analysis suggests a payoff. [Historical study](results/evc-v1/report.md)

The checked-in log records experiments, positive and negative results, and measured trade-offs. The benchmarks retain synthetic and real-world grouping and report two independently sourced text documents plus two independently sourced C files separately. [Experiment log](EXPERIMENTS.md) · [Benchmark methodology](BENCHMARKS.md)

## Remaining limits

The parser's local edge set and approximate prices miss long-range grammar, optimal entropy choices, and some cross-frame matches. Sampling older history reduces time and loses match coverage. The static context experiment pays for all models and has no demonstrated aggregate advantage in the development ablation. Very high ratios may require richer contexts, joint models for commands and lengths, or longer-range parsing. These choices raise compute and memory costs and need new held-out trials.

Hierarchical grammar search and cross-file dictionaries were deprioritized after the short-window generative baseline. Cyclic block sorting won enough space to justify its cost for some profiles. Predictive planes target numerical data with inexpensive combinations of byte shuffling and differencing. Bit shuffling, larger rolling-context models, and adaptive context mixing need evidence beyond the current predictor and context experiments. Long-context references and code stream modeling are stronger candidates for general-purpose gains than another evolutionary budget increase.
