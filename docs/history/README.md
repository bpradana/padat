# Padat

Padat is a memory-efficient, adaptive lossless compression codec written in pure Go. It combines dictionary matching, numerical prediction, reversible transforms, generative representations, and entropy coding to explore trade-offs between compression density, throughput, and memory consumption.

Padat produces and reads `.pdt` files using PADT version 3. The project is a research implementation. The [container specification](FORMAT.md) defines the wire format independently of encoder behavior.

## Quick start

The repository pins Go 1.27.4 for the default scalar build and retains Go 1.25 as the module minimum.

```sh
mkdir -p bin
go build -buildvcs=false -trimpath -o bin/padat ./cmd/padat

bin/padat compress input.bin -o input.pdt
bin/padat verify input.pdt
bin/padat decompress input.pdt -o restored.bin
cmp input.bin restored.bin
```

Use `-` to read from standard input. Compression and decompression write to standard output unless you supply `-o PATH`. When decoding to a named path, Padat verifies the entire member before publishing the file. A stream consumer can receive valid blocks before a later error.

| Command | Purpose |
|---|---|
| `compress` | Encode a file or stream with a selected search profile |
| `decompress` | Restore a PADT member |
| `verify` | Check the member and both integrity layers without saving restored bytes |
| `inspect` | Verify the archive and report its frames, codecs, and byte accounting as JSON |
| `analyze` | Report input byte frequencies and adjacent-byte repetition as JSON |
| `benchmark` | Compare codecs and produce Markdown, CSV, and JSON measurements |

Start with the default `balanced` mode. Use `fast` to prioritize throughput. The `high` and `extreme` profiles spend more work on alternative parses and transforms. Read the [command reference](CLI.md) for encoding options, stream handling, resource limits, and troubleshooting.

### Optional AMD64 SIMD

Build with `-tags padatsimd` using a Go toolchain that enables `simdstable`.
The tested development revision is [`871633803c7a`](https://github.com/golang/go/commit/871633803c7abdaeb256f398004618734bf8e04a).
AVX2 accelerates byte-plane reconstruction and exact word sequences.
The same build uses scalar kernels on CPUs without AVX2. Both paths
use the same wire representation and integrity checks.
[Measurements and reproduction commands](results/acceleration/README.md)

## Go API

The module path is currently `padat`. Inside this checkout, import `"padat"`. A separate Go project can use a local module replacement for the checkout. See the [Go API guide](API.md) for complete examples, error handling, and output guarantees.

## Measured performance

The paired Go 1.27.4 Silesia run stored **29.07%** in balanced mode with one worker. The encoder reached **30.32 MiB/s** and the decoder reached **181.30 MiB/s**, with **16.4 MiB** and **9.2 MiB** peak RSS. The density study covers reference codecs, measured quality modes, and workloads where Padat stores smaller archives. [Benchmark results](BENCHMARKS.md)

## Documentation

| Topic | Reference |
|---|---|
| Build, verify, and contribute | [Contributing](CONTRIBUTING.md) |
| Commands and integration | [CLI](CLI.md) and [Go API](API.md) |
| System design and encoder choices | [Architecture](ARCHITECTURE.md) and [Algorithm](ALGORITHM.md) |
| Wire protocol and resource limits | [Format](FORMAT.md) and [Security](SECURITY.md) |
| Evidence and research history | [Benchmarks](BENCHMARKS.md), [Density study](DENSITY.md), [Redesign history](REDESIGN.md), [Optimization history](OPTIMIZATION.md), and [Research](RESEARCH.md) |
| License | [MIT](../../LICENSE) |
