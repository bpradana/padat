# Benchmarks

Use the current results below for balanced-mode comparisons. The historical tables later in this document describe the first PADT v1 release.

## Current balanced results

| Silesia, one worker | Stored | Encode MiB/s | Decode MiB/s | Peak encode RSS | Peak decode RSS |
|---|---:|---:|---:|---:|---:|
| Frozen baseline, paired rerun | 29.88% | 32.40 | 174.09 | 18.9 MiB | 9.6 MiB |
| Padat balanced | **29.61%** | **32.85** | **220.11** | **22.0 MiB** | **9.6 MiB** |
| Zstandard 5 | 29.66% | 74.41 | 475.23 | 42.4 MiB | 9.6 MiB |
| Zstandard 8, 1 MiB window and constrained tables | 29.52% | 47.61 | 552.65 | 24.5 MiB | 9.6 MiB |

The paired run used three samples for each of 12 Silesia files per setting on one pinned CPU. Padat stored 582,050 fewer bytes and decoded 26.4% faster than the paired frozen build. The run met the peak encoding RSS target. The ratio and throughput targets remain open. The constrained Zstandard setting leads on stored size and both throughput measures. Padat remains on the measured frontier when both peak RSS dimensions are included. [Current report](results/headroom/final-silesia.md) · [CSV](results/headroom/final-silesia.csv) · [JSON](results/headroom/final-silesia.json) · [Per-file and Pareto results](results/headroom/per-file.md)

The independently sourced text and C files, the other held-out groups, and the random-workload study are reported separately. Historical comparisons used earlier builds or different settings. Keep their timing columns associated with those studies. [Held-out measurements](results/headroom/final-heldout.md) · [Random workloads](results/headroom/final-random.md) · [Earlier balanced study](BALANCED.md)

## Reproduce the current study

On Linux, use Go 1.25.5, Zstandard CLI 1.5.7 to match the published reference, and a CPU number available to your process. Build Padat, prepare the datasets, and rebuild the frozen encoder as described in the [headroom study](HEADROOM.md#reproduce). Then run the paired matrix with one file job and a fresh output prefix.

```sh
GOMAXPROCS=1 taskset -c 2 bin/padat benchmark datasets/silesia \
  --matrix headroom-final --baseline /tmp/padat-headroom-frozen \
  --jobs 1 --repeat 3 --out results/local-silesia
```

Each verified result includes original and stored bytes, wall time, CPU time, peak encode and decode RSS, and input SHA-256. Wall time includes process startup and file I/O. The report uses median wall time, mean CPU time, and maximum RSS across repetitions. Corpus throughput divides total original bytes by the sum of the per-file median times. RSS is the highest per-file peak. Decoder output is compared byte for byte and independently by SHA-256. The [headroom study](HEADROOM.md) documents the wider sweep, profiling commands, and the treatment of missing telemetry.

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

The original benchmark and the isolated pre-change baseline use **EVC v1**. The modern benchmark uses **PADT v1**. Historical files, profiles, and the original buildable source are preserved. [Historical baseline](results/evc-v1/README.md) · [Padat experiments](EXPERIMENTS.md)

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

Balanced went from 128,934,409 stored bytes in EVC v1 to 65,589,050 in PADT v1, reaching the 45% and 35% Silesia milestones. Padat high nearly matched XZ 0 at 29.53%, with slower encoding, faster decoding, and higher peak encode RSS. Zstandard 9 beat balanced on size and both timings. Padat balanced used 21.4 MiB peak encode RSS versus 68.6 MiB for Zstandard 9. XZ 6 beat extreme on size and both timings. No tested Padat mode lies on the Silesia aggregate size, encode-time, and decode-time frontier.

### Workload-specific frontier

Padat balanced and high are on the synthetic aggregate frontier. Three synthetic workloads had the smallest archives of all tested settings in Padat. The 393,216-byte arithmetic sequence and interleaved sequence stored 58 and 65 bytes, respectively. On the 393,216-byte low-alphabet fixture, balanced stored 114,600 bytes and took 41.32 ms to encode and 7.54 ms to decode. XZ 6 stored 125,640 bytes and took 223.23 ms and 8.37 ms. The fastest competitor on that input traded away compressed size.

On the independent four-file group, balanced narrowly beat XZ 0 on stored size, encoding time, and decoding time. Zstandard 9 beat both settings in those dimensions. The broader frontier still favors the established codecs for these held-out inputs.

[Competition report and Pareto tables](results/padt-v1/competition.md) · [CSV](results/padt-v1/competition.csv) · [JSON](results/padt-v1/competition.json) · [ZPAQ research results](results/padt-v1/research.md)
