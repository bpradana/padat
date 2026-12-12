# Resource-constrained optimization

> Historical development measurements. Reproduction commands in this file apply to the original build and format. See [Redesign](REDESIGN.md) for the current codec.

The immutable control is commit `6900a1e99e231defe9210ff03556a97b302cfee0`. A buildable source snapshot, single-worker baseline, and separate profiles are checked in. The control's encoder and decoder both use PADT v1. [Source snapshot](results/optimization/baseline-source.tar.gz) · [Baseline run](results/optimization/frozen-silesia.md)

## Outcome

All five rows below use the same balanced configuration with one worker. The paired results come from the rotated Silesia benchmark.

| Metric | Published baseline | Paired control | Current | Target | Stretch |
|---|---:|---:|---:|---:|---:|
| Stored size | 29.61% | 29.61% | **29.61%** | <27% | <25% |
| Encode throughput | 32.85 MiB/s | 33.97 MiB/s | **37.14 MiB/s** | >50 | >100 |
| Decode throughput | 220.11 MiB/s | 200.25 MiB/s | **225.20 MiB/s** | >300 | >500 |
| Peak encode RSS | 22.0 MiB | 21.6 MiB | **16.9 MiB** | <24 MiB | <20 MiB |
| Peak decode RSS | 9.6 MiB | 10.2 MiB | **10.2 MiB** | <12 MiB | <8 MiB |

Relative to the paired control, encoding gained 3.17 MiB/s (9.3%), decoding gained 24.95 MiB/s (12.5%), and peak encode RSS fell 4.7 MiB (about 22%). The archive stayed at 62,746,953 bytes. The three raw repetition totals for Padat span 35.88–36.86 MiB/s encoding and 194.07–241.04 MiB/s decoding when the same repetition index is aggregated across files. The headline sums the median time independently for each file. Decode variation is substantial, including in the control. The two peak RSS targets and stretch encode RSS target were met. [Final results](results/optimization/final-silesia.md) · [Raw samples](results/optimization/final-silesia.json)

### Competitive comparison

In the full reference matrix, constrained Zstandard CLI level 8 used 24.6 MiB peak encode RSS and stored 29.52% at 51.74 MiB/s encoding and 606.65 MiB/s decoding. The separate `--single-thread` comparison removes the extra buffering used by `-T1`: the 1 MiB-window level 8 setting stored 29.57% (69,040 bytes fewer than Padat), encoded at 50.30 MiB/s, decoded at 604.78 MiB/s, and peaked at 9.7 MiB RSS in both directions. Padat's row in that same comparison measured 36.39/213.19 MiB/s and 17.0/9.7 MiB RSS. The serial Zstandard result dominates Padat on aggregate Silesia across the five metrics. The 512 KiB references had lower encode RSS and higher speed with larger archives. [Serial comparison](results/optimization/serial-zstd.md) · [Serial Pareto plot](results/optimization/serial-zstd-pareto.png)

The pure-Go klauspost better setting with a 1 MiB window stored 31.01% at 85.87/462.82 MiB/s and 10.9/10.2 MiB peak RSS. Padat was 2,981,655 bytes smaller at higher encode RSS and lower throughput. This is a density trade-off within the measured Go settings. Across individual Silesia files and all measured references, Padat stayed on the five-dimensional frontier for `mr`, `sao`, and `x-ray`. The predictor particularly helps on the two medical images. [Full reference Pareto plot](results/optimization/silesia-pareto.png)

No tested file changed archive size relative to the control across all 12 Silesia files and 42 held-out files. The independent text and source group improved from 35.00 to 38.13 MiB/s encoding and 147.43 to 201.41 MiB/s decoding. Canterbury encoding fell from 20.31 to 20.05 MiB/s. Generated telemetry went from 40.33 to 42.33 MiB/s encoding and from 195.58 to 190.75 MiB/s decoding. The small float32 fixture had a larger per-file decode regression. Startup and I/O materially affect these small-input timings. The slowest Silesia encode was `sao` at 17.03 MiB/s. [Held-out results](results/optimization/final-heldout.md) · [Silesia per-file results](results/optimization/per-file.md) · [Held-out per-file results](results/optimization/per-file-heldout.md)

The mixed 64 MiB stream had median encode times of 0.433 s and 0.326 s for the control and current build, respectively. The median first encode byte arrived at 2.12 ms and 1.67 ms. The 2 GiB stream round-tripped exactly at one worker, with 10.52 s encoding and 4.35 s decoding including pipe I/O and verification. The child peak metric was 16.2 MiB on both the 64 MiB and 2 GiB runs. This includes the launcher’s memory high-water floor. In the 128 MiB synthetic probe, median encode times were 0.739 s, 0.655 s, and 0.691 s at one, two, and four workers. Decode remains single-worker. These are bounded-memory and scaling observations on one mixed workload. [Startup samples](results/optimization/stream64.json) · [Long stream](results/optimization/stream2048.json) · [Worker samples](results/optimization/worker-scaling.json)

All accepted changes retain PADT v1 semantics. The wire format and checksum coverage are unchanged. Standard-library SHA hardware acceleration was active on the measured host. The codec added no custom SIMD path or native dependency.

## Profiles and approaches

The control's mixed-input CPU profile attributed 44.4% of encoding samples to rolling lookup and 21.4% to index insertion, including callees. The allocation profile found transient buffers in predictive planes and standalone entropy candidates. The decode profile attributed 26.5% of self time to dictionary execution and about 25% of cumulative time to word rANS. SHA-256 and copying took 14.1% and 11.8% of self time, respectively. Checksums were kept intact. [Encode profile](results/optimization/baseline-EncodeCorpus.txt) · [Decode profile](results/optimization/baseline-DecodeArchive.txt)

| Experiment | Hypothesis and measured decision |
|---|---|
| Bounded 5- and 8-byte buckets | Adjacent candidates reduce dependent reads and carry a secondary long match. Sparse prefix reconstruction did not compensate for rebuilding the block-local index. Silesia stored 30.21% at 23.18 MiB/s versus the control's 29.61% at 29.15 MiB/s in that run. Peak encoding RSS dropped to 13.6 MiB. Kept the rolling chain. [Ablation](results/optimization/bucket-silesia.md) |
| Adaptive skip after literal misses | Skipping absent matches reduces lookup count, but some skipped positions would start useful matches. The trial added 18,281 stored bytes and measured 28.40 versus 29.97 MiB/s encoding. Removed the trial. [Ablation](results/optimization/adaptive-search-silesia.md) |
| Conditional recent-distance price | The previous offset was checked only when a short match would otherwise spend at least 13 low bits. Silesia saved 20,732 bytes, about 0.01 percentage points, with a small timing difference. The gain did not justify another parsing rule. [Ablation](results/optimization/price-silesia.md) |
| Compact exact-sized link ring | Avoiding power-of-two rounding saved 1.5 MiB of peak RSS and preserved the output. Explicit wrap on lookups reduced encoding from 32.38 to 28.04 MiB/s in the paired run. Kept power-of-two addressing. [Ablation](results/optimization/compact-ring-silesia.md) |
| Fast five-byte index insertion | A bounded kernel loads the five-byte key with one checked machine-word load, handles position epochs outside the bulk loop, and preserves the ordered updates to the head and link tables. The exact archives were unchanged. The paired run improved encoding from 34.61 to 37.83 MiB/s with equal peak encode RSS. Kept this path. [Ablation](results/optimization/epoch-index-silesia.md) |
| Larger windows and adaptive budget | The 768 KiB setting improved Silesia storage by 0.15 points, with encoding at 35.26 versus 37.80 MiB/s for the default. At 1 MiB and depth 12, storage fell to 29.10%, encoding fell to 28.85 MiB/s, and RSS reached 22.4 MiB. The default stays at 512 KiB. [Ablation](results/optimization/window-silesia.md) |
| Word rANS without refill branches | Selecting the refill by masks avoided branches but extended the serial dependency through the shared input word. The mixed-archive medians were worse. Kept the existing refill loop. [Ablation](results/optimization/refill-ablation.txt) |
| Direct-frequency rANS transition entries | Store the actual 12-bit frequency. Single-symbol lanes already exit through their own checked path. This removes an addition from each transition without changing the wire representation. Kept in the combined decoder. |
| Batch distance preprocessing | A separate pass modestly sped up the mixed-memory decode trial but allocated about 0.39 MB more per operation. The production executor continues consuming offsets in place. [Ablation](results/optimization/batch-decode-ablation.txt) |
| Direct decode into history ring | Reserving more ring space let the decoder commit complete blocks without copying. The mixed trial was nearly flat on speed and allocated about 0.79 MB more per operation. Kept the existing bounded decoded-history layout. [Ablation](results/optimization/direct-history-ablation.txt) |
| Short-copy history path | Use the checked fixed-width copy for short matches wholly inside either history slice or the current output. Keep a separate path for matches that span the history wrap or overlap output. The interleaved in-memory samples improved. Kept in the combined decoder. [Ablation](results/optimization/history-copy-ablation.txt) |
| Exact rANS encoder reciprocals | An exact multiply-and-shift removed the correction branch and produced the same mixed archive. The alternating encode samples were close while this change increased table complexity. Kept the established encoder arithmetic. [Ablation](results/optimization/reciprocal-ablation.txt) |
| Entropy candidate screening and owned scratch | Use a sample with an 8% margin before modeling raw bytes or first differences that are unlikely to beat an existing frame. A full search remains available. Reuse predictor payloads and entropy buffers owned by the block slot. The initial gate preserved every Silesia size. The combined run reduced peak encode RSS from 22.5 to 16.7 MiB while storing exactly the same bytes. Kept subject to held-out evaluation. [Gate](results/optimization/gate-silesia.md) · [Combined](results/optimization/combined-silesia.md) |

The early ablations were screening runs. Some ran on different pinned cores during development, and the unrotated runner sometimes favored the later codec's decode results. Use the rotated, serial final run for release comparisons. No throughput claims are based on emulation.

## Remaining bottlenecks

The final profiles still attribute about 50% of encoder samples to rolling lookup and 24% to index insertion. The in-memory encode benchmark reduced allocated bytes from 66.77 MB to 15.58 MB per operation and allocation calls from 1,033 to 339 (medians). Allocation traffic and process RSS are reported separately. The dictionary executor and word rANS still account for much of decode time, and SHA-256 accounted for about 16% of the final decode samples. The compiler diagnostic identifies remaining bounds checks in the hot loops. Hardware cache- and branch-miss counts were unavailable. An alternating native amd64 build comparison measured worse results with `GOAMD64=v3` on this host, so the default compiler target is retained. No performance measurements used emulation. [Native build ablation](results/optimization/amd64-ablation.txt) [Final encoder profile](results/optimization/final-EncodeCorpus.txt) · [Final decoder profile](results/optimization/final-DecodeArchive.txt) · [Bounds checks](results/optimization/bounds-checks.txt)

## Validation

Go tests, vet, the race detector, and six bounded fuzz runs passed. The prior and current builds decode each other’s PADT archives. Archived PADT feature variants also passed verification, and the test fixture encoded identically with one and four workers and on Linux amd64, arm64, and 386. The cross-architecture tests ran under emulation. [Go validation](results/optimization/verification-go.txt) · [Compatibility validation](results/optimization/verification-compatibility.txt)

The resource matrix includes LZ4, gzip, Brotli, and XZ. The earlier ZPAQ measurements remain indexed under [Benchmarks](BENCHMARKS.md). ZPAQ was unavailable in the current tool environment and was excluded from the new runs.

## Reproduce

The codec is dependency-free. Build the benchmark-only Go reference separately. Its module pins `klauspost/compress` v1.18.2 and runs Zstandard with one worker, low-memory options, and a 1 MiB window. The primary Zstandard CLI rows use a 1 MiB window, bounded hash and chain tables, and a 4 MiB decoder limit. The supplemental serial matrix gives 512 KiB and 1 MiB configurations a single thread for both I/O and compression. The CLI's codec limits and measured process RSS are separate quantities.

```sh
mkdir -p bin
go build -buildvcs=false -trimpath -o bin/padat ./cmd/padat
(cd tools/benchmark-reference && CGO_ENABLED=0 go build -buildvcs=false -trimpath -o ../../bin/padat-klauspost .)
export PATH="$PWD/bin:$PATH" GOMAXPROCS=1
scripts/prepare-datasets.sh datasets
scripts/generate-optimization-data.py datasets/telemetry

old_src=$(mktemp -d)
tar -xzf results/optimization/baseline-source.tar.gz -C "$old_src"
(cd "$old_src" && go build -buildvcs=false -trimpath -o /tmp/padat-optimization-baseline ./cmd/padat)
taskset -c 2 bin/padat benchmark datasets/silesia --matrix resource --jobs 1 --repeat 3 \
  --baseline /tmp/padat-optimization-baseline --out results/optimization/reproduced-silesia
taskset -c 2 bin/padat benchmark datasets/silesia --matrix resource-serial \
  --jobs 1 --repeat 3 --out results/optimization/reproduced-serial

stage=$(mktemp -d)
for group in independent canterbury synthetic real-world telemetry; do
  cp -a "datasets/$group" "$stage/$group"
done
taskset -c 2 bin/padat benchmark "$stage" --matrix resource --jobs 1 --repeat 3 \
  --baseline /tmp/padat-optimization-baseline --out results/optimization/reproduced-heldout
scripts/plot-compression.py results/optimization/reproduced-silesia.json results/optimization/reproduced-pareto.png
```

Use a CPU available to the process. The measured host used Go 1.25.5, Zstandard CLI 1.5.7, and an Intel Xeon Platinum 8573C. The benchmark measures child processes against regular input and output files and verifies each output by bytes and SHA-256. It rotates codec order across files in a fixed schedule. The JSON report contains each repetition's wall time, CPU time, and RSS. Medians use per-file wall times, and peak RSS is the maximum observed process value. Timing includes process startup and file I/O.

The streaming probe deliberately uses pipes and measures the first stdout byte, which on encode belongs to the member header. Its encode and decode wall times include pipe I/O and verification traffic. Peak RSS and CPU time come from the child process wait record. Linux can retain the launcher’s pre-exec RSS high-water floor in that record. Each output is fully compared and checked against SHA-256. The separate 64 MiB startup, 128 MiB worker-scaling, and 2 GiB stream tests are supplemental observations. Use the regular-file benchmark for codec rankings.

```sh
taskset -c 2 scripts/probe-streaming.py /tmp/padat-optimization-baseline bin/padat \
  --mib 64 --workers 1 --repeat 3 > results/optimization/reproduced-stream64.json
taskset -c 0-3 scripts/probe-streaming.py bin/padat \
  --mib 128 --workers 1 2 4 --repeat 3 > results/optimization/reproduced-workers.json
taskset -c 2 scripts/probe-streaming.py bin/padat \
  --mib 2048 --workers 1 > results/optimization/reproduced-stream2048.json
```

### Independent profiles

Use regular-file corpus excerpts to avoid profiling the fixture generator. The decoder benchmark reads an already-encoded archive and performs no encoding in the timed loop. Run the same commands in the frozen source tree with the frozen encoder to reproduce the control.

```sh
sample=$(mktemp -d)
cat datasets/silesia/dickens datasets/silesia/mr datasets/silesia/sao datasets/silesia/xml > "$sample/input"
bin/padat compress "$sample/input" --workers 1 -o "$sample/archive.pdt"
go test -c -o "$sample/padat.test" .
export PADAT_PROFILE_INPUT="$sample/input" PADAT_PROFILE_ARCHIVE="$sample/archive.pdt"
for test in EncodeCorpus DecodeArchive; do
  GOMAXPROCS=1 taskset -c 2 "$sample/padat.test" -test.run '^$' -test.bench "^Benchmark${test}$" \
    -test.benchtime=800ms -test.count=3 -test.benchmem \
    -test.cpuprofile="$sample/$test.cpu" -test.memprofile="$sample/$test.mem"
  go tool pprof -top "$sample/padat.test" "$sample/$test.cpu"
  go tool pprof -top -alloc_space "$sample/padat.test" "$sample/$test.mem"
done
```
