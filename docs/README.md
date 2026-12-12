# Padat

**Adaptive lossless compression in Rust.** A streaming library and CLI for
data that must come back byte for byte.

[Quick start](#quick-start) · [CLI](CLI.md) · [Rust API](API.md) ·
[Wire format](FORMAT.md) · [Benchmarks](BENCHMARKS.md) · [Security](SECURITY.md)

## Quick start

Build from the repository with Rust 1.88 or later.

```sh
cargo install --path . --locked

padat compress data.bin -o data.pdt
padat verify data.pdt
padat decompress data.pdt -o restored.bin
cmp data.bin restored.bin
```

Padat compresses bounded frames using dictionary matches, byte-plane
prediction, exact run and sequence representations, and entropy coding. Each
frame carries a CRC-32C. A SHA-256 digest covers the full decoded member.
Named CLI outputs are published only after the operation succeeds.

**For repeated snapshots**, set the block size to the snapshot size, up to
1 MiB. The opt-in repeat mode stores adjacent byte-identical frames once.

```sh
padat compress snapshots.bin --deduplicate --block-size 524288 -o snapshots.pdt
```

## Commands

| Command | Purpose |
|---|---|
| `compress` | Encode bytes as a PADATv1 member |
| `decompress` | Restore bytes and verify the member |
| `verify` | Validate a member without writing the decoded bytes |
| `inspect` | Verify a member and report frame accounting as JSON |
| `analyze` | Report byte frequencies and adjacent equal bytes |
| `benchmark` | Measure verified round trips on a file or directory |

Use `-` for standard input or output. Defaults are balanced mode, 512 KiB
frames, and one worker. [CLI options and examples](CLI.md)

## Measured performance

| Workload, balanced, one worker | Stored | Encode | Decode |
|---|---:|---:|---:|
| Silesia | 40.43% | 108.39 MiB/s | 188.18 MiB/s |
| 42 held-out files | 33.55% | 85.85 MiB/s | 118.30 MiB/s |
| 128 MiB of repeated snapshots, with `--deduplicate` | 0.39% | 1,178.25 MiB/s | 758.74 MiB/s |

These are median Linux AMD64 CLI results from five trials per file.
The snapshot result depends on exact frame alignment and repetition.
Compression density on general-purpose data remains a research priority.
[Method, per-file results, and reproduction](measurements/repeat/README.md)

## Development

```sh
cargo fmt --all --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked --all-targets
cargo test --locked --doc
cargo doc --locked --no-deps
```

[Contributing](CONTRIBUTING.md) · [Architecture](ARCHITECTURE.md) ·
[Invariants](INVARIANTS.md) · [Historical research](history/INDEX.md)

Padat is open source under the [MIT license](../LICENSE).
