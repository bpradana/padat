# Research direction

Padat measures compression as a trade-off among serialized size, elapsed time, and peak memory. [Benchmarks](BENCHMARKS.md) identifies the open targets, and [Redesign](REDESIGN.md) records architecture trials and the control used in each comparison.

## Current limits

- Match lookup still drives encoder time. Persistent buckets remove dependent chain traversals and can discard useful older positions on collisions. Consider a two-level coarse index for high-value phrases or adapt insertion density using match coverage and estimated wire price before increasing default memory.
- The current cheap lazy parse seeks a longer match at the next position. It can miss a sequence of shorter matches with cheaper repeat distances. A bounded, price-aware parse would need to recover enough size to pay for a larger candidate set and state.
- The dictionary executor, rANS refills, and SHA-256 dominate decoding. Grouped fixed commands and new entropy engines need to beat the complete serialized representation. Any integrity experiment should report equivalent-integrity runs independently.
- Long-range context mixing and hierarchical grammar can improve modeling at a substantial CPU or memory cost. A bounded phrase cache or clustered literal model with shared descriptions is a smaller experiment. Include model headers and invalid-input handling in each evaluation.
- Numerical planes compress some floating-point data well. Validate any new lossless transform on independently sampled scientific arrays and mixed workloads. Preserve arbitrary bit patterns, including NaN payloads.

Historical measurements and earlier rejected alternatives remain available in [Optimization](OPTIMIZATION.md), [Headroom](HEADROOM.md), and [Experiments](EXPERIMENTS.md).
