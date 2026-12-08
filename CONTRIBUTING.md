# Contributing

## Build and validate

The module requires Go 1.25 or later. The toolchain directive and mise configuration select Go 1.27.4 for reproducible development.

```sh
mise run build
mise run lint
mise run test
mise run race
mise run fuzz
```

With Go installed directly, use `go test ./...`, `go test -race ./...`, and `go vet ./...`. The race detector requires a supported platform and C toolchain. Format Go edits with `gofmt`. The [verification record](results/headroom/verification.txt) lists the most recent tested targets.

## Work on the codec

- Preserve losslessness, streaming operation, and bounded allocation. Compare original and restored bytes in round-trip checks.
- When changing a reader or a writer, run the applicable compatibility and round-trip tests and update the [format specification](FORMAT.md) for any wire change.
- Keep the CLI and library guides aligned with the actual options and public interfaces.
- For compression experiments, use separately named development and evaluation runs. Record the input SHA-256, configuration, tool versions, and the build used. Preserve regressions and inconclusive measurements alongside improvements.

## Benchmark changes

Generate fixtures with `mise run datasets`, or use `scripts/prepare-datasets.sh datasets` to add the standard and independent sets. Use a fresh output prefix for new timing samples. Keep generated corpora, benchmark checkpoints, build products, and transient profiles outside the tracked source. Preserve published reports and the inputs' source information. [Benchmark instructions](BENCHMARKS.md) · [Experiment log](EXPERIMENTS.md)

Report decoder vulnerabilities through the process in [Security](SECURITY.md).
