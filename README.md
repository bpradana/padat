# Padat

Padat is a memory-efficient, adaptive lossless compression codec written in pure Go. It combines dictionary matching, numerical prediction, reversible transforms, generative representations, and entropy coding to explore trade-offs between compression density, throughput, and memory consumption.

Padat produces `.pdt` files using the PADT v1 format. The reader accepts PADT v1 members, including those using only the original lane encodings. The project is a research implementation. The [container specification](FORMAT.md) defines the wire format independently of encoder behavior.

## Quick start

Build with Go 1.25 or later. The checked-in mise configuration pins Go 1.25.5.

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

Start with the default `balanced` mode. Use `fast` to prioritize throughput. The `high` and `extreme` profiles spend more work on alternative parses and transforms. Read the [command reference](CLI.md) for compatible encoding, stream handling, resource limits, and troubleshooting.

## Go API

The module path is currently `padat`. Inside this checkout, import `"padat"`. A separate Go project can use a local module replacement for the checkout. See the [Go API guide](API.md) for complete examples, error handling, and output guarantees.

## Measured performance

The latest paired Silesia benchmark used one encoder worker and three repetitions per file and setting. Padat balanced stored **29.61%** of the input, encoded at **37.14 MiB/s**, and decoded at **225.20 MiB/s**. Peak encoding and decoding RSS were **16.9 MiB** and **10.2 MiB**. The resource comparison includes constrained Zstandard and the pure-Go klauspost implementation. [Benchmark methodology and results](BENCHMARKS.md)

## Documentation

| Topic | Reference |
|---|---|
| Build, verify, and contribute | [Contributing](CONTRIBUTING.md) |
| Commands and integration | [CLI](CLI.md) and [Go API](API.md) |
| System design and encoder choices | [Architecture](ARCHITECTURE.md) and [Algorithm](ALGORITHM.md) |
| Wire protocol and resource limits | [Format](FORMAT.md) and [Security](SECURITY.md) |
| Evidence and research history | [Benchmarks](BENCHMARKS.md), [Optimization](OPTIMIZATION.md), [Experiments](EXPERIMENTS.md), and [Research](RESEARCH.md) |
| License | [MIT](LICENSE) |
