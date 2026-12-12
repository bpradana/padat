# Cache-friendly matching and repeat frames

## Results

Linux AMD64, Intel Xeon Platinum 8573C, Rust 1.100.1, balanced mode,
512 KiB frames and one worker pinned to logical CPU 2. Aggregate throughput
uses bytes divided by the median of five summed trial times. Throughput
ranges are in MiB/s. Peak RSS is the highest observation among all timed
processes in the row. The CLI benchmarks use real file output and include
CRC-32C, SHA-256, and transactional output.

| Corpus and build | Stored bytes | Encode MiB/s (range) | Decode MiB/s (range) | Peak RSS encode / decode |
|---|---:|---:|---:|---:|
| Silesia, Rust control | 85,691,439 | 81.68 (78.08–86.39) | 180.75 (162.85–199.25) | 5.43 / 3.64 MiB |
| Silesia, repeat support off, original matcher | 85,691,439 | 83.38 (75.19–86.74) | 164.23 (155.39–196.73) | 5.39 / 3.65 MiB |
| Silesia, compact matcher | 85,691,439 | 108.39 (103.32–115.81) | 188.18 (177.73–190.06) | 4.90 / 3.65 MiB |
| Held-out, Rust control | 8,738,516 | 69.22 (64.34–69.97) | 121.74 (102.19–127.82) | 4.77 / 3.14 MiB |
| Held-out, compact matcher | 8,738,516 | 85.85 (65.87–87.08) | 118.30 (113.81–128.46) | 4.22 / 3.03 MiB |
| Held-out, compact matcher plus repeat | 8,738,516 | 85.08 (82.64–85.59) | 123.23 (118.97–124.72) | 4.65 / 3.53 MiB |
| 128 MiB repeated frames, Rust control | 134,221,108 | 54.78 (50.72–56.50) | 257.88 (234.80–292.15) | 5.04 / 2.64 MiB |
| 128 MiB repeated frames, compact matcher plus repeat | 527,668 | 1,178.25 (1,157.60–1,214.16) | 758.74 (441.88–769.98) | 5.04 / 2.99 MiB |

Balanced mode uses two positions per hash bucket. Storing exactly two
positions cuts the table from 1 MiB to 512 KiB. Compile-time specialization
also removes mode-specific branches from the shallow match loop. Silesia
encoding gained **32.7%** compared to the frozen Rust control. The held-out
encode median gained **24.0%**. The portable build produced identical
default archives on both corpora. Decode timing ranges overlap, and the
held-out decode median was 2.8% lower. Silesia remains at **40.43% stored**.

In repeat mode, a 13-byte record describes an exact copy of the previous
decoded frame. The encoder confirms equality on the input bytes before
skipping the search. The decoder checks the reference against verified
history and still hashes the full output. The fixture uses 256 copies of
one 512 KiB pseudorandom frame, generated with seed 42, to isolate
cross-frame reuse. It stored **254.4× fewer bytes**, encoded **21.5× faster**,
and decoded **2.9× faster** than the control. The held-out files showed no
stored-byte gain from repeat mode. Its maximum decode RSS increased by
0.50 MiB on the held-out set. It remains opt-in.

A separate single-trial stream check grew the input from 128 MiB to
1 GiB. Encoder peak RSS was 5,088 and 5,124 KiB, respectively. Decoder
RSS was 3,100 KiB in both cases. Both outputs passed byte comparison and
SHA-256. To reproduce the sizes with the same driver, use
`bench.py --fixture --fixture-frames 256` or `--fixture-frames 2048` with
`--repeats 1` and the `candidate+repeat` variant.
[Long-stream samples](long-stream.json)

## Native code generation

A paired Silesia run compared the same source with baseline code generation
and `-C target-cpu=native`. The native binary emitted AVX-512 instructions,
and its archives were byte-identical. Portable encoding and decoding
measured **113.55 / 188.35 MiB/s**, compared with **110.85 / 183.88 MiB/s**
for the native build. All timing ranges overlap. This whole-binary comparison
cannot attribute effects to an individual vector kernel. The portable
configuration remains the default.

## Denser match insertion experiment

Doubling the target number of interior positions indexed per match from
24 to 48 lowered total Silesia stored bytes by **0.13%** and held-out
stored bytes by **0.012%**. In the paired Silesia run, encoding changed
from **112.63 to 112.35 MiB/s** and decoding from **190.15 to 191.40 MiB/s**.
Individual results varied. A held-out repetitive text fixture grew **42.35%**
and an independent C source file grew **1.08%**. The aggregate density gain
was too small to justify these regressions. Production retains the original
insertion target.

[Density trials on Silesia](density.csv) · [Density trials on held-out data](density-heldout.csv)

## Reproduce

Use Rust 1.100.1 and a Linux machine with Python 3.11 or newer, `cc`,
`patch`, and `taskset`. The driver verifies every timed decode with
`cmp` and SHA-256, rotates the codec order per trial, and writes per-file
CSV rows with CPU time, wall time, peak RSS and archive hashes. Set
`PADAT_BENCH_CPU` to the logical CPU you want to pin.

```sh
bash docs/measurements/repeat/reproduce.sh /path/to/silesia /path/to/heldout /tmp/padat-results
```

[Repeated-frame trials](duplicate.csv) · [Silesia trials](silesia.csv) ·
[Held-out trials](heldout.csv) · [Native trials](native.csv) ·
[Environment and binary hashes](environment.txt)
