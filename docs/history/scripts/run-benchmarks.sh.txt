#!/usr/bin/env bash
set -euo pipefail

root=${1:-datasets}
out=${2:-results}
matrix=${3:-full}
case "$matrix" in
  full) report=heldout ;;
  competition|resource|resource-serial|window-study|search|entropy|hybrid|dictionary|research|balanced|frontier|reference-sweep|balanced-tuning|balanced-layout|balanced-variants|balanced-numerical|headroom-zstd|headroom-tuning|headroom-codec|headroom-index|headroom-combined|headroom-segments|headroom-random|headroom-final) report=$matrix ;;
  *) printf 'Unknown benchmark matrix %s\n' "$matrix" >&2; exit 1 ;;
esac
mkdir -p "$out" bin
go build -buildvcs=false -trimpath -o bin/padat ./cmd/padat
# Pass the held-out groups through a staging directory. Keep the
# development set and source archives outside the measurements.
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
for group in synthetic canterbury silesia real-world independent; do
  if [[ -d "$root/$group" ]]; then
    mkdir "$stage/$group"
    cp -a "$root/$group/." "$stage/$group/"
  fi
done
launcher=()
if [[ -n ${PADAT_BENCH_CPU:-} ]]; then launcher=(taskset -c "$PADAT_BENCH_CPU"); fi
"${launcher[@]}" bin/padat benchmark "$stage" --out "$out/$report" --matrix "$matrix" --repeat "${PADAT_BENCH_REPEAT:-1}" --jobs "${PADAT_BENCH_JOBS:-1}" --resume
