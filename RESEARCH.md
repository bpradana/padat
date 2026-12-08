# Research direction

The latest measured baseline and active targets are listed in [Benchmarks](BENCHMARKS.md). Research ideas below describe open questions rather than shipping features.

Padat evaluates compression algorithms by measured stored size, encoding and decoding speed, and memory use. The default mode uses LZ parsing and evaluates alternative representations when the input analysis indicates a likely size benefit.

The checked-in log records experiments, positive and negative results, and measured trade-offs. The benchmarks retain synthetic and real-world grouping and report two independently sourced text documents plus two independently sourced C files separately. [Experiment log](EXPERIMENTS.md) · [Benchmark methodology](BENCHMARKS.md)

## Remaining limits

The parser's local edge set and approximate prices miss long-range grammar, optimal entropy choices, and some cross-frame matches. Sampling older history reduces time and loses match coverage. The static context experiment pays for all models and has no demonstrated aggregate advantage in the development ablation. Very high ratios may require richer contexts, joint models for commands and lengths, or longer-range parsing. These choices raise compute and memory costs and need new held-out trials.

Hierarchical grammar search and cross-file dictionaries were deprioritized after the short-window generative baseline. Cyclic block sorting won enough space to justify its cost for some profiles. Predictive planes target numerical data with inexpensive combinations of byte shuffling and differencing. Bit shuffling, larger rolling-context models, and adaptive context mixing need evidence beyond the current predictor and context experiments. Long-context references and code stream modeling are stronger candidates for general-purpose gains than another evolutionary budget increase.

## Priorities from the resource-constrained study

Rolling lookup remains the dominant encode path. Fixed buckets only help if the parser can keep them updated across block boundaries without rebuilding the window. A longer history can improve density, but the window ablation shows how quickly the additional memory traffic erodes throughput. Investigate reuse of the cross-block match index before increasing the default search budget.

The current decoder verifies every frame and the member digest. Dictionary execution and word rANS remain the main targets. An alternative command layout or shared entropy contexts should be measured in an explicitly separate format experiment. The measurements must include model headers, backward-decoder policy, and the effect on streaming memory.

Unseen telemetry, source code, and scientific binary fixtures complement the standard corpora. A predictor change should show gains on an independent dataset and preserve sizes on mixed and incompressible inputs. [Current study](OPTIMIZATION.md)
