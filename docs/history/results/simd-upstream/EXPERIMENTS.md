# Follow-up SIMD kernel experiments

The historical patches remain intact. These probes layer single changes onto
them in temporary trees. They use the December 10 toolchain and compare to
its flag-only and matching original-kernel binaries.

| Probe | Hypothesis | Controls |
|---|---|---|
| Bucket fingerprint only | Keep the mask as a cheap rejection stage. The unchanged scalar distance and duplicate checks can process survivors without duplicating those checks in the vector lanes | Flag-only scalar lookup and historical bucket SIMD |
| rANS register packing | Build the four-entry model vector with explicit lane insertions. This trades a serial insertion chain for the four stack stores and vector reload emitted for the array in the historical kernel | Flag-only scalar decoder and historical word rANS SIMD |

The bucket microbenchmark has separate reject and verify cases. The verify
case passes the vector mask and measures scalar word comparison and LCP work
as well. For rANS, the original disassembly shows four vector-to-scalar lane
extractions, four scalar indexed transition-table loads, a packed multiply
and add, and stack stores followed by a vector reload. The refill adds
a mask extraction, shuffle-table lookup, byte shuffle and dependent cursor
advance. Explicit insertion changes model packing. Table indexing and refill
dependencies stay in place. See the
[December 10 combined disassembly](asm/dec10-combined.txt).

## Results

Each kernel cell uses ten runs. Held-out throughput uses five trials per
file across the 42-file corpus. Compare these values within this follow-up
batch. Every build produced the same held-out archive bytes.

| Build | Bucket reject, ns | Bucket verify, ns | Word rANS, ms | Held-out encode MiB/s | Held-out decode MiB/s |
|---|---:|---:|---:|---:|---:|
| Flag only | 9.47 | 25.36 | 0.540 | 37.09 | 146.88 |
| Original bucket | 10.21 | 27.98 | 0.537 | 37.39 | 148.88 |
| Fingerprint only | 10.15 | 26.80 | 0.545 | 37.43 | 148.44 |
| Original rANS | 9.43 | 25.29 | 1.191 | 37.34 | 131.70 |
| rANS register packing | 9.56 | 25.51 | 0.886 | 37.32 | 138.82 |

The fingerprint-only mask reduced verification time relative to the
original bucket prototype. It still took more time than the scalar
control in both lookup cases. Its held-out encoding gain was below 1%
relative to flag-only. The original bucket prototype encoded slower
in the first held-out batch and tied on Silesia. Keep the scalar lookup in production.

Register packing reduced the original rANS microbenchmark time by 25.6%
and improved held-out decoding throughput by 5.4%. The revised kernel
still took 1.64 times as long as scalar in memory and decoded 5.5% slower
on the held-out corpus. In the revised assembly, `vpinsrd` replaces the
four model stores and vector reload. The four indexed table accesses,
lane extractions, and refill dependencies remain. Keep scalar rANS in production.
[Follow-up samples and ranges](experiments/SAMPLES.md) ·
[Register-packing disassembly](asm/dec10-rans-register-pack.txt) ·
[Encoding profiles](profiles/) · [Test and build logs](build/)

With the original December 10 rANS build, the fixed Webster decode took
0.176 s with AVX2 enabled and 0.154 s with AVX2 disabled. The flag-only
control took 0.154 s and 0.156 s under the same settings. Each number is
a ten-trial median. SHA-NI remained enabled and all restores passed the
same integrity checks. [AVX2 fallback samples](kernel-fallback/webster.csv)

## Reproduction

Use the `repo`, `scratch`, `out`, `webster`, and `cpu` variables from the
[study reproduction](README.md). Build the alternatives after the initial
configuration has been measured.

```bash
revision=143cb02594e11488a3ed6475aa765543e554fbd7
go="$scratch/go-dec10/bin/go"
export GOENV=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0
for spec in bucket:bucket-fingerprint-only rans:rans-register-pack; do
  original=${spec%:*}
  experiment=${spec#*:}
  mkdir -p "$scratch/$experiment"
  git -C "$repo" archive "$revision" | tar -x -C "$scratch/$experiment"
  (
    cd "$scratch/$experiment"
    patch --batch --fuzz=0 -p0 < "$out/../simd/$original.patch"
    patch --batch --fuzz=0 -p0 < "$out/$experiment.patch"
    cp "$out/kernels_test.go.txt" simd_study_test.go
    export GOEXPERIMENT=simd
    "$go" test -count=1 ./...
    "$go" test -c -trimpath -o "$scratch/build/bin/dec10-$experiment.test" .
    "$go" build -trimpath -buildvcs=false -o "$scratch/build/bin/dec10-$experiment" ./cmd/padat
  ) > "$out/build/dec10-$experiment.txt" 2>&1
done
python3 scripts/run-simd-upstream.py micro --bin "$scratch/build/bin" \
  --out "$out/experiments" --cpu "$cpu" --labels dec10 --original "$webster" \
  --variants flag bucket bucket-fingerprint-only rans rans-register-pack \
  --bench '^BenchmarkStudy(Bucket|WordANS)' --repeat 10
python3 scripts/run-simd-upstream.py corpus --bin "$scratch/build/bin" \
  --out "$out/experiments" --cpu "$cpu" --labels dec10 --corpus "$heldout" \
  --variants flag bucket bucket-fingerprint-only rans rans-register-pack \
  --repeat 5
```
