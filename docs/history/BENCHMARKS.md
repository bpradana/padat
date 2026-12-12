# Benchmarks

## Exact word sequences and optional SIMD

The PADT v3 acceleration study found identical archive bytes on Silesia
and 42 held-out files. Exact modular 32-bit and 64-bit sequences stored
8 MiB in 1,515 and 2,027 bytes, respectively. AVX2 accelerates their
validation and reconstruction as well as byte-plane reconstruction.
[Results and reproduction](results/acceleration/README.md) ·
[Five-run corpus comparison](results/acceleration/CORPORA.md)

## Current PADT v3 density results

| Silesia, one worker | Stored | Encode MiB/s | Decode MiB/s | Peak encode / decode RSS |
|---|---:|---:|---:|---:|
| Frozen PADT v2, paired | 29.49% | 33.39 | 185.62 | 13.9 / 9.2 MiB |
| PADT v3 balanced | **29.07%** | **30.32** | **181.30** | **16.4 / 9.2 MiB** |

The paired Go 1.27.4 run saved 898,695 bytes. Encoding was 9.2% slower and decoding was 2.3% slower than the paired control. Peak RSS remained under both ordinary limits. The density and throughput targets are open for balanced. The one-repeat full Silesia sweep reached 25.50% in Extreme at 0.75 MiB/s encoding, 41.51 MiB/s decoding, and 189.9 MiB peak encode RSS. [Research and reproduction](DENSITY.md) · [Raw Silesia samples](results/density/final-silesia.json) · [Per-file comparisons](results/density/silesia-per-file.md) · [Pareto plot](results/density/silesia-pareto.png)

## PADT v2 scalar toolchain comparison

Go 1.27.4 is the selected toolchain. The paired comparison below ran PADT v2 balanced with one worker on all 12 Silesia files, with three repetitions per file and build on one pinned Intel Xeon Platinum 8573C CPU.

| Go toolchain | Stored bytes | Stored ratio | Encode MiB/s | Decode MiB/s | Peak encode RSS | Peak decode RSS |
|---|---:|---:|---:|---:|---:|---:|
| Go 1.25.5 scalar | 62,509,424 | 29.49% | 36.28 | 234.83 | 13.3 MiB | 8.7 MiB |
| Go 1.27.4 scalar | 62,509,424 | 29.49% | 37.44 | 249.24 | 13.7 MiB | 8.7 MiB |

Encoding improved 3.2% and decoding improved 6.1% in this paired comparison. Silesia archives were byte-identical. In the 42-file held-out run, two fixtures used different lane encodings under Go 1.27.4, adding 33 stored bytes in total. Every decoded output matched its source. The SIMD experiments use separate benchmark builds. [Silesia CSV](results/simd/silesia-go127-scalar.csv) · [Silesia JSON](results/simd/silesia-go127-scalar.json) · [Held-out JSON](results/simd/heldout-go127-scalar.json) · [Method and reproduction](results/simd/README.md)

## PADT version 2 architecture comparison on Go 1.25.5

The primary comparison uses one worker, one Go scheduler processor, one file job, seed 42, and three repetitions per file and setting on one pinned Intel Xeon Platinum 8573C CPU. Results cover all 12 Silesia files. Native Zstandard's serial cases use one thread for I/O and compression. The pure-Go reference uses klauspost/compress v1.18.2 with low-memory options.

| Silesia, one worker | Stored | Encode MiB/s | Decode MiB/s | Peak encode RSS | Peak decode RSS |
|---|---:|---:|---:|---:|---:|
| Frozen control, paired | 29.61% | 39.74 | 228.13 | 16.9 MiB | 8.4 MiB |
| Padat balanced | 29.49% | 38.89 | 255.80 | 13.3 MiB | 8.4 MiB |
| Zstandard 6, 512 KiB, serial | 30.66% | 73.31 | 574.82 | 8.4 MiB | 8.4 MiB |
| Zstandard 6, 1 MiB, serial | 29.96% | 73.72 | 619.14 | 8.4 MiB | 8.4 MiB |
| Zstandard 8, 1 MiB, serial | 29.57% | 54.72 | 647.10 | 8.4 MiB | 8.4 MiB |
| klauspost Zstandard, better, 1 MiB | 31.01% | 90.99 | 558.62 | 10.9 MiB | 8.4 MiB |
| Brotli 6, 128 KiB | 29.37% | 36.86 | 285.41 | 8.4 MiB | 8.4 MiB |
| XZ 2, 16 MiB workspace limit | 26.95% | 11.87 | 97.03 | 9.4 MiB | 8.4 MiB |

The new encoder stored 62,509,424 bytes compared with 62,746,953 for the paired control. That is 237,529 fewer bytes, or 0.11 percentage points. Encoding throughput fell 2.1% and decoding throughput rose 12.1%. Peak encoding RSS fell 21.0%. Padat is on the measured three- and five-dimensional Silesia frontiers. [Full Silesia report](results/redesign/selected-silesia.md) · [CSV](results/redesign/selected-silesia.csv) · [JSON and all timing samples](results/redesign/selected-silesia.json) · [Per-file comparisons and frontiers](results/redesign/selected-silesia-per-file.md) · [Pareto visualization](results/redesign/selected-silesia-pareto.png)

| Target | Measured | Required | Status | Stretch status |
|---|---:|---:|---|---|
| Stored size | 29.49% | <27% | Open | Open |
| Encoding | 38.89 MiB/s | >50 MiB/s | Open | Open |
| Decoding | 255.80 MiB/s | >300 MiB/s | Open | Open |
| Peak encode RSS | 13.30 MiB | <20 MiB | Met | Open |
| Peak decode RSS | 8.36 MiB | <12 MiB | Met | Open |

### Variability and resources

Throughput sums the per-file median wall times. As a descriptive spread, summing like-numbered repetitions gives Padat encoding from 38.07 to 39.22 MiB/s and decoding from 236.62 to 260.53 MiB/s. The control ranges are 38.79–40.25 and 140.38–238.21 MiB/s. These descriptive ranges reflect repeated case timings. Padat's mean process CPU times summed across files were 5.196 s for encoding and 0.813 s for decoding. Peak RSS is the maximum across all processes and repetitions for a setting. Very small cases share a launcher and runtime RSS floor.

### Independent and structured data

The broad evaluation includes five groups. The high-entropy screening ablation used seven fixtures from the synthetic group. The separate toolchain inputs were reserved after selecting the final implementation.

| Group | Control stored | Padat stored | Control / Padat encode MiB/s | Control / Padat decode MiB/s |
|---|---:|---:|---:|---:|
| canterbury | 22.77% | 22.14% | 22.76 / 20.58 | 85.13 / 87.41 |
| independent | 24.29% | 24.18% | 40.11 / 38.45 | 191.00 / 220.37 |
| real-world | 39.47% | 39.22% | 12.63 / 10.84 | 36.27 / 37.51 |
| synthetic | 29.59% | 29.64% | 37.24 / 33.96 | 111.44 / 109.58 |
| telemetry | 17.33% | 17.51% | 45.21 / 40.10 | 209.00 / 231.01 |

The reserved toolchain group comprises Go 1.25.5 source, CSV, ELF, and PNG inputs. Padat stored 28.75% versus 28.65% for the control and 27.56% for serial Zstandard 8 at 1 MiB. Padat measured 21.79 MiB/s encoding and 86.72 MiB/s decoding. Include startup costs when interpreting the smaller files. [Grouped evaluation](results/redesign/selected-heldout.md) · [Held-out per-file comparisons](results/redesign/selected-heldout-per-file.md) · [Reserved toolchain evaluation](results/redesign/selected-toolchain.md) · [Toolchain per-file comparisons](results/redesign/selected-toolchain-per-file.md)

### Streaming

All stream probes checked exact bytes and SHA-256. The 2 GiB stream peaked at 16.2 MiB during encoding and 16.2 MiB during decoding. The pipe benchmark includes verification and I/O traffic in wall time. Linux can retain a launcher high-water mark across process startup, which may affect this RSS result. A 64 MiB stream produced a first encoder byte after 1.3 ms and a first decoded byte after 1.4 ms in median. The encoder's first byte belongs to the member header. The 128 MiB scaling test measured 231.7 / 218.8 / 201.6 MiB/s with one, two, and four workers. The dispatcher serializes match discovery and parallelizes later frame work. [Stream latency](results/redesign/selected-stream64.json) · [Worker scaling](results/redesign/selected-workers.json) · [2 GiB probe](results/redesign/selected-stream2048.json)

### Reproduce

Run the pinned matrix on a Linux CPU that the process can use. Timed samples include codec startup and file I/O. Input staging, exact restored-byte comparison, independent SHA-256 verification, and archive inspection happen outside those samples. Each native archive is inspected by the executable that produced it. External codecs use their standard integrity checks. Padat's current and paired measurements both include CRC-32C and SHA-256. [Commands, dependencies, methodology, and ablations](REDESIGN.md#reproduce)

## Go 1.27 SIMD experiment

The compiler comparison and experimental AMD64 SIMD patches are recorded separately. The scalar Go 1.27.4 build improved both Silesia throughputs in its paired run. The measured SIMD builds regressed, and a flag-only control reproduced the decoder slowdown in the SHA-NI path on this host. [SIMD results and reproduction](results/simd/README.md)

## Reproduce the historical competition

Use Go 1.25.5 and place gzip, Zstandard, Brotli, LZ4, XZ, and bzip2 on PATH. The optional research matrix also uses ZPAQ. FFmpeg generates the optional video fixture.

```sh
scripts/prepare-datasets.sh datasets
repo_root=$PWD
old_src=$(mktemp -d)
tar -xzf results/balanced/baseline-source.tar.gz -C "$old_src"
(
  cd "$old_src"
  GOMAXPROCS=1 PADAT_BENCH_CPU=0 PADAT_BENCH_REPEAT=3 \
    scripts/run-benchmarks.sh "$repo_root/datasets" "$repo_root/results/local-competition" competition
  bin/padat benchmark "$repo_root/datasets/development" --matrix dictionary \
    --repeat 3 --out "$repo_root/results/local-ablation"
)
```

Use a CPU allowed by your host. The competition matrix includes low and high levels of each conventional codec and all four Padat modes. The runner supports verified per-measurement checkpoints. Use a new output prefix to obtain fresh timing samples. The supplied scripts exclude development fixtures and source archives from final evaluation. For the targeted ablation, the three Silesia development files were `mr`, `sao`, and `xml`; the four generated files were `crypto-random.bin`, `mixed.bin`, `sequence.bin`, and `sparse.bin` from the development group. The numerical extension used `pixels.rgba`, `audio.wav`, and `strided.bin` from the same group.

## Datasets

- Synthetic and real-world fixtures from the original project were retained. The synthetic generator uses distinct development and evaluation seeds. Its OS-random fixture is freshly sampled across dataset generation runs, and every result records the input SHA-256.
- Canterbury and Silesia include every file from their standard archives. [Canterbury Corpus](https://corpus.canterbury.ac.nz/descriptions/) · [Silesia Corpus](https://sun.aei.polsl.pl/~sdeor/index.php?page=silesia)
- The separate independent group contains the SQLite 3.50.4 public-domain amalgamation and CLI shell sources, RFC 9110, and H. G. Wells's *The Time Machine*. The preparation script pins the downloaded bytes by SHA-256 and records their source URLs. The original material remains subject to its source terms. [SQLite](https://sqlite.org/download.html) · [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.txt) · [Project Gutenberg](https://www.gutenberg.org/ebooks/35)
- The research subset for ZPAQ consists of Canterbury `alice29.txt` and `cp.html` and the independent `rfc9110.txt` and `time-machine.txt`. Copy those four files into a staging directory with the two original group names and run `bin/padat benchmark STAGE --matrix research --repeat 3 --out results/local-research`.

## Method

The measured host ran Debian 13 on Intel Xeon Platinum 8573C. Reference tool versions were gzip 1.13, Zstandard 1.5.7, Brotli 1.1.0, LZ4 1.10.0, XZ 5.8.1, bzip2 1.0.8, and ZPAQ 7.15. Padat used one compression worker, one Go scheduler processor, seed 42, and one benchmark file job. Repeated competition sessions used separate CPU pins for disjoint subsets. They could share system caches and memory bandwidth. Each setting uses three samples, with median wall time, mean CPU time, and maximum RSS. RSS includes process startup and has a floor on small inputs. Go allocation counts and bytes are sampled from the final repetition for each native setting. External measurements leave unsupported allocation and codec-internal metadata columns empty.

A successful trial compares restored bytes directly and verifies original length and SHA-256 independently. Benchmark timers include child startup and file I/O. ZPAQ source staging is outside the intervals, and its reported archive sizes include its archive framing. The report sums stored bytes and per-file median times within each group. It also lists settings on the size, encoding time, and decoding time frontier. CPU time, allocation telemetry, and peak RSS are available separately to evaluate resource trade-offs.

## Historical competition on the first PADT v1 build

The final competition contains 816 file-and-setting measurements from 51 files, for **2,448 verified round trips**. No requested conventional baseline was missing. The files include the four independently sourced held-out inputs.

| Group | Original bytes | Padat balanced bytes | Padat extreme bytes | Best conventional bytes within balanced encode time |
|---|---:|---:|---:|---|
| Canterbury | 2,810,784 | 690,566 | 592,343 | 597,255, Zstandard 9 |
| Independent held-out | 11,056,876 | 2,928,331 | 2,330,039 | 2,469,463, Zstandard 9 |
| Miscellaneous real files | 266,647 | 105,634 | 98,427 | 95,797, bzip2 1 |
| Silesia | 211,938,580 | 65,589,050 | 57,104,088 | 59,182,131, Zstandard 9 |
| Synthetic | 6,143,921 | 1,833,246 | 1,755,505 | 1,843,842, Zstandard 9 |

### Silesia performance

| Codec and setting | Stored ratio | Encode MiB/s | Decode MiB/s | Peak encode RSS |
|---|---:|---:|---:|---:|
| Padat fast | 36.93% | 48.32 | 79.26 | 21.4 MiB |
| Padat balanced | 30.95% | 21.51 | 106.53 | 21.4 MiB |
| Padat high | 29.53% | 7.58 | 77.88 | 52.5 MiB |
| Padat extreme | 26.94% | 1.16 | 38.04 | 111.7 MiB |
| Zstandard 9 | 27.92% | 38.74 | 450.86 | 68.6 MiB |
| bzip2 9 | 25.72% | 9.04 | 23.96 | 23.4 MiB |
| XZ 6 | 23.23% | 1.88 | 85.09 | 94.0 MiB |

The first PADT v1 balanced run stored 65,589,050 bytes on Silesia. Padat high nearly matched XZ 0 at 29.53%, with slower encoding, faster decoding, and higher peak encode RSS. Zstandard 9 beat balanced on size and both timings. Padat balanced used 21.4 MiB peak encode RSS versus 68.6 MiB for Zstandard 9. XZ 6 beat extreme on size and both timings. No tested Padat mode lies on the Silesia aggregate size, encode-time, and decode-time frontier.

### Workload-specific frontier

Padat balanced and high are on the synthetic aggregate frontier. Three synthetic workloads had the smallest archives of all tested settings in Padat. The 393,216-byte arithmetic sequence and interleaved sequence stored 58 and 65 bytes, respectively. On the 393,216-byte low-alphabet fixture, balanced stored 114,600 bytes and took 41.32 ms to encode and 7.54 ms to decode. XZ 6 stored 125,640 bytes and took 223.23 ms and 8.37 ms. The fastest competitor on that input traded away compressed size.

On the independent four-file group, balanced narrowly beat XZ 0 on stored size, encoding time, and decoding time. Zstandard 9 beat both settings in those dimensions. The broader frontier still favors the established codecs for these held-out inputs.

[Competition report and Pareto tables](results/padt-v1/competition.md) · [CSV](results/padt-v1/competition.csv) · [JSON](results/padt-v1/competition.json) · [ZPAQ research results](results/padt-v1/research.md)
