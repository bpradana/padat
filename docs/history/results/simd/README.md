# Go 1.27 SIMD comparison

The experiment compares Go 1.25.5 and Go 1.27.4 using the same PADT v2 source. Two Go 1.27 prototypes use the experimental simd/archsimd API. The bucket kernel filters four short-key candidates at once. The word rANS kernel vectorizes four state transitions and shuffles the shared refill words into those states. Its table reads remain scalar. The combined build enables both kernels.

The codec ran natively on a Linux AMD64 Intel Xeon Platinum 8573C with AVX2. All builds use GOAMD64=v1, CGO_ENABLED=0, and runtime AVX2 guards in the prototype code. Assembly inspection confirms vector compare and mask instructions in the bucket path and packed multiply and byte shuffle in the rANS path. [Build metadata and instructions](build-and-instructions.txt) · [Bucket patch](bucket.patch) · [rANS patch](rans.patch)

## Silesia

Each pair in the table comes from a separate trial. Padat used balanced mode with one worker, seed 42, and one pinned CPU. The runner measures three repetitions per file and executable and rotates codec order across files. Throughput uses total input divided by the sum of per-file median wall times. RSS is the maximum measured process peak. Wall time includes process startup and file I/O.

| Build | Stored bytes | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---:|---:|---:|---:|---:|
| Go 1.25.5 scalar | 62,509,424 | 36.28 | 234.83 | 13.3 | 8.7 |
| Go 1.27.4 scalar | 62,509,424 | 37.44 | 249.24 | 13.7 | 8.7 |
| Go 1.27.4 scalar | 62,509,424 | 36.56 | 247.21 | 13.8 | 8.9 |
| Go 1.27.4 SIMD bucket | 62,509,424 | 17.85 | 39.77 | 13.7 | 8.9 |
| Go 1.27.4 scalar | 62,509,424 | 38.09 | 247.98 | 13.8 | 8.8 |
| Go 1.27.4 SIMD rANS | 62,509,424 | 20.30 | 39.04 | 13.7 | 8.8 |
| Go 1.27.4 scalar | 62,509,424 | 36.47 | 246.63 | 13.7 | 8.9 |
| Go 1.27.4 both SIMD kernels | 62,509,424 | 15.90 | 38.60 | 13.8 | 8.9 |

| Trial | Encode MiB/s and relative change | Decode MiB/s and relative change |
|---|---:|---:|
| Go 1.27.4 scalar | 36.28 → 37.44 (+3.2%) | 234.83 → 249.24 (+6.1%) |
| Go 1.27.4 SIMD bucket | 36.56 → 17.85 (-51.2%) | 247.21 → 39.77 (-83.9%) |
| Go 1.27.4 SIMD rANS | 38.09 → 20.30 (-46.7%) | 247.98 → 39.04 (-84.3%) |
| Go 1.27.4 both SIMD kernels | 36.47 → 15.90 (-56.4%) | 246.63 → 38.60 (-84.3%) |

[Go 1.27.4 scalar samples](silesia-go127-scalar.json) · [Go 1.27.4 SIMD bucket samples](silesia-go127-bucket.json) · [Go 1.27.4 SIMD rANS samples](silesia-go127-rans.json) · [Go 1.27.4 both SIMD kernels samples](silesia-go127-combined.json)


## Independent evaluation and structured inputs

The held-out matrix includes Canterbury, independent text and source, real-world inputs, synthetic inputs, and telemetry. These batches use the same benchmark configuration as Silesia. Startup costs affect the smaller inputs.

| Build | Stored bytes | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---:|---:|---:|---:|---:|
| Go 1.25.5 scalar | 6,231,751 | 30.40 | 136.78 | 11.6 | 9.2 |
| Go 1.27.4 scalar | 6,231,784 | 31.22 | 138.83 | 12.4 | 9.2 |
| Go 1.27.4 scalar | 6,231,784 | 32.10 | 137.96 | 12.3 | 9.4 |
| Go 1.27.4 SIMD bucket | 6,231,784 | 22.06 | 140.38 | 12.3 | 9.4 |
| Go 1.27.4 scalar | 6,231,784 | 32.35 | 123.69 | 12.4 | 9.1 |
| Go 1.27.4 SIMD rANS | 6,231,784 | 21.24 | 127.34 | 12.3 | 9.1 |
| Go 1.27.4 scalar | 6,231,784 | 32.73 | 140.42 | 12.3 | 9.2 |
| Go 1.27.4 both SIMD kernels | 6,231,784 | 21.58 | 134.31 | 12.3 | 9.2 |

| Trial | Encode MiB/s and relative change | Decode MiB/s and relative change |
|---|---:|---:|
| Go 1.27.4 scalar | 30.40 → 31.22 (+2.7%) | 136.78 → 138.83 (+1.5%) |
| Go 1.27.4 SIMD bucket | 32.10 → 22.06 (-31.3%) | 137.96 → 140.38 (+1.8%) |
| Go 1.27.4 SIMD rANS | 32.35 → 21.24 (-34.3%) | 123.69 → 127.34 (+3.0%) |
| Go 1.27.4 both SIMD kernels | 32.73 → 21.58 (-34.1%) | 140.42 → 134.31 (-4.3%) |

[Go 1.27.4 scalar samples](heldout-go127-scalar.json) · [Go 1.27.4 SIMD bucket samples](heldout-go127-bucket.json) · [Go 1.27.4 SIMD rANS samples](heldout-go127-rans.json) · [Go 1.27.4 both SIMD kernels samples](heldout-go127-combined.json)

## Verification and reproduction

Every timed archive was checked against the original using byte comparison and SHA-256. The separate compressed-byte check compares the six builds and requires identical archives across the Go 1.27 configurations. The benchmark script applies the SIMD patches in temporary source trees. [Archive hashes](archive-sha256.txt)

```sh
scripts/benchmark-simd.sh /path/to/go1.25.5/bin/go /path/to/go1.27.4/bin/go \
  datasets/silesia /path/to/grouped-evaluation results/simd-local 2
```

Use a CPU in the process affinity mask. The grouped evaluation input is the five-group staging tree described in the [benchmark guide](../../BENCHMARKS.md). The prototype uses AMD64 intrinsics. These measurements cover this native AMD64 host.

## Toolchain flag and SHA-256 diagnosis

A build with GOEXPERIMENT=simd and neither Padat SIMD patch showed the same major decoder slowdown on `webster`. In a three-run command-line diagnostic, the median decode time was 0.215 s for normal Go 1.27.4 and 3.152 s for the flag-only build. With `GODEBUG=cpu.sha=off`, which selects another Go SHA-256 implementation, those medians were 0.256 s and 0.272 s. The integrity checks and restored bytes were identical. The flag-only CPU profile put 56.9% of samples in `sha256.blockSHANI`, up from 18.8% in the normal build. This isolates the slowdown to the tested build and SHA-NI path on this host. Its underlying cause and behavior on other platforms remain unverified. [CPU diagnostic](webster-cpu-diagnostic.txt) · [Scalar profile](webster-scalar-profile.txt) · [Flag-only profile](webster-flag-only-profile.txt)

The archive SHA-256 file records the Go 1.25.5 and Go 1.27.4 archive hashes in that order. The five Go 1.27 configurations produced identical archives for all 54 files. Two held-out files changed across compiler versions. Go 1.27.4 used a plain lane where Go 1.25.5 selected Huffman for `synthetic/image.png` (663 versus 659 bytes) and `synthetic/sparse.bin` (332 versus 303 bytes). Silesia archive bytes were identical across both toolchains. [All archive hashes](archive-sha256.txt) · [Scalar test runs](scalar-tests.txt)

## Separating the build flag from the kernels

On all of Silesia, the unmodified Go 1.27.4 build encoded at 39.64 MiB/s and decoded at 267.89 MiB/s. The same source built with the experiment enabled encoded at 22.17 MiB/s and decoded at 43.30 MiB/s. This control was run in isolation, with the same archive bytes and integrity settings. [Flag-only Silesia measurements](silesia-go127-flag-only.json)

A supplemental paired run enabled the experiment flag in every build and used the alternate SHA-256 implementation in every process. It covered four Silesia files totaling 64,026,491 bytes.

| Kernel | Control encode MiB/s | Trial encode MiB/s | Control decode MiB/s | Trial decode MiB/s |
|---|---:|---:|---:|---:|
| bucket | 32.39 | 28.63 | 166.93 | 167.51 |
| rans | 33.17 | 33.07 | 166.16 | 142.21 |
| combined | 33.31 | 29.08 | 158.60 | 130.98 |

The regular Go 1.27.4 toolchain improved this paired Silesia run. The SIMD configurations reduced end-to-end throughput on this host and remain isolated as benchmark patches. The combined decoder also passed the `webster` byte comparison with AVX2 disabled. [Bucket ablation](sha-off-bucket.md) · [rANS ablation](sha-off-rans.md) · [Combined ablation](sha-off-combined.md) · [AVX2 fallback check](fallback.txt)
