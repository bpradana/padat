# Progress tracker

See the [benchmark index](BENCHMARKS.md) for current measurements and [Research](RESEARCH.md) for open questions.

- [x] Freeze EVC v1 source and capture a repeated pre-change baseline.
- [x] Rename public surfaces to Padat and verify legacy archives.
- [x] Build adaptive dictionary matching, history, parsing, and entropy lanes.
- [x] Compare block sorting, prediction, generative programs, and contextual rANS.
- [x] Profile LZ and reduce pattern and lane allocation costs.
- [x] Add independently sourced held-out data and ZPAQ reference measurements.
- [x] Run correctness, race, malformed input, memory-bound, concurrency, and fuzz tests.
- [x] Complete the isolated competition matrix and summarize Pareto results.

## Balanced optimization

- [x] Freeze the first PADT v1 baseline and separately profile encoding and decoding.
- [x] Measure rolling matching, buffered decoding, and compact entropy layouts.
- [x] Verify and remove unproductive short-match and offset-lane experiments.
- [x] Add the wider reference sweep with memory-constrained configurations.
- [x] Publish the final balanced timings and per-file comparisons.
- [x] Complete final format, losslessness, and compatibility verification.

## Balanced memory-headroom study

- [x] Freeze the 29.88% PADT v1 baseline and profile encode and decode separately.
- [x] Measure dictionary windows, hash widths, parsing, entropy models, and segmentation.
- [x] Check word rANS, offset reads, packed lane consumption, and frame buffer reuse.
- [x] Sweep Zstandard levels and add comparisons using both encode and decode RSS.
- [x] Record isolated final measurements, held-out results, and compatibility checks.
