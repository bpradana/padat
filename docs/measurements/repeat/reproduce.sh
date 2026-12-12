#!/usr/bin/env bash
set -euo pipefail

if (( $# != 3 )); then
    echo "Usage: $0 SILESIA_DIRECTORY HELD_OUT_DIRECTORY RESULTS_DIRECTORY" >&2
    exit 2
fi

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../../.." && pwd)
study="$root/docs/measurements/repeat"
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
out=$(mkdir -p -- "$3" && cd -- "$3" && pwd)
cpu=${PADAT_BENCH_CPU:-2}
export CARGO_TARGET_DIR="$work/target"
unset RUSTFLAGS CARGO_ENCODED_RUSTFLAGS

# The patches reconstruct both ablations from the current source.
mkdir -p "$work/tree/docs"
cp -r "$root/src" "$root/Cargo.toml" "$root/Cargo.lock" "$work/tree/"
cp "$root/docs/API.md" "$work/tree/docs/"
cd "$work/tree"
cargo build --locked --release --bin padat
cp "$CARGO_TARGET_DIR/release/padat" "$work/candidate"
RUSTFLAGS='-C target-cpu=native' cargo build --locked --release --bin padat
cp "$CARGO_TARGET_DIR/release/padat" "$work/native"
patch -s -p1 < "$study/density.patch"
cargo build --locked --release --bin padat
cp "$CARGO_TARGET_DIR/release/padat" "$work/density"
patch -s -R -p1 < "$study/density.patch"
patch -s -R -p1 < "$study/matcher.patch"
cargo build --locked --release --bin padat
cp "$CARGO_TARGET_DIR/release/padat" "$work/repeat-off"
patch -s -R -p1 < "$study/repeat.patch"
cargo build --locked --release --bin padat
cp "$CARGO_TARGET_DIR/release/padat" "$work/control"
cc -O2 -Wall -Wextra -Werror "$study/measure.c" -o "$work/measure"
cd - >/dev/null

bench() {
    taskset -c "$cpu" python3 "$study/bench.py" --timer "$work/measure" "$@"
}
bench --fixture --output "$out/duplicate.csv" --variant control "$work/control" \
    --variant candidate+repeat "$work/candidate" "$work"
bench --output "$out/silesia.csv" --variant control "$work/control" \
    --variant repeat-off "$work/repeat-off" --variant candidate "$work/candidate" "$1"
bench --output "$out/heldout.csv" --variant control "$work/control" \
    --variant candidate "$work/candidate" --variant candidate+repeat "$work/candidate" "$2"
bench --output "$out/native.csv" --variant control "$work/candidate" \
    --variant native "$work/native" "$1"
bench --output "$out/density.csv" --variant control "$work/candidate" \
    --variant density "$work/density" "$1"
bench --output "$out/density-heldout.csv" --variant control "$work/candidate" \
    --variant density "$work/density" "$2"
python3 "$study/summarize.py" "$out"/{duplicate,silesia,heldout,native,density,density-heldout}.csv
