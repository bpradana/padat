# Benchmarks

## Latest Rust results

The compact matcher raised single-worker balanced Silesia encoding from
**81.68 to 108.39 MiB/s** with byte-identical archives at **40.43% stored**.
On a separate 128 MiB fixture of consecutive identical frames, opt-in
`--deduplicate` cut the archive from **128 MiB to 515 KiB** and raised
encoding from **54.78 to 1,178.25 MiB/s**. The codec verified CRC-32C and
SHA-256 in all trials. The [paired report](measurements/repeat/README.md)
has per-file samples, decode timings, memory usage and reproduction commands.

## Historical Rust rewrite comparison

See [measured results](measurements/SUMMARY.md) and
[raw per-file trials](measurements/paired.jsonl).

Rust balanced encoded Silesia at **81.56 MiB/s** with one worker versus
**35.72 MiB/s** for Go. Peak encoding RSS fell from **15.12 to 5.36 MiB**.
Stored size rose from **29.07% to 40.43%**, and single-worker decoding fell
from **177.09 to 160.33 MiB/s**. Four Rust workers reached **120.60 MiB/s**
encoding and **235.29 MiB/s** decoding. The four-worker configuration did
not improve the held-out aggregate. High mode reduced Silesia stored size to
**37.03%** at **56.95 MiB/s** encoding.

The exact word fixtures stored 404 and 532 bytes per 8 MiB input. The Go
control stored 1,515 and 2,027 bytes. The target of 100× corpus throughput
remains unmet.

## Method

The comparison uses the frozen Go control from the final pre-rewrite source.
The Go binary used development revision `871633803c7a`. PADATv1 uses
Rust 1.100.1 with the locked dependency graph and the release profile.
Both executables keep CRC-32C and SHA-256 enabled.

The process-level harness rotates variants per file and trial. It verifies
every restored byte and the SHA-256 from each external decode. Single-worker
runs use logical CPU 2. The four-worker Rust configuration uses CPUs 1–4
and applies the worker count during both encoding and decoding. Compare
single-worker runs for equal worker budgets. The test machine is a Linux
AMD64 guest on an Intel Xeon Platinum 8573C.

Silesia has 12 files. The separate held-out tree has 42 files from Canterbury,
independent source and text, real-world samples, synthetic data, and telemetry.
The two word-sequence fixtures are separate generated workloads. Each file
and configuration has five repetitions. Aggregate throughput divides total
input bytes by the sum of per-file median elapsed times. RSS is the largest
per-file median process peak. Raw samples retain wall time, CPU time, archive
hashes, and input hashes.

## Reproduce

Use the pinned Go development toolchain to rebuild the baseline and the
historical Linux timer when CPU time and RSS are needed. The Rust comparison
itself can also report wall time directly when you omit `--timer`.

```sh
work=$(mktemp -d)
GO=/absolute/path/to/pinned/go/bin/go
SILESIA=/absolute/path/to/silesia
HELDOUT=/absolute/path/to/grouped-heldout
mkdir "$work/go"
tar -xzf docs/history/go-control-source.tar.gz -C "$work/go"
(cd "$work/go" && CGO_ENABLED=0 GOAMD64=v1 GOTOOLCHAIN=local GOEXPERIMENT= \
  "$GO" build -buildvcs=false -trimpath -o "$work/go-control" ./cmd/padat)
cp docs/history/results/simd-upstream/time_linux.go.txt "$work/time_linux.go"
GOTOOLCHAIN=local "$GO" build -o "$work/timer" "$work/time_linux.go"
cargo build --locked --release --bin padat --example compare --example fixtures
target/release/examples/fixtures "$work/words"
target/release/examples/compare --baseline "$work/go-control" \
  --candidate target/release/padat --corpus "silesia=$SILESIA" \
  --corpus "heldout=$HELDOUT" --corpus "words=$work/words" \
  --cpu 2 --parallel-cpus 1-4 --timer "$work/timer" --repeat 5 \
  --out "$work/trials.jsonl"
```

Use an available CPU or CPU list on your machine. The structured fixtures
represent exact modular progressions. Their size results apply to that
pattern.

## Design experiments

- The first Rust prototype interleaved tokens, literals, and two-byte
  distances. It encoded quickly and frequently stored substantially more
  than the Go control.
- Splitting dictionary streams, using compact distance codes, and allowing
  lane entropy coding reduced size versus the initial prototype.
- The longer-key and recent-distance probes improved density with a speed
  cost. High and Extreme retain them. Balanced keeps the short lookup path.
- The prediction trial reduced the tested medical input's stored bytes and
  added encoding work. Prediction remains available in the higher modes.
- The fast sampled noise screen can miss structure outside the sample.
  Balanced uses dictionary search on these blocks.
- The serial-decoder comparison is kept separately. The final benchmark
  measures the ordered parallel decoder and reusable worker workspaces.

[Interleaved screen](measurements/screen.csv) · [Lane trial](measurements/lanes.csv) ·
[Prediction trial](measurements/predictive.csv) · [Matcher trial](measurements/matcher.csv) ·
[Serial-decoder control](measurements/serial-decoder.jsonl)
