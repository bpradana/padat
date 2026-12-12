# Progress tracker

See the [benchmark index](BENCHMARKS.md) for current measurements and [Research](RESEARCH.md) for open questions.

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

## Resource-constrained optimization

- [x] Freeze the published balanced revision and isolate encoder and decoder profiles.
- [x] Compare insertion and parsing strategies, decoder fast paths, and entropy buffer reuse.
- [x] Measure constrained Zstandard, a separate pure-Go Zstandard reference, and other codecs.
- [x] Verify exact output, bounded long-stream memory, and worker scaling on independent input.
- [ ] Reach the Silesia density and throughput targets in one balanced configuration.

## PADT version 2 redesign

- [x] Freeze and reproduce the previous implementation.
- [x] Profile encoding and decoding before architectural changes.
- [x] Compare persistent match indexes, grouped commands, alternative entropy layouts, and model precision.
- [x] Document the wire format and remove superseded dictionary handling.
- [x] Verify framing, history, entropy descriptors, raw screening, and exact round trips.
- [x] Run paired isolated matrices, independent evaluation, and a verified 2 GiB stream.
- [ ] Reach the Silesia density, encoding, and decoding targets simultaneously.
- [ ] Measure native ARM64 and hardware cache and branch behavior on a host with those counters.
- [ ] Evaluate bounded price-aware parsing and shared literal model descriptions on new independent corpora.

## PADT version 3 density study

- [x] Freeze the scalar Go 1.27.4 control and measure its dictionary lanes.
- [x] Compare expanded match discovery, priced parsing, and a block-sort oracle.
- [x] Implement clustered literal contexts and induced suffix sorting.
- [x] Compare recent-offset residuals, phrase-position references, and reversible numerical transforms followed by dictionary compression.
- [x] Verify the final codec and measure 2 GiB streaming and 1–8 requested workers.
- [ ] Reach the balanced density and throughput targets simultaneously.
- [ ] Reduce suffix inversion's random access cost and evaluate independent frame groups.

## Numerical SIMD and exact word sequences

- [x] Add and verify bounded exact 32-bit and 64-bit word-sequence programs.
- [x] Measure portable and AVX2 plane reconstruction and word-sequence kernels.
- [x] Compare AVX2 long-match extension and retain the scalar match finder.
- [ ] Measure the SIMD kernels on additional native AMD64 systems.
