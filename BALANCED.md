# Balanced-mode optimization

> Historical development measurements. Reproduction commands in this file apply to the original build and format. See [Redesign](REDESIGN.md) for the current codec.

This is the previous balanced-mode study. See [Benchmarks](BENCHMARKS.md) for the current results and [Headroom study](HEADROOM.md) for the follow-up experiments.

The first PADT v1 release is the frozen baseline. Its published Silesia result was 30.95% stored, 21.51 MiB/s encoding, 106.53 MiB/s decoding, and 21.4 MiB peak encoding RSS. This study reruns the same executable beside the optimized build because process timing varies across runs. [Original benchmark](results/padt-v1/competition.md) · [Frozen baseline source](results/balanced/baseline-source.tar.gz)

## Results

| Silesia balanced | Stored ratio | Encode MiB/s | Decode MiB/s | Peak encode RSS |
|---|---:|---:|---:|---:|
| Previously published baseline | 30.95% | 21.51 | 106.53 | 21.4 MiB |
| Frozen baseline, isolated rerun | 30.95% | 24.72 | 116.39 | 20.9 MiB |
| Optimized, isolated rerun | **29.88%** | **32.96** | **199.51** | **19.1 MiB** |
| Research target | Below 27% | Above 50 | Above 300 | Below 24 MiB |

The optimized archive saved 2,260,047 bytes on Silesia. The isolated pair measured 33% higher encoding throughput and 71% higher decoding throughput. Peak encode RSS reached the research target. The other three corpus-wide targets remain open. The 51-file paired run verified 306 round trips. The focused Silesia rerun verified 72 more, and the 28-setting reference sweep verified 336. The full run overlapped correctness work on other cores and recorded lower timings for both binaries. The isolated run supplies the headline timings and per-file comparison.

Padat is on the measured size, encode-time, and decode-time frontier for `mr` and `x-ray`. It also remains on the frontier for `mozilla`, `nci`, and `webster` when peak encode RSS is included. On `nci`, it stored 8.75% at 74.6 MiB/s encoding and 354.1 MiB/s decoding. On `x-ray`, Padat decoded at 175.1 MiB/s and encoded at 56.8 MiB/s. bzip2 level 3 stored a smaller 48.96% and ran at 15.7 and 32.4 MiB/s respectively.

Zstandard 6 stored 28.95% of Silesia at 63.05 MiB/s encoding and 522.85 MiB/s decoding, with 42.2 MiB peak encode RSS. Its constrained level 9 stored 30.55% at 43.70 and 248.44 MiB/s, with 9.5 MiB RSS. Constrained Brotli level 6 stored 29.37% at 31.84 and 205.76 MiB/s, with 8.6 MiB RSS. Reference timing samples are directional for close comparisons.

On the two large structured fixtures, total stored bytes fell from 5,798 to 5,735, with encoding improving from 225.40 to 240.34 MiB/s. The 393,216-byte cryptographic-random fixture remained at 393,291 stored bytes. The benchmarks retain the timing variations on short inputs and the small miscellaneous-real group.

[Isolated Silesia CSV](results/balanced/isolated-silesia.csv) · [Isolated Silesia JSON](results/balanced/isolated-silesia.json) · [Full paired report](results/balanced/final.md) · [Reference sweep](results/balanced/reference-sweep.md) · [Per-file report](results/balanced/per-file.md) · [Per-file CSV](results/balanced/per-file.csv) · [Structured results](results/balanced/structured.md)

## Profiling and decisions

The focused profile input concatenates Silesia `dickens`, `mr`, `sao`, and `xml`. Encode and decode profiles are separate. The decoder reads an existing archive so encoder setup cannot enter its CPU samples.

- In the baseline encoder, match parsing accounted for 62.5% of CPU samples cumulatively, and rANS encoding for 19.9%. The balanced encoder now reuses a bounded rolling link index across blocks. Fingerprints filter hash collisions before comparing candidate bytes. The single-worker path slides history inside its input slot, and the entropy writer retains reusable renormalization storage.
- In the baseline decoder, rANS accounted for 47.1% of CPU samples cumulatively. Memory copying took 10.0% flat, and bytes, lengths, and offset-bit reads were visible in the profile. The decoder now reuses bounded buffers, avoids shifting the history window, and uses packed ANS transitions, fixed-size short copies, and a checked bit reservoir. Four-state rANS exposes independent state updates. The compiler bounds-check report is available alongside the profiles. Go's word loads, copies, and checksum acceleration provide the hardware-assisted operations in these paths.
- Compact tokens cut stored bytes from 38,423,311 to 37,217,162 on the four-file layout subset. Four-state rANS raised its decoding throughput from 155.36 to 177.09 MiB/s at a cost of 13,664 bytes. Adaptive depth and a smaller window remain configurable speed and memory trade-offs. The 512 KiB window and ordinary depth gave the better size and decode results for the full Silesia variants.
- A full-block predictor can now win early after trials on two 4 KiB dictionary samples. On the four-file numerical subset this raised encoding from 24.88 to 39.49 MiB/s and slightly reduced size. A broader preliminary predictor gate had no aggregate benefit and was replaced by the sampled comparison. The raw screen uses a full-block entropy check and sampled matches. Exact generators bypass link construction, and later dictionary blocks catch up on relevant history.
- Three-byte match indexing reduced throughput and produced a slightly larger archive on the four-file ratio subset. Coding offset bits saved only 537 bytes out of 10,520,989. Both experiments were removed. Smaller hash tables at 15 and 16 bits worsened size and encoding time on the pinned paired sample, so the retained index uses 17 bits. The five-byte reservoir and recent-offset update improved decoding on the same archive without changing its serialized bytes.

[Baseline encode profile](results/balanced/baseline-encode.txt) · [Baseline isolated decode profile](results/balanced/baseline-isolated.txt) · [Focused encode profile](results/balanced/final-EncodeCorpus.txt) · [Focused decode profile](results/balanced/final-DecodeArchive.txt) · [Bounds checks](results/balanced/bounds-checks.txt)

[Matcher tuning](results/balanced/tuning.md) · [Layout ablation](results/balanced/layout.md) · [Rejected ratio experiments](results/balanced/ratio.md) · [Numerical screening](results/balanced/numerical.md) · [Full variants](results/balanced/variants.md) · [Hash and bit-reservoir timing](results/balanced/hash-and-decoder-experiment.txt)

## Reproduce

Use Go 1.25.5 and the reference binaries named in the original benchmark report. The paired measurements used a single Go worker and a pinned CPU. The selected CPU numbers below assume the host allows those cores.

```sh
mise run build
scripts/prepare-datasets.sh datasets

old_src=$(mktemp -d)
tar -xzf results/balanced/baseline-source.tar.gz -C "$old_src"
(cd "$old_src" && go build -buildvcs=false -trimpath -o /tmp/padat-balanced-baseline ./cmd/padat)

stage=$(mktemp -d)
for group in silesia canterbury synthetic independent real-world; do
  cp -a "datasets/$group" "$stage/$group"
done
GOMAXPROCS=1 taskset -c 2 bin/padat benchmark "$stage" --matrix balanced \
  --baseline /tmp/padat-balanced-baseline --repeat 3 --out results/balanced/reproduced --resume

reference=$(mktemp -d)
cp -a datasets/silesia "$reference/silesia"
GOMAXPROCS=1 taskset -c 1 bin/padat benchmark "$reference" --matrix reference-sweep \
  --out results/balanced/reference-reproduced --resume
python3 scripts/compare-balanced.py results/balanced/reproduced.json \
  results/balanced/reference-reproduced.json results/balanced/per-file-reproduced
```

The sweep tests Zstandard 1/3/6/9/12/15, LZ4 1/3/6/9/12, Brotli 1/3/5/7/9, bzip2 1/3/6/9, and XZ 0/2/4/6. Additional settings use a 128 KiB Zstandard window with reduced hash and chain tables and a decoder limit, independent 64 KiB LZ4 blocks, a 128 KiB Brotli window, and a 16 MiB XZ limit which selected a 1 MiB dictionary. bzip2 level 1 uses a 100 KiB block. Window and algorithm memory settings are distinct from the measured process RSS. The reference sweep uses one sample per file and level. The paired native report uses three, and compared restored bytes and SHA-256 on every run.

To reproduce the isolated pair, use the Silesia-only staging directory with the paired benchmark command and no concurrent profiling or test jobs.

For local profiles, concatenate the four named input files into `sample.bin`, compress it once, and point the benchmarks at the input and archive.

```sh
bin/padat compress sample.bin --workers 1 -o sample.bin.pdt
PADAT_PROFILE_INPUT=sample.bin PADAT_PROFILE_ARCHIVE=sample.bin.pdt GOMAXPROCS=1 \
  go test -run '^$' -bench '^Benchmark(EncodeCorpus|DecodeArchive)$' -benchmem -count 3
```
