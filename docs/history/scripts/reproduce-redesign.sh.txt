#!/usr/bin/env bash
set -euo pipefail

datasets=${1:-datasets}
out=${2:-results/redesign-local}
cpu=${3:-2}
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
mkdir -p bin "$out"
control=$(mktemp -d)
trap 'rm -rf "$control"' EXIT
mkdir -p "$control/source" "$control/heldout" "$control/toolchain"
tar -xzf results/redesign/control-source.tar.gz -C "$control/source"

go build -buildvcs=false -trimpath -o bin/padat ./cmd/padat
(
  cd "$control/source"
  go build -buildvcs=false -trimpath -o "$control/padat-control" ./cmd/padat
)
(
  cd tools/benchmark-reference
  CGO_ENABLED=0 go build -buildvcs=false -trimpath -o "$root/bin/padat-klauspost" .
)
export PATH="$root/bin:$PATH" GOMAXPROCS=1
for group in independent canterbury synthetic real-world telemetry; do
  cp -a "$datasets/$group" "$control/heldout/$group"
done
toolchain=$(go env GOROOT)/src
for path in \
  cmd/compile/internal/ssa/rewriteAMD64.go \
  cmd/go/internal/modfetch/zip_sum_test/testdata/zip_sums.csv \
  debug/elf/testdata/gcc-amd64-linux-exec \
  html/entity.go \
  image/png/testdata/benchNRGBA-gradient.png \
  image/png/testdata/benchRGB-interlace.png; do
  cp "$toolchain/$path" "$control/toolchain/"
done
for corpus in silesia heldout toolchain; do
  case "$corpus" in
    silesia) input="$datasets/silesia" ;;
    *) input="$control/$corpus" ;;
  esac
  report="$out/$corpus"
  taskset -c "$cpu" bin/padat benchmark "$input" --matrix redesign --jobs 1 --repeat 3 \
    --baseline "$control/padat-control" --out "$report"
  python3 scripts/compare-balanced.py "$report.json" "$report.json" "$report-per-file"
  python3 scripts/plot-compression.py "$report.json" "$report-pareto.png"
done
