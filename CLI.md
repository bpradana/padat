# Command-line reference

Run `padat help` for the command list or `padat COMMAND --help` for the flags accepted by that command. Each command takes one input path. Both `padat compress --mode fast input.bin` and `padat compress input.bin --mode fast` are valid. Use `--` before a path starting with a hyphen.

## Compression

```sh
padat compress input.bin --mode balanced --workers 1 -o input.pdt
padat compress - < input.bin > input.pdt
```

| Mode | Strategy |
|---|---|
| `fast` | Greedy dictionary parsing, short history, and inexpensive coding |
| `balanced` | Lazy parsing, a rolling match index, compact commands, word-renormalized rANS, and sampled numerical prediction |
| `high` | Deeper lazy parsing, a larger history window, and sampled block sorting |
| `extreme` | Dynamic programming and lazy candidates with additional reversible transforms |

| Flag | Contract |
|---|---|
| `--workers N` | Maximum parallel encoder workers. Memory planning may reduce this value. |
| `--memory BYTES` | Encoder workspace planning budget. The default is 128 MiB. Process RSS also includes runtime and I/O overhead. |
| `--block-size BYTES` | Maximum encoder block size from 4 KiB to 1 MiB. Use `--fixed-blocks` to disable adaptive segmentation. |
| `--window-size BYTES` | Maximum dictionary distance from 4 bytes to 1 MiB. Use `--no-history` to disable cross-block references. |
| `--search-time DURATION` | Soft per-block search deadline, such as `20ms`. Leave it unset for deterministic work limits. |
| `--seed N` | Seed used by randomized search strategies. |
| `--stats PATH` | Write encoder telemetry as JSON to a separate file. |

Use `--strategy` to isolate a representation such as `lz`, `planes`, `bwt`, or `pattern`. Use `--parser` to select `greedy`, `lazy`, or `optimal`. Use `--full-search` to disable balanced-mode candidate screening for comparisons. The command’s help lists the remaining experiment flags and entropy policies.

## Decompression and compatibility

```sh
padat decompress input.pdt --max-output 1073741824 -o restored.bin
padat verify input.pdt
padat inspect input.pdt > archive.json
padat analyze input.bin > input.json
```

The decoder accepts one member and rejects trailing bytes. `--max-output` limits total restored bytes and defaults to 64 GiB. `--max-block` limits the restored block size and defaults to 1 MiB. Both limits take byte counts. Compression and decompression use standard output by default. Use named paths for atomic publication after successful processing. Publishing to an existing output path can replace that file. The input archive and an optional `--stats` JSON report should have distinct paths.

| Recipient supports | Encoder option |
|---|---|
| Current PADT v1, including word-renormalized lanes | Default balanced behavior |
| PADT v1 with feature bits 0 and 1 | `--byte-entropy` |
| PADT v1 with feature bit 0 only | `--classic-lanes` |

The [format specification](FORMAT.md) describes the feature flags. When writing to standard output, check the exit status before treating the received bytes as a complete verified file. A shell pipeline can use `set -o pipefail` where supported.

## Benchmarks

```sh
padat benchmark datasets/silesia --matrix balanced --jobs 1 --repeat 3 --out results/local
```

This writes `results/local.md`, `results/local.csv`, and `results/local.json`. The optional `--baseline PATH` runs another Padat executable. Use `--resume` to reuse matching verified checkpoints or a fresh output prefix to collect new timings. The `resource` matrix uses constrained Zstandard references and the benchmark-only `padat-klauspost` executable when available. See [Benchmarks](BENCHMARKS.md) for external codec prerequisites and the measurement method.

## Exit status and errors

Successful commands return zero, including `verify` after all integrity checks and the end of input. Invalid flags, I/O failures, unsupported input, failed verification, and exceeded limits return a nonzero status with a diagnostic on standard error.

- For an older reader rejecting a feature flag, use the matching compatibility setting when encoding.
- For a limit error, increase limits only after checking the expected decoded size.
- For checksum or truncation errors, retrieve the archive again and run `verify` before publishing its contents.
