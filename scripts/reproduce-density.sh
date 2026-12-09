#!/usr/bin/env bash
set -euo pipefail

datasets=${1:-datasets}
report=${2:-results/density-local}
cpu=${3:-2}
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
mkdir -p "$report"
report=$(realpath "$report")
datasets=$(realpath "$datasets")
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
mkdir -p "$scratch/src" "$scratch/heldout" "$scratch/quality"
tar -xzf results/density/control-source.tar.gz -C "$scratch/src"
tar -xzf results/density/oracle-harness.tar.gz -C "$scratch/src"

export CGO_ENABLED=0 GOAMD64=v1 GOEXPERIMENT='' GOMAXPROCS=1
go build -buildvcs=false -trimpath -o "$scratch/current" ./cmd/padat
(
  cd "$scratch/src"
  go build -buildvcs=false -trimpath -o "$scratch/control" ./cmd/padat
  PADAT_DENSITY_INPUT="$datasets/silesia" PADAT_DENSITY_OUTPUT="$report/oracle.json" \
    taskset -c "$cpu" go test -tags densityoracle -run '^TestDensityOracle$' -count=1 .
  for depth in 64 8192; do
    PADAT_DENSITY_INPUT="$datasets/silesia" PADAT_DENSITY_SAMPLE=131072 \
      PADAT_DENSITY_WINDOW=8192 PADAT_DENSITY_DEPTH="$depth" \
      PADAT_DENSITY_OUTPUT="$report/oracle-window-$depth.json" \
      taskset -c "$cpu" go test -tags densityoracle -run '^TestDensityOracle$' -count=1 .
  done
)
(
  cd tools/benchmark-reference
  go build -buildvcs=false -trimpath -o "$scratch/padat-klauspost" .
)
export PATH="$scratch:$PATH"
for group in independent canterbury synthetic real-world telemetry; do
  cp -a "$datasets/$group" "$scratch/heldout/$group"
done
python3 scripts/prepare-density-evaluation.py "$(go env GOROOT)" "$scratch/reserved"

for corpus in silesia heldout reserved; do
  case "$corpus" in
    silesia) input="$datasets/silesia" ;;
    *) input="$scratch/$corpus" ;;
  esac
  path="$report/final-$corpus"
  taskset -c "$cpu" "$scratch/current" benchmark "$input" --matrix redesign \
    --baseline "$scratch/control" --repeat 3 --jobs 1 --out "$path"
  python3 scripts/compare-balanced.py "$path.json" "$path.json" "$report/$corpus-per-file"
  python3 scripts/plot-compression.py "$path.json" "$report/$corpus-pareto.png"
done

for file in dickens mr nci reymont sao webster xml; do
  dd if="$datasets/silesia/$file" of="$scratch/quality/$file" bs=262144 skip=4 count=2 status=none
done
taskset -c "$cpu" "$scratch/current" benchmark "$scratch/quality" --matrix density \
  --baseline "$scratch/control" --repeat 2 --jobs 1 --out "$report/quality-samples"
if [[ "${PADAT_DENSITY_QUALITY_FULL:-0}" == 1 ]]; then
  taskset -c "$cpu" "$scratch/current" benchmark "$datasets/silesia" --matrix density \
    --baseline "$scratch/control" --repeat 1 --jobs 1 --out "$report/quality-full"
  python3 scripts/plot-compression.py "$report/quality-full.json" "$report/quality-pareto.png"
fi
if [[ "${PADAT_DENSITY_PROTOTYPES:-0}" == 1 ]]; then
  mkdir "$scratch/patches"
  tar -xzf results/density/prototypes.tar.gz -C "$scratch/patches"
  for file in "$scratch"/patches/*.patch; do
    name=$(basename "$file" .patch)
    cp -a "$scratch/src" "$scratch/$name"
    (
      cd "$scratch/$name"
      patch -p0 < "$file"
      go test ./...
      go build -buildvcs=false -trimpath -o "$scratch/$name-bin" ./cmd/padat
    )
    taskset -c "$cpu" "$scratch/$name-bin" benchmark "$datasets/silesia" --matrix balanced \
      --baseline "$scratch/control" --repeat 2 --jobs 1 --out "$report/$name-silesia"
  done
  taskset -c "$cpu" "$scratch/bigsort-bin" benchmark "$datasets/silesia" --matrix balanced \
    --baseline "$scratch/rank-bin" --repeat 1 --jobs 1 --out "$report/rank-ablation"

fi

if [[ "${PADAT_DENSITY_STREAMING:-0}" == 1 ]]; then
  python3 scripts/probe-streaming.py "$scratch/control" "$scratch/current" \
    --mib 128 --workers 1 2 4 8 --repeat 2 > "$report/worker-scaling.json"
  python3 scripts/probe-streaming.py "$scratch/current" \
    --mib 128 --workers 1 2 4 8 --repeat 3 --history both > "$report/frame-history-scaling.json"
  taskset -c "$cpu" python3 scripts/probe-streaming.py "$scratch/current" \
    --mib 2048 --workers 1 > "$report/stream-2GiB.json"
fi
