# SIMD and exact numerical programs

Padat now recognizes exact little-endian 32-bit and 64-bit integer
progressions. The encoder checks both ends before validating every word.
It writes a seed and step per block. The decoder adds the step modulo
the word width. Byte arithmetic programs also validate and generate one
period, then compare or copy the rest in bulk. These paths assume no
filename, extension, or application type.

The optional AMD64 `padatsimd` build validates or generates complete
32-byte groups for exact word sequences. It reconstructs 2-, 4-, and
8-plane prediction blocks with vector shuffles and modular prefix sums.
It uses scalar tails and selects the portable implementation on CPUs
without AVX2. The default Go 1.27.4 build remains portable. SIMD and scalar
builds write the same wire representation. All builds retain CRC-32C
and SHA-256 verification.

## Exact word progressions

Seven interleaved trials per case on one pinned CPU. Each generated
input is 8 MiB. These fixtures measure the exact model and its runtime
cost. They are separate from the general-purpose corpora.

| Input | Control archive | New archive | Size reduction factor | Control encode | SIMD encode | Control decode | SIMD decode |
|---|---:|---:|---:|---:|---:|---:|---:|
| 32-bit modular progression | 8,389,355 B | 1,515 B | 5,538× | 171.4 MiB/s | 617.4 MiB/s | 532.7 MiB/s | 616.7 MiB/s |
| 64-bit modular progression | 8,389,355 B | 2,027 B | 4,139× | 195.4 MiB/s | 665.1 MiB/s | 710.1 MiB/s | 647.2 MiB/s |

The portable candidate encoded these inputs at 495.2 and 577.1 MiB/s
in the same run. The SIMD reader supports scalar fallback for both
programs. Earlier PADT v3 development readers reject archives containing
the new opcode. The updated reader accepts the earlier archives.
[Raw per-run samples](kernels.csv) · [Wire specification](../../FORMAT.md)

## Byte planes and match extension

The AVX2 reconstruction kernel was 5.4–5.8× faster for unmodified planes
and 2.5–2.7× faster for delta planes over 256 KiB. The measurements are
five-run medians across plane widths 2, 4, and 8, with zero allocations
per reconstruction. With the codec forced to select prediction candidates
on representative data, SIMD decode throughput rose from 149.8 to 157.3
MiB/s on `mr`, from 119.2 to 130.0 MiB/s on `sao`, and fell from 82.4
to 77.9 MiB/s on the smaller held-out float fixture. Entropy decoding,
checksums, and process overhead remain part of that measurement.

A separate AVX2 long-match prototype compared 32 bytes per step after
a 16-byte scalar prefix. It improved some individual runs and regressed
others. The encoder retains the existing portable match extension.
[Scalar microbenchmark](planes-candidate.txt) · [SIMD microbenchmark](planes-simd.txt) ·
[Long-match screening samples](screen.csv)

## General-purpose throughput

All 54 Silesia and held-out inputs produced identical archives across the
four builds in five repeated CLI trials. Silesia stored 29.07% and held-out
stored 23.53%. With SIMD enabled and plain code generation, Silesia encoded
at 36.10 MiB/s versus the control's 36.78 MiB/s and decoded at 197.89 versus
197.61 MiB/s. On held-out data the same build decoded at 134.24 MiB/s versus
128.95 MiB/s for the control.

The profile-guided SIMD build reached 37.96 MiB/s encoding and 202.96 MiB/s
decoding on Silesia. It encoded the held-out corpus at 33.32 MiB/s, up from
31.77 MiB/s. The profiles use Webster from Silesia. The held-out corpus was
independent of profile collection. Padat's default build stays portable.
[Corpus tables and RSS](CORPORA.md) · [Raw samples](corpora.csv)

## Reproduce

The tested control is the PADT v3 source at
`84857870cc9a71dbba3c11ae6c8754c07274f2f3`. The measured compiler is
limited to the [December 10 Go development revision](https://github.com/golang/go/commit/871633803c7abdaeb256f398004618734bf8e04a).
Use the 12-file Silesia directory and the five-group, 42-file held-out
tree from the benchmark guide. See [Build setup](../simd-upstream/README.md#reproduce)
for bootstrapping the pinned Go revision. Use Python 3.11 or newer.

```bash
repo=$(pwd)
scratch=$(mktemp -d)
GO=/absolute/path/to/the/pinned/go/bin/go
SILESIA=/absolute/path/to/silesia
HELDOUT=/absolute/path/to/grouped-heldout
CPU=2
export GOTOOLCHAIN=local GOENV=off CGO_ENABLED=0 GOAMD64=v1
unset GOEXPERIMENT
git worktree add --detach "$scratch/control" 84857870cc9a71dbba3c11ae6c8754c07274f2f3
(cd "$scratch/control" && "$GO" build -buildvcs=false -trimpath -o "$scratch/baseline" ./cmd/padat)
"$GO" build -buildvcs=false -trimpath -o "$scratch/scalar" ./cmd/padat
"$GO" build -tags padatsimd -buildvcs=false -trimpath -o "$scratch/simd" ./cmd/padat
cp results/simd-upstream/time_linux.go.txt "$scratch/time_linux.go"
"$GO" build -o "$scratch/timer" "$scratch/time_linux.go"

for phase in kernels corpus; do
  repeat=5
  if [ "$phase" = kernels ]; then repeat=7; fi
  python3 "$repo/results/acceleration/bench.py" "$phase" \
    --silesia "$SILESIA" --heldout "$HELDOUT" --cpu "$CPU" --timer "$scratch/timer" \
    --build "control=$scratch/baseline" --build "scalar=$scratch/scalar" \
    --build "simd=$scratch/simd" --repeat "$repeat" --out "$scratch/$phase.csv"
done
GOMAXPROCS=1 taskset -c "$CPU" "$GO" test -tags padatsimd -run '^$' \
  -bench '^BenchmarkRestorePlanes$' -benchtime 150ms -count 5
GODEBUG=cpu.avx2=off "$GO" test -tags padatsimd ./...
```

To reproduce the profile-guided trial, build with the two recorded control
profiles and add the resulting binary to the corpus comparison.

```bash
"$GO" tool pprof -proto "$scratch/baseline" \
  results/acceleration/EncodeCorpus.cpu results/acceleration/DecodeArchive.cpu \
  > "$scratch/webster.pprof"
"$GO" build -tags padatsimd -pgo="$scratch/webster.pprof" \
  -buildvcs=false -trimpath -o "$scratch/pgo" ./cmd/padat
```

The harness uses one codec worker, seed 42, and balanced mode. It rotates
build order, verifies the restored bytes with `cmp` and external SHA-256,
and records child CPU time and peak RSS alongside wall time.
