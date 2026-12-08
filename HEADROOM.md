# Balanced mode memory-headroom study

> Historical development measurements. Reproduction commands in this file apply to the original build and format. See [Redesign](REDESIGN.md) for the current codec.

The frozen PADT v1 baseline stored 63,329,003 of 211,938,580 Silesia bytes (29.88%). The previous isolated run measured 32.96 MiB/s encoding, 199.51 MiB/s decoding, 19.1 MiB peak encode RSS, and 9.0 MiB peak decode RSS. This study keeps the same input fingerprints, one encoder worker, and targets below 27% stored, above 50 MiB/s encoding, above 300 MiB/s decoding, and below 24 MiB peak encode RSS. [Frozen results](results/balanced/isolated-silesia.md)

## Final measurements

| Silesia balanced, one worker | Stored | Encode MiB/s | Decode MiB/s | Peak encode RSS | Peak decode RSS |
|---|---:|---:|---:|---:|---:|
| Frozen verified reference | 29.88% | 32.96 | 199.51 | 19.1 MiB | 9.0 MiB |
| Frozen build, paired rerun | 29.88% | 32.40 | 174.09 | 18.9 MiB | 9.6 MiB |
| Current build | 29.61% | 32.85 | 220.11 | 22.0 MiB | 9.6 MiB |

The current build stores **582,050 fewer bytes** and decodes **26.4% faster** than the paired frozen build. Encoding changed by 1.4% in the paired run. The peak encoding RSS meets the 24 MiB target. The density and throughput targets remain open at the corpus level. The difference in frozen-build decode speeds across dates shows why the paired timings matter. [Paired Silesia run](results/headroom/final-silesia.md)

The measured Zstandard level 5 archive was 105,561 bytes larger and used 42.4 MiB peak encode RSS, while encoding at 74.41 MiB/s and decoding at 475.23 MiB/s. The 1 MiB-window level 8 archive was 190,938 bytes smaller and used 24.5 MiB peak encode RSS, at 47.61 MiB/s encoding and 552.65 MiB/s decoding. Padat is on the measured aggregate frontier with both RSS dimensions included. The constrained Zstandard level 8 setting dominates it on stored bytes, encode time, and decode time. [Per-file comparisons and corpus frontiers](results/headroom/per-file.md)

- The five-byte index improved `dickens` from 36.21% to 34.48% and `webster` from 27.97% to 27.09%. The Mozilla distribution tar and Ooffice executable regressed by 0.54 and 0.68 percentage points, respectively. Both primarily use dictionary frames. The wider key favors longer repetitions at the expense of some shorter matches.
- The `sao` star catalog has 7.53 bits/byte of order-zero entropy and was the slowest Silesia input to encode, at 12.3 MiB/s. All 28 frames used the dictionary. Its 73.70% ratio and Zstandard's faster encode and decode indicate the remaining cost on relatively weak matches. Entropy is descriptive here, since byte histograms alone do not measure repetition.
- Predictive byte planes give Padat its strongest size results relative to the tested Zstandard levels on the medical images `mr` and `x-ray`. Both files are on the size and time frontier among the measured Zstandard configurations and Padat. The older multi-codec study includes denser, slower conventional settings on these two files. [Archive traits](results/headroom/silesia-traits.json) · [Earlier reference sweep](results/balanced/per-file.md)

Independently sourced text and code improved from 24.88% to 24.30% stored, and Canterbury improved from 23.21% to 22.77%. The small real-world group regressed from 38.94% to 39.47%, led by the gzip executable, and its encode speed declined. Exact generator fixtures for repeated bytes, arithmetic sequences, strides, and sparse corrections retained their archive sizes. Cryptographically random and encrypted fixtures retained their raw fallback sizes. On the separate 12 MiB pseudo-random input, the adaptive table encoded at 129.09 MiB/s versus 56.23 MiB/s with a forced wider table, with both archives occupying 12,584,011 bytes. [Held-out results](results/headroom/final-heldout.md) · [Index adaptation results](results/headroom/final-random.md)


## Profiling and experiments

Separate CPU profiles used a concatenation of Silesia `dickens`, `mr`, `sao`, and `xml`. Match lookup accounted for 52.1% of encoder CPU including callees, rolling index construction for 9.1%, and four-state rANS encoding for 9.6%. Decoder hotspots included the dictionary executor (21.1% self time), four-state rANS (32.2% including refills), SHA-256 (15.5%), bit-lane reads (7.6%), and copying (9.9% self time). Encode allocation profiles showed large transient lane and frame buffers. [Encoder profile](results/headroom/baseline-EncodeCorpus.txt) · [Decoder profile](results/headroom/baseline-DecodeArchive.txt)

In the final profiles, match lookup accounted for 42.3% of encoder CPU and index insertion for 21.2%. The combined costs explain why the corpus encode throughput changed little. The dictionary executor remained the largest decoder hotspot. Compiler diagnostics still show checks in the offset tail and match lookup. The optimized bulk reads use ordinary Go little-endian loads and retain checked tails. [Final encoder profile](results/headroom/final-EncodeCorpus.txt) · [Final decoder profile](results/headroom/final-DecodeArchive.txt) · [Bounds-check diagnostics](results/headroom/bounds-checks.txt)

| Experiment | Result and decision |
|---|---|
| Dictionary windows | The four-file 768 KiB window saved 12,876 bytes and the 1 MiB window saved 24,452 bytes. The 1 MiB window forces the rolling link ring up to the next power of two and exceeded 28 MiB peak encode RSS in both runs. On all Silesia files, 768 KiB with the selected codec improved storage from 29.61% to 29.46% with slower encoding and higher RSS. Kept 512 KiB for balanced. |
| Hash width | The 19-bit table reduced collisions and was about 10% faster than the control in the four-file trial. The 20-bit table reached 25.6 MiB peak encode RSS for nearly identical throughput and only 2,269 fewer bytes than the 19-bit table. Balanced can use 19 bits when its configured budget fits one worker with that table. A near-uniform first indexed block selects 17 bits to reduce table traffic. |
| Match key width | A five-byte key improved density from 39.48% to 38.71% on the four-file trial. A six-byte key lost most of that gain (39.29%) and encoded more slowly. Five-byte keys were selected together with the larger table. |
| Parsing | Greedy and depth five spent less time searching with larger archives. Optimal parsing reached 38.97% on the four-file sample against 39.48% for lazy parsing, at less than a third of the encoding throughput. Depth 12 with the new codec reached 29.41% on Silesia and encoded more slowly than depth eight. Pricing recent distances saved 15,976 bytes on the four-file trial and slowed encoding by 17%, so the trial was removed. |
| Context and entropy coding | The explicit high-nibble literal-context model chose the same bytes as static rANS on all four sample files after charging its models. Huffman-only DEFLATE stored 40.48%. Word rANS stored essentially the same bytes as byte rANS and decoded 15% faster in the paired four-file ablation. |
| Decoder paths | A checked 32-bit load replaced the distance-bit reservoir on the bulk path. Consuming literal and distance lanes directly through checked slices improved the four-file decode ablation while preserving the archive. Word refill uses portable Go loads. No custom SIMD path was introduced. |
| Reuse and segmentation | Reusing compressed frame scratch preserves archive bytes and reduced mixed-profile encoding allocations from about 91.9 MB to 66.8 MB per operation. The race detector exposed a lifetime error in early scratch reuse. Scratch now belongs to each in-flight block slot until the ordered write finishes. The 128 KiB blocks lost density and decoding speed on the sample. A 384 KiB cap saved 11,687 bytes and reached 23.1 MiB RSS on the smaller trial, leaving little margin for larger inputs. Kept the existing 256 KiB adaptive block cap. |

The exploratory trials used a single job per command and two or three repetitions, with some trials on different cores at the same time. Use comparisons within each report for timing. The final pinned run is the basis for headline throughput. [Window, parser and context](results/headroom/tuning.md) · [Entropy and key width](results/headroom/codec-tuning.md) · [Index and bit reader](results/headroom/index-tuning.md) · [Segmentation](results/headroom/segments.md) · [Full-corpus combination](results/headroom/combined-silesia.md) · [Buffer reuse](results/headroom/reuse-ablation.md) · [Direct lane reads](results/headroom/decode-slices.md)

Further rolling-index trials cached the comparison byte, shortened lookahead chains, and loaded two hash heads before storing either. The exact-probe trial was only 2.3% faster with unchanged bytes on the subset. The shorter lookahead added 5,707 bytes for a 1.3% speedup, and paired index insertion slowed encoding by 5.1%. None was promoted. The profiles showed index insertion was more expensive after widening the table, so a separate trial chose 17 bits on a near-uniform prefix of the first indexed block. Its full-corpus ablation produced identical Silesia archive sizes and the random workload encoded faster. A random prefix followed by SQLite source grew by 4,647 bytes, illustrating the trade-off of choosing one table width per stream. [Exact probe](results/headroom/rolling-exact.md) · [Shorter lookahead](results/headroom/rolling-short-lazy.md) · [Paired index](results/headroom/rolling-pair-index.md) · [Table selection on Silesia](results/headroom/adaptive-index-silesia.md) · [Random workload](results/headroom/adaptive-index.md)

## Verification

Unit tests, vet, the race detector, and all six fuzz targets passed on the final revision. Compatibility tests verified older PADT members and current archives emitted with `--byte-entropy` and `--classic-lanes` using the frozen decoder. Linux 386 and arm64 tests exercised the new word lane and match table selector under QEMU. The CLI produced byte-identical archives on those targets and amd64 for the repeated random fixture. [Verification logs](results/headroom/verification.txt)

## Reproduce

Go 1.25.5 and Zstandard CLI 1.5.7 were used on Linux amd64. The final comparisons ran serially on a pinned Intel Xeon Platinum 8573C core. Each file and setting ran three times. Per-row wall times are medians, CPU time is averaged, and RSS is the maximum across runs. Corpus throughput divides total original bytes by the sum of per-file wall times. Both encode and decode timing include startup and file I/O. Every measured output is byte-compared and checked by SHA-256. Independent data and synthetic fixtures are reported separately from Silesia.

```sh
go build -buildvcs=false -trimpath -o bin/padat ./cmd/padat
scripts/prepare-datasets.sh datasets

old_src=$(mktemp -d)
tar -xzf results/headroom/baseline-source.tar.gz -C "$old_src"
(cd "$old_src" && go build -buildvcs=false -trimpath -o /tmp/padat-headroom-frozen ./cmd/padat)

GOMAXPROCS=1 taskset -c 2 bin/padat benchmark datasets/silesia --matrix headroom-final \
  --baseline /tmp/padat-headroom-frozen --jobs 1 --repeat 3 --out results/headroom/reproduced
GOMAXPROCS=1 taskset -c 1 bin/padat benchmark datasets/silesia --matrix headroom-zstd \
  --jobs 1 --repeat 3 --out results/headroom/zstd-reproduced
python3 scripts/compare-balanced.py results/headroom/reproduced.json \
  results/headroom/zstd-reproduced.json results/headroom/comparison-reproduced \
  --also results/headroom/reproduced.json
```

The wider Zstandard run measures levels 1 through 10, 12, and 15, plus constrained window and table configurations. The final paired matrix remeasures levels 1, 5, and 6 and three 1 MiB-window presets on the same pinned core as Padat. The comparison replaces shared Zstandard settings with those paired rows. Decoder memory limits on the Zstandard commands apply to the codec; the RSS columns measure the entire process. [Wide reference sweep](results/headroom/zstd-silesia.md)

The random-workload study can be reproduced with Python 3 and the prepared held-out SQLite source.

```sh
mkdir -p random-eval
python3 - <<'PYTHON'
from pathlib import Path
from random import Random

out = Path("random-eval")
data = Random(192).randbytes(12 << 20)
(out / "random.bin").write_bytes(data)
(out / "duplicated-random.bin").write_bytes(data[:196608] * 32)
src = Path("datasets/independent/sqlite3.c").read_bytes()
(out / "random-prefix-then-source.bin").write_bytes(data[:262144] + src)
PYTHON
GOMAXPROCS=1 taskset -c 2 bin/padat benchmark random-eval --matrix headroom-random \
  --jobs 1 --repeat 3 --out results/headroom/random-reproduced
```

For a profile, concatenate the sample in the order above and compress it once. Rebuild the test executable from the source revision corresponding to the encoder. Use separate commands for each profile so the decoder samples contain no encoding run.

```sh
cat datasets/silesia/dickens datasets/silesia/mr datasets/silesia/sao datasets/silesia/xml > sample.bin
bin/padat compress sample.bin --workers 1 -o sample.pdt
export PADAT_PROFILE_INPUT="$PWD/sample.bin" PADAT_PROFILE_ARCHIVE="$PWD/sample.pdt" GOMAXPROCS=1
go test -c -o /tmp/padat-profile.test .
for test in EncodeCorpus DecodeArchive; do
  taskset -c 0 /tmp/padat-profile.test -test.run '^$' -test.bench "^Benchmark${test}$" \
    -test.benchtime=750ms -test.count=3 -test.benchmem \
    -test.cpuprofile="/tmp/$test.cpu" -test.memprofile="/tmp/$test.mem"
  go tool pprof -top /tmp/padat-profile.test "/tmp/$test.cpu"
done
```

The frozen and exploratory source snapshots are included to reproduce settings removed or superseded by the final defaults. Build the exploratory source and run its benchmark matrices with one worker against the four-file sample for the first ablations. Use the full Silesia directory for the combined matrix. [Exploratory source](results/headroom/experiments-source.tar.gz)
