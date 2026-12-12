# Contributing to Padat

Build with the locked dependency graph. The minimum supported compiler is
Rust 1.88. The development toolchain in [`.mise.toml`](../.mise.toml) is pinned
to the version used by CI and the current benchmark report.

```sh
cargo build --locked --release
cargo fmt --all --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked --all-targets
cargo test --locked --doc
```

## Changes to the codec

- Add a regression test when a change fixes an input-dependent failure.
- Update the [wire format](FORMAT.md) for changes to the bytes on disk. Update
  [invariants](INVARIANTS.md) when validation or allocation bounds change.
- For performance changes, compare release builds with the same toolchain,
  worker count, and data. Verify restored bytes and report results across
  encode speed, decode speed, stored size, and peak memory.
- Keep current results in [measurements](measurements) and earlier research
  in [history](history/INDEX.md).

See [architecture](ARCHITECTURE.md) for the module map and
[regression coverage](REGRESSIONS.md) for the test inventory.

## Security reports

For failures that could compromise a user's data or system, use
[GitHub's private vulnerability reporting](https://github.com/bpradana/padat/security/advisories/new)
if it is enabled for the repository. Include the affected revision, platform,
impact, and a minimal reproducer. Keep sensitive input out of public issues.
