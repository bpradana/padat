# Historical EVC version 1 benchmarks

## Reproduce

```sh
mise run build
scripts/prepare-datasets.sh datasets
GOMAXPROCS=1 EVC_BENCH_JOBS=3 scripts/run-benchmarks.sh datasets results
GOMAXPROCS=1 scripts/run-benchmarks.sh datasets results hybrid
bin/evocompress benchmark datasets/development --matrix search --out results/development
```

The held-out script supplies synthetic fixtures, Canterbury, Silesia, and miscellaneous real files as separate groups. It omits development fixtures and the download cache. The corpus preparation script verifies both archives against recorded SHA-256 digests. The synthetic generator uses separate development and held-out seeds and generates a fresh sample from the OS cryptographic RNG. Each benchmark row includes the original SHA-256. Regenerating the random fixture yields a different digest and another incompressible sample.

The synthetic set contains constant bytes, structured repeats, arithmetic and interleaved sequences, sparse patches, mixed patterns, low-alphabet bytes, pseudorandom and cryptographically random bytes, AES-CTR ciphertext, generated prose and application data, raw image pixels, PNG, JPEG, WAV, MP4, and ZIP. The miscellaneous real set contains two Go standard library source files and the installed GNU gzip ELF executable. Canterbury and Silesia use all members in the standard archives. The data stays in the local experiment directory. Corpus members remain subject to their respective source terms. [Canterbury Corpus](https://corpus.canterbury.ac.nz/descriptions/) · [Silesia Corpus](https://sun.aei.polsl.pl/~sdeor/index.php?page=silesia)

## Method

- The test machine ran Debian 13 on Linux x86-64 with Intel Xeon Platinum 8573C, five visible logical CPUs and a four-CPU cgroup quota. The benchmark uses one compression worker for EVC and one compression thread for conventional tools with explicit threading controls. The EVC benchmark seed is 42. The completed matrix used up to three independent file jobs and set GOMAXPROCS to one. The worker and thread counts within each codec remained one. Concurrent file jobs can affect wall time through shared CPU and I/O.
- Tool versions were Go 1.25.5, gzip 1.13, Zstandard 1.5.7, Brotli 1.1.0, LZ4 1.10.0, XZ 5.8.1, and bzip2 1.0.8. FFmpeg 7.1.5 generated the MP4 fixture. All six conventional compressors were exercised.
- Each codec and level streams input and output through subprocess standard descriptors. Wall time includes process startup and filesystem I/O. CPU time is user plus system time. Peak RSS is the Linux process high-water mark and includes runtime and launch effects. It can overstate the working set of small inputs. EVC statistics report frames and search work separately from process memory. Conventional format internals are left unclassified in the CSV and JSON.
- Each decoded file is compared byte-for-byte to the original and independently checked for the same length and SHA-256. A verification failure aborts the run.
- Ratios are stored bytes divided by original bytes. Group ratios are weighted by original file size. Group throughput divides total original MiB by the sum of per-file times. Comparisons use the best tested conventional level within the aggregate EVC balanced compression-time ceiling for each group. Small files are particularly sensitive to startup and timing noise.
- The checked-in full matrix takes one timing sample per file and level. Increase repetitions with `EVC_BENCH_REPEAT=3` to get per-file median wall times, mean CPU times, and maximum observed RSS. The script enables checkpoints for each verified file and setting. A rerun with the same input bytes, tools, flags, and job count reuses completed measurements. Use a new output prefix to take a fresh sample.

## Matrix

| Label | Configuration |
|---|---|
| A | EVC raw storage and framing |
| B | Raw bytes + Huffman |
| C | Whole-block deterministic pattern detection |
| D | Graph-based greedy search without entropy |
| E | Evolutionary search without entropy |
| F | Evolutionary search with automatic Huffman selection |
| beam | Width-one graph beam without entropy |
| entropy | Huffman, arithmetic, or rANS alone with fixed block sizes |
| competition | EVC fast, balanced, high, extreme; two tested levels per conventional codec |
| hybrid | Greedy, beam, and evolutionary search with identical automatic entropy settings |

## Profiling and optimization

A fixed 512 KiB mixed-input benchmark uses one worker and 32 KiB blocks. CPU profiles, allocation profiles, and three per-setting samples are preserved below. The initial encode profile attributed 48.2% of sampled CPU time to arithmetic-pattern scans, period probes, and tile validation combined. Edge, crossover, and path-copy construction together also accounted for a majority of allocated bytes.

The revised detector rejects mismatches in the candidate period sample as soon as acceptance is impossible, fast-paths exact repeated templates, and removes modulo from the tight stride and patch scans. The graph uses one contiguous edge buffer, and the genetic operators pre-size path slices to avoid repeated copying.

| Mixed encode measurement | Initial | Optimized |
|---|---:|---:|
| Median time per 512 KiB | 135.66 ms | 58.68 ms |
| Median throughput | 3.86 MB/s | 8.93 MB/s |
| Median bytes allocated per operation | 35,412,414 | 25,628,010 |
| Median allocations per operation | 52,972 | 28,571 |

This measured a 2.31× throughput increase, 27.6% fewer allocated bytes, and 46.1% fewer allocations. The earliest run had a slow outlier, and the comparison uses medians. Optimized mixed decode had a median 215.11 MB/s. The optimized profile includes both operations, so its CPU percentages describe a different operation mix from the initial encode-only profile.

```sh
mkdir -p profiles
GOMAXPROCS=2 go test -run '^$' -bench '^BenchmarkEncodeMixed$' -count=3 \
  -benchtime=900ms -cpuprofile profiles/cpu.pprof -memprofile profiles/heap.pprof \
  -o profiles/evocompress.test
go tool pprof -top profiles/evocompress.test profiles/cpu.pprof
go tool pprof -top -alloc_space profiles/evocompress.test profiles/heap.pprof
```

[Initial profile](./profile-before.txt) · [Optimized profile](./profile-after.txt)

## Held-out results

The full matrix contains 1,222 verified measurements across 47 files. Each group below has its own input set and timing ceiling. The full report lists all 26 settings, and the CSV and JSON carry per-file sizes, CPU time, RSS, search counts, metadata, and SHA-256.

| Group | Files | Original bytes | EVC balanced bytes | Balanced encode time | Best conventional setting within that time | Conventional bytes |
|---|---:|---:|---:|---:|---|---:|
| Synthetic | 21 | 6,143,921 | 2,839,518 | 0.796 s | XZ 0 | 1,820,484 |
| Canterbury | 11 | 2,810,784 | 1,272,481 | 0.567 s | bzip2 9 | 542,710 |
| Silesia | 12 | 211,938,580 | 128,934,409 | 29.565 s | bzip2 9 | 54,506,769 |
| Miscellaneous real files | 3 | 266,647 | 174,681 | 0.076 s | bzip2 9 | 93,286 |

The sequence fixture went from 393,216 bytes to 138, the interleaved fixture from 393,216 to 318, and the sparse template fixture from 393,216 to 1,147. The OS-random 393,216-byte fixture used raw frames and added 108 bytes of framing. The benchmark's conventional aggregate results show the gap between these favorable patterns and general-purpose performance.

[Full aggregate benchmark](./heldout.md) · [Per-file CSV](./heldout.csv) · [Per-file JSON](./heldout.json)

### Ablations

Entries show stored bytes as a percentage of original bytes. Beam reports traversed graph edges as work. Evolution reports attempted genomes, including duplicates.

| Group | A raw | B Huffman | C patterns | D greedy | E evolution | F evolution + Huffman | Beam |
|---|---:|---:|---:|---:|---:|---:|---:|
| Synthetic | 100.04% | 71.63% | 61.40% | 54.69% | 54.68% | 46.22% | 54.67% |
| Canterbury | 100.04% | 46.09% | 94.68% | 84.94% | 85.05% | 45.27% | 82.85% |
| Silesia | 100.03% | 61.63% | 92.87% | 88.96% | 88.82% | 60.84% | 88.25% |
| Miscellaneous real files | 100.08% | 66.13% | 98.50% | 91.68% | 91.67% | 65.51% | 91.07% |

On Silesia, evolution saved 295,187 bytes versus greedy without entropy, a 0.16% reduction in stored size. It took 23.97 seconds versus 12.44 seconds. Beam saved 1,196,108 additional bytes versus evolution in 13.01 seconds. Evolution improved on greedy for 7 of 12 Silesia files, with the largest gain on Mozilla. On Canterbury it produced 2,928 more aggregate bytes than greedy, driven by the `ptt5` image. Candidate admission and entropy selection can alter whole-pipeline results even though evolution keeps the best unwrapped genome in its population.

On Silesia, extreme mode saved 137,610 bytes over balanced, about 0.11% of stored size, at approximately 16.4× the aggregate encode time. Peak encode RSS was 63.49 MiB for extreme and 11.51 MiB for balanced. This workload provides little justification for the extreme search budget.

### Entropy coder selection

With fixed segmentation and identical raw fallback, Huffman stored 130,899,682 bytes on Silesia, rANS stored 130,897,176, and arithmetic stored 130,897,381. Their aggregate encode times were 1.80, 3.38, and 17.91 seconds respectively. rANS reduced stored size by about 1.9% relative to Huffman on the synthetic group and 2.1% on Canterbury. This measured trade-off supports Huffman as the default and preserving the other two as explicit choices. Arithmetic decoding incurred additional work from checking its canonical termination by re-encoding the recovered symbols.

### Search with a shared entropy policy

A second matrix verified 141 round trips on the same 47 files, using one benchmark file job. Greedy, beam, and evolution used identical block and automatic entropy settings.

| Group | Greedy bytes | Beam bytes | Evolution bytes |
|---|---:|---:|---:|
| Synthetic | 2,839,629 | 2,838,877 | 2,839,518 |
| Canterbury | 1,273,702 | 1,264,493 | 1,272,481 |
| Silesia | 129,009,626 | 128,718,026 | 128,934,409 |
| Miscellaneous real files | 174,681 | 174,492 | 174,681 |

Beam with entropy had the smallest aggregate output in each group. On Silesia it saved 216,383 bytes relative to evolution with entropy and encoded in 23.10 seconds versus 30.86. Greedy took 21.13 seconds and stored 291,600 more bytes than beam. The size differences are small beside the gap to conventional codecs. These results favor deterministic beam over a larger genetic budget when using this candidate space.

[Hybrid aggregate benchmark](./hybrid.md) · [Per-file hybrid CSV](./hybrid.csv) · [Per-file hybrid JSON](./hybrid.json)
