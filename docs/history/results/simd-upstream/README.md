# Padat SIMD and upstream Go fixes

This study retests the [historical SIMD experiments](../simd/README.md) with
the same Padat source, archived prototypes, and integrity policy. It uses
Padat commit `143cb02594e11488a3ed6475aa765543e554fbd7` (PADT v2).
The historical result was 267.89 MiB/s decoding with normal Go 1.27.4 and
43.30 MiB/s with the flag alone on Silesia. The historical Webster profile
attributed 56.9% of flag-only CPU samples to `sha256.blockSHANI`.

## Upstream patches

| Control or patch | Verified source | Scope |
|---|---|---|
| Go 1.27.4 | [`7b28810`](https://github.com/golang/go/tree/go1.27.4) | Historical release control |
| Go 1.27.5 | [`f5502b7`](https://github.com/golang/go/tree/go1.27.5) | Latest Go 1.27 release on December 11. The amd64 preemption assembly and CPU-feature source are byte-identical to 1.27.4 |
| November 23 | [`29d9d66`](https://github.com/golang/go/commit/29d9d6662baca06e3441a1563193e12e27b96869) | [CL 866025](https://go.dev/cl/866025) uses XSAVEC and XRSTOR to preserve in-use extended vector state |
| December 7 | [`9c9a26e`](https://github.com/golang/go/commit/9c9a26eb293a1eb9b79953df929262df6806cd2e) | [CL 869767](https://go.dev/cl/869767) emits guarded VZEROUPPER at applicable wide-vector calls and returns |
| December 10 | [`8716338`](https://github.com/golang/go/commit/871633803c7abdaeb256f398004618734bf8e04a) | [CL 872282](https://go.dev/cl/872282) moves cleanup, [CL 872283](https://go.dev/cl/872283) clears saved upper state before entering the scheduler on the fallback, and [CL 872284](https://go.dev/cl/872284) avoids a wide restore when the saved upper bits were zero |

The three development SHAs form an ancestry chain on Go's development branch.
The original November 18 XGETBV-only fix was reverted. The November 23 XSAVEC
patch is the first development control in this study. The December 7 and 10
controls enable `simdstable` by default. November 23 supports it as an option,
and the harness also explicitly disables it there. The two Go 1.27 releases
lack the switch. See [Gerrit and ancestry records](upstream.txt).

The runtime hypothesis is that asynchronous preemption on Go 1.27 with SIMD
enabled reloads wide registers even for scalar work. Loading zero upper bits
with wide moves can still leave the CPU tracking them as active. The legacy
XMM SHA instructions then incur an AVX-to-SSE transition or false dependencies,
depending on the microarchitecture. The November change targets normal
XSAVEC-capable hosts and the December fallback series targets CPUs and settings
where XSAVEC is unavailable. The compiler boundary fix concerns calls and
returns in code that actually uses wide registers. The remaining legacy
encodings inside vector-generated code tracked in
[#80835](https://github.com/golang/go/issues/80835) are a separate question.
The relevant upstream reproduction used a preemptible fill loop followed by
SHA-256. [#81847](https://github.com/golang/go/issues/81847) ·
[Independent Sapphire Rapids measurements](https://github.com/golang/go/issues/81847#issuecomment-7224614708)

## Instruction checks

Disassembly from the timed binaries confirms that both Go 1.27 flag-only
builds use wide register saves and restores. The November, December 7, and
December 10 flag-only builds contain `xsavec64` and `xrstor64`. The December
10 runtime adds two more `vzeroupper` sites for fallback cleanup. All five
toolchains still emit legacy `sha256rnds2` in SHA-NI. The separate 256-bit
caller probe emits `vzeroupper` before its scalar call on December 7 and
December 10. The November probe has no such instruction at the call site.
This tests a compiler change independently of the flag-only runtime effect.
[Runtime and caller disassembly](asm/)

## Measured Webster result

All 740 runs decoded the same 10.74 MiB Webster archive to the same
39.54 MiB output. Each cell is the median of ten interleaved runs in
seconds. The `nosimdstable` column has the normal runtime settings.

| Go build | Default | Flag only | Flag with SHA-NI off | Flag with async preemption off | Flag with XSAVEC off | No stable SIMD |
|---|---:|---:|---:|---:|---:|---:|
| 1.27.4 | 0.161 | 2.702 | 0.237 | 0.187 | Unsupported | Unsupported |
| 1.27.5 | 0.164 | 2.786 | 0.238 | 0.184 | Unsupported | Unsupported |
| November 23 | 0.173 | 0.160 | 0.228 | 0.157 | 2.778 | 0.162 |
| December 7 | 0.155 | 0.161 | 0.237 | 0.156 | 2.719 | 0.158 |
| December 10 | 0.156 | 0.164 | 0.225 | 0.157 | 0.159 | 0.176 |

Normal runtime settings on this hardware recovered the flag-only decoder
with the November 23 fix. Forcing the older fallback brought the slowdown
back on November 23 and December 7. It stayed absent on December 10 with
the fallback and with SHA-NI still enabled. On the two release builds,
either disabling SHA-NI or disabling async preemption avoided the severe
slowdown. These results support a preemption and vector-state interaction
with the SHA-NI path on this host. The hardware counters needed to distinguish
transition costs, false dependencies, and other microarchitectural effects
were unavailable. [Raw samples](webster.csv) · [JSONL](webster.jsonl) ·
[All 74 cells and ranges](WEBSTER.md) · [Archive hashes](webster-sha256.txt) ·
[Counter probe](perf-probe.txt)

### Same-compiler runtime control

The three December 10 commits changed four runtime files. Rebuilding the
December 10 compiler's Padat binary with those files overlaid from the
pre-series parent held code generation constant. With XSAVEC forced off,
flag-only Webster decoding took 2.485 s before the series and 0.151 s
after it. With XSAVEC enabled, those medians were 0.156 s and 0.152 s.
All four medians use ten byte- and SHA-256-verified trials. This isolates
the fallback improvement to the runtime changes. [Runtime-control samples](runtime-control/webster.csv)

Overlaying only the immediate parent's runtime files for CL 872284 gave
2.575 s before that change and 0.153 s after it with XSAVEC forced off.
The normal paths were 0.161 s and 0.166 s in the same batch. This isolates
the primary recovery to the narrow restore when the saved upper bits are
zero. The earlier save-side cleanup alone left the severe slowdown on
this host. [Immediate-parent samples](runtime-control/immediate-parent/webster.csv)

## Decode profiles

SHA-NI accounted for 17.09% of flat CPU samples in the Go 1.27.4 default
build, 68.46% with that release's flag-only build, and 19.05% with the
December 10 flag-only build. The in-process benchmark amortizes CLI startup
and writes to `io.Discard`. It still verifies the archive and should be
compared separately from the CLI measurements.

On the December 10 toolchain, the focused profile benchmark took
149.91 ms per Webster restore with the flag only and 176.63 ms with the
original rANS prototype. That profile run is a hotspot diagnostic.
The repeated microbenchmark and corpus trials measure the kernel's effect.
[CPU profiles and summaries](profiles/)

## Webster compatibility

All 28 builds produced the same Webster archive with default CPU settings
and with AVX2 disabled. The 56 encode/decode checks and 140 cross-build
decodes preserved the original bytes and SHA-256. The cross-build matrix
uses the default build of each of the five toolchains as the encoder and
every build as the decoder. [Compatibility samples and hashes](compat.csv)

## Isolated kernels

On Go 1.27.4 flag-only, the standalone 64 MiB SHA-256 median was 43.01 ms.
The same digest after a preemptible scalar fill took 4,718.56 ms including
the fill. On December 10 flag-only, those medians were 43.61 ms and
122.57 ms. Both paths validate the digest. This reproduces the dependence
on work preceding the hash independently of the Padat decoder.

| December 10 microbenchmark | Flag only | Original SIMD kernel |
|---|---:|---:|
| Bucket reject | 10.19 ns | 10.73 ns |
| Bucket verify | 31.70 ns | 28.66 ns |
| Decode 256 KiB of word rANS | 0.588 ms | 1.226 ms |

Each cell is the median of ten runs. The bucket result depends on whether
fingerprint checks eliminate the candidate or scalar verification follows.
Word rANS takes about 2.08 times as long in the isolated prototype. Its
unchanged SHA-256 path cannot explain that microbenchmark result.
[Microbenchmark samples](micro.csv) · [Kernel assembly](asm/dec10-combined.txt) ·
[Follow-up experiment designs](EXPERIMENTS.md)

## Held-out corpus

All 42 files passed five trials per build, in both directions. All toolchains
and variants produced identical archives per input. The stored total was
6,231,784 bytes from 26,046,433 bytes, or 23.93%.

| December 10 build | Encode MiB/s | Decode MiB/s | Peak encode RSS, MiB | Peak decode RSS, MiB |
|---|---:|---:|---:|---:|
| Default | 34.58 | 135.57 | 11.90 | 5.40 |
| Flag only | 34.52 | 131.44 | 11.84 | 5.34 |
| Bucket | 33.78 | 136.35 | 11.84 | 5.34 |
| rANS | 34.46 | 122.79 | 11.72 | 5.34 |
| Combined | 34.32 | 122.34 | 11.72 | 5.34 |
| No stable SIMD | 34.31 | 137.99 | 12.09 | 5.40 |

Throughput sums the per-file median wall times. RSS is the largest per-file
median peak. Relative to the flag-only control, the bucket prototype encoded
2.2% slower and the rANS prototype decoded 6.6% slower. The bucket patch
leaves the decode algorithm unchanged and produces identical bytes. Its
decode timing difference does not establish a decoding improvement.
On Go 1.27.4, the held-out flag-only build encoded at 22.41 MiB/s versus
31.58 MiB/s for its default build. Their aggregate decode rates were
133.49 and 132.50 MiB/s, respectively. The large Webster decode regression
does not represent every workload.
[Held-out samples](corpus-heldout.csv) · [JSONL](corpus-heldout.jsonl)

## Silesia

All 12 files passed five trials per build, in both directions. Each file
produced one identical archive across all five toolchains and 28 builds.
The stored total was 62,509,424 bytes from 211,938,580 bytes, or 29.49%.

| Toolchain and build | Encode MiB/s | Decode MiB/s | Peak encode RSS, MiB | Peak decode RSS, MiB |
|---|---:|---:|---:|---:|
| Go 1.27.4 default | 38.61 | 190.27 | 13.45 | 6.51 |
| Go 1.27.4 flag only | 21.49 | 38.77 | 13.32 | 6.51 |
| Go 1.27.5 default | 38.41 | 208.96 | 13.45 | 6.51 |
| Go 1.27.5 flag only | 20.82 | 40.66 | 13.57 | 6.51 |
| November 23 flag only | 42.32 | 199.34 | 13.33 | 6.33 |
| December 7 flag only | 43.26 | 199.37 | 13.45 | 6.52 |
| December 10 default | 44.25 | 219.79 | 13.40 | 6.27 |
| December 10 flag only | 43.94 | 205.01 | 13.46 | 6.21 |
| December 10 bucket | 43.92 | 190.81 | 13.34 | 6.34 |
| December 10 rANS | 43.68 | 180.88 | 13.22 | 6.34 |
| December 10 combined | 43.29 | 173.32 | 13.22 | 6.47 |
| December 10 no stable SIMD | 43.38 | 214.24 | 13.63 | 6.40 |

Relative to December 10 flag-only, bucket encoding changed by less than 0.1%.
The rANS and combined builds decoded 11.8% and 15.5% slower, respectively.
The major flag-only regression seen on Go 1.27 disappeared on the
development snapshots. The default and flag-only December 10 aggregates
still differ. These are paired comparisons within this rerun.
[Silesia samples](corpus-silesia.csv) · [JSONL](corpus-silesia.jsonl) ·
[Complete aggregate and microbenchmark tables](SAMPLES.md)

## Decision

Production remains scalar. The runtime changes recover the flag-only
regression, and neither original SIMD kernel established a consistent
corpus-level benefit. The follow-up rANS packing change reduced the
prototype's overhead while leaving scalar materially faster.
[Follow-up results](EXPERIMENTS.md)

## Reproduce

Use a native Linux AMD64 host with AVX2, SHA-NI, and, for normal versus fallback
comparisons, XSAVEC. The test machine exposes AVX-512, AVX2, SHA-NI, and XSAVEC
to a Linux KVM guest on an Intel Xeon Platinum 8573C. Use an available CPU from
`taskset -pc $$`. The harness needs Bash, Git, GNU patch, binutils, util-linux,
and Python 3.11 or newer. Run the phases serially without build or profiling jobs on
the measured CPU. Use a release Go 1.27.5 installation as the bootstrap and
verify its archive against the checksum published at [go.dev/dl](https://go.dev/dl/).

```bash
# Run from the Padat tree containing the harness.
repo=$(pwd)
scratch=$(mktemp -d)
out="$repo/results/simd-upstream"
go1274=/absolute/path/to/go1.27.4/bin/go
go1275=/absolute/path/to/go1.27.5/bin/go
bootstrap=$(dirname "$(dirname "$go1275")")

for item in nov:29d9d6662baca06e3441a1563193e12e27b96869 \
            dec7:9c9a26eb293a1eb9b79953df929262df6806cd2e \
            dec10:871633803c7abdaeb256f398004618734bf8e04a; do
  label=${item%:*}
  dir="$scratch/go-$label"
  git init -q "$dir"
  git -C "$dir" fetch --depth=1 https://go.googlesource.com/go "${item#*:}"
  git -C "$dir" checkout --detach FETCH_HEAD
  (cd "$dir/src" && env -u GOEXPERIMENT -u GOROOT GOENV=off \
    GOTOOLCHAIN=local CGO_ENABLED=0 GOROOT_BOOTSTRAP="$bootstrap" ./make.bash)
done
scripts/build-simd-upstream.sh "$repo" "$scratch/build" "$out" \
  "go1274=$go1274" "go1275=$go1275" "nov=$scratch/go-nov/bin/go" \
  "dec7=$scratch/go-dec7/bin/go" "dec10=$scratch/go-dec10/bin/go"

cpu=2
silesia=/absolute/path/to/silesia
heldout=/absolute/path/to/grouped-heldout
webster="$silesia/webster"
GOMAXPROCS=1 taskset -c "$cpu" "$scratch/build/bin/go1274-default" \
  compress "$webster" --mode balanced --workers 1 --seed 42 -o "$scratch/webster.pdt"

common=(--bin "$scratch/build/bin" --out "$out" --cpu "$cpu" \
        --labels go1274 go1275 nov dec7 dec10)
python3 scripts/run-simd-upstream.py webster "${common[@]}" \
  --original "$webster" --archive "$scratch/webster.pdt" --repeat 10
python3 scripts/run-simd-upstream.py compat "${common[@]}" \
  --original "$webster" --archive "$scratch/webster.pdt"
python3 scripts/run-simd-upstream.py webster --bin "$scratch/build/bin" \
  --out "$out/kernel-fallback" --cpu "$cpu" --labels dec10 \
  --variants flag bucket rans combined --diagnostics default avx2-off \
  --original "$webster" --archive "$scratch/webster.pdt" --repeat 10
python3 scripts/run-simd-upstream.py micro "${common[@]}" \
  --original "$webster" --repeat 10
for corpus in "$silesia" "$heldout"; do
  python3 scripts/run-simd-upstream.py corpus "${common[@]}" --corpus "$corpus" --repeat 5
done
python3 scripts/summarize-simd-upstream.py "$out" > "$out/SAMPLES.md"
```

Silesia contains 12 inputs and the historical held-out tree contains 42 inputs
grouped as Canterbury, independent, real-world, synthetic, and telemetry.
The five toolchains produce 28 builds, including the three explicit
`nosimdstable` controls. The [build logs](build/) include test output and
Go build metadata for each build.
Each timed restore passes PADT decoding and then external byte comparison and
SHA-256. Allocation measurements use separate untimed CLI calls with
`--stats`. The lightweight Go timing process records child wall and CPU
times and Linux peak RSS. Timing includes process startup and output I/O.
Throughput uses MiB/s. The in-memory tests measure candidate rejection, candidate verification,
word rANS, SHA-256, and a preemptible scalar fill followed by SHA-256.
The SHA, bucket, and word rANS benchmarks run in separate test processes.
An exploratory run put them in one process. It was discarded because the
long scalar fill in the SHA diagnostic can trigger the same preemption
state changes being studied.
Compare bucket and rANS against the flag-only control from the same toolchain.
The AVX2-off and SHA-off runs are diagnostics. They preserve the encoded data,
SHA-256 algorithm, and archive checks.

To profile decoding, run the frozen test binary against the same Webster
archive. Use the same command for the normal, flag-only, and kernel binaries.

```bash
name=dec10-flag
GODEBUG= GOMAXPROCS=1 PADAT_PROFILE_ARCHIVE="$scratch/webster.pdt" \
  taskset -c "$cpu" "$scratch/build/bin/$name.test" -test.run='^$' \
  -test.bench='^BenchmarkDecodeArchive$' -test.benchtime=2s -test.benchmem \
  -test.cpuprofile="$out/$name.cpu"
"$scratch/go-dec10/bin/go" tool pprof -top "$out/$name.cpu"
```

On a host that permits access to hardware events, collect counters separately
from the timing trials.

```bash
GODEBUG= GOMAXPROCS=1 PADAT_STUDY_ORIGINAL="$webster" \
  taskset -c "$cpu" perf stat -r 10 -e cycles,instructions,branches,branch-misses,cache-misses \
  "$scratch/build/bin/dec10-rans.test" -test.run='^$' \
  -test.bench='^BenchmarkStudyWordANS$' -test.benchtime=1s
```

For precise attribution of the December fallback sequence, repeat the Webster
experiment on `62657d689773e42ce5f54efae41a4007f68586d6`,
`d94d154569bfc4ee93e8f13511bc6616c42fbf7a`,
`94c88c80acf9cfac3682e710a5d6404971e86ab8`, and `8716338`,
with the default runtime and `GODEBUG=cpu.xsavec=off`. The first commit is the
immediate parent of the series. The four changed runtime files also permit an
isolated pre-series comparison with the final compiler held constant.

```bash
parent=62657d689773e42ce5f54efae41a4007f68586d6
git -C "$scratch/go-dec10" fetch --depth=1 https://go.googlesource.com/go "$parent"
git -C "$scratch/go-dec10" worktree add --detach "$scratch/go-pre-fallback" "$parent"
python3 - "$scratch" <<'PY'
import json
from pathlib import Path
import sys
root = Path(sys.argv[1])
names = ("mkpreempt.go", "preempt_amd64.go", "preempt_amd64.s", "preempt_xsave_amd64.go")
files = {str(root / "go-dec10/src/runtime" / name):
         str(root / "go-pre-fallback/src/runtime" / name) for name in names}
(root / "pre-fallback-overlay.json").write_text(json.dumps({"Replace": files}))
PY
git -C "$repo" worktree add --detach "$scratch/padat" 143cb02594e11488a3ed6475aa765543e554fbd7
(
  cd "$scratch/padat"
  export GOENV=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
  for variant in default flag; do
    experiment=
    if [[ "$variant" == flag ]]; then experiment=simd; fi
    GOEXPERIMENT=$experiment "$scratch/go-dec10/bin/go" build -trimpath -buildvcs=false \
      -overlay "$scratch/pre-fallback-overlay.json" \
      -o "$scratch/build/bin/pre-fallback-$variant" ./cmd/padat
  done
)
python3 scripts/run-simd-upstream.py webster --bin "$scratch/build/bin" \
  --out "$out/runtime-control" --cpu "$cpu" --original "$webster" \
  --archive "$scratch/webster.pdt" --labels pre-fallback dec10 \
  --variants default flag --diagnostics default xsavec-off --repeat 10
```

For the compiler boundary change, the immediate parent is
`c34284f7e0aba31eea70e463536845b9627b0919`. Build the supplied
`wide_probe.go.txt` (copied to a `.go` file) with `GOEXPERIMENT=simd`,
then inspect `main.wideThenScalar` with `objdump -d`.
