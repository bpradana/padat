# Padat

Padat is a memory-efficient, adaptive lossless compression codec written in pure Go. It combines dictionary matching, numerical prediction, reversible transforms, generative representations, and entropy coding to explore trade-offs between compression density, throughput, and memory consumption.

Padat produces and reads `.pdt` files using PADT version 2. The project is a research implementation. The [container specification](FORMAT.md) defines the wire format independently of encoder behavior.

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

## Go API

The module path is currently `padat`. Inside this checkout, import `"padat"`. A separate Go project can use a local module replacement for the checkout. See the [Go API guide](API.md) for complete examples, error handling, and output guarantees.

## Measured performance

The paired Go 1.27.4 scalar run stored **29.49%** of Silesia in balanced mode with one worker. It encoded at **37.44 MiB/s** and decoded at **249.24 MiB/s**, gains of **3.2%** and **6.1%** over Go 1.25.5 in the same trial. Peak encoding and decoding RSS were **13.7 MiB** and **8.7 MiB**. [Benchmark results](BENCHMARKS.md)

## Documentation

| Topic | Reference |
|---|---|
| Build, verify, and contribute | [Contributing](CONTRIBUTING.md) |
| Commands and integration | [CLI](CLI.md) and [Go API](API.md) |
| System design and encoder choices | [Architecture](ARCHITECTURE.md) and [Algorithm](ALGORITHM.md) |
| Wire protocol and resource limits | [Format](FORMAT.md) and [Security](SECURITY.md) |
| Evidence and research history | [Benchmarks](BENCHMARKS.md), [Redesign](REDESIGN.md), [Optimization history](OPTIMIZATION.md), and [Research](RESEARCH.md) |
| License | [MIT](LICENSE) |
