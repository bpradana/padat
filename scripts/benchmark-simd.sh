#!/usr/bin/env bash
# Compare one Padat source tree under two Go toolchains and isolated SIMD patches.
set -euo pipefail

if (( $# < 5 || $# > 6 )); then
  echo "Usage: $0 GO125 GO127 SILESIA HELDOUT OUTPUT_DIRECTORY [CPU]" >&2
  exit 2
fi
go125=$(realpath "$(command -v "$1")")
go127=$(realpath "$(command -v "$2")")
silesia=$(realpath "$3")
heldout=$(realpath "$4")
output=$(realpath -m "$5")
cpu=${6:-2}
root=$(cd "$(dirname "$0")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
mkdir -p "$output"
cd "$root"

export GOTOOLCHAIN=local CGO_ENABLED=0 GOAMD64=v1
build() {
  local go=$1 binary=$2 experiment=$3
  GOEXPERIMENT="$experiment" "$go" build -buildvcs=false -trimpath -o "$scratch/$binary" ./cmd/padat
}

build "$go125" go125-scalar ''
build "$go127" go127-scalar ''
build "$go127" go127-flag-only simd
for variant in bucket rans combined; do
  mkdir -p "$scratch/$variant"
  cp ./*.go go.mod "$scratch/$variant/"
  cp -R cmd internal "$scratch/$variant/"
  (
    cd "$scratch/$variant"
    if [[ "$variant" != rans ]]; then
      patch --quiet -p0 < "$root/results/simd/bucket.patch"
    fi
    if [[ "$variant" != bucket ]]; then
      patch --quiet -p0 < "$root/results/simd/rans.patch"
    fi
    GOEXPERIMENT=simd "$go127" test ./...
    build "$go127" "go127-$variant" simd
  )
done

export GOMAXPROCS=1
for corpus in silesia heldout; do
  input=${!corpus}
  for pair in go127-scalar:go125-scalar go127-bucket:go127-scalar go127-rans:go127-scalar go127-combined:go127-scalar; do
    trial=${pair%:*}
    control=${pair#*:}
    taskset -c "$cpu" "$scratch/$trial" benchmark "$input" --matrix balanced \
      --baseline "$scratch/$control" --jobs 1 --repeat 3 --out "$output/$corpus-$trial"
  done
done

for corpus in silesia heldout; do
  input=${!corpus}
  while IFS= read -r -d '' file; do
    old=''
    current=''
    for variant in go125-scalar go127-scalar go127-flag-only go127-bucket go127-rans go127-combined; do
      sum=$(taskset -c "$cpu" "$scratch/$variant" compress "$file" --mode balanced --workers 1 --seed 42 | sha256sum)
      hash=${sum%% *}
      if [[ "$variant" == go125-scalar ]]; then
        old=$hash
        continue
      fi
      if [[ -n "$current" && "$current" != "$hash" ]]; then
        printf 'Archive hash differs for %s using %s\n' "$file" "$variant" >&2
        exit 1
      fi
      current=$hash
    done
    printf '%s  %s  %s/%s\n' "$old" "$current" "$corpus" "${file#"$input"/}"
  done < <(find "$input" -type f -print0 | sort -z)
done > "$output/archive-sha256.txt"

taskset -c "$cpu" "$scratch/go127-flag-only" benchmark "$silesia" --matrix balanced \
  --baseline "$scratch/go127-scalar" --jobs 1 --repeat 3 --out "$output/silesia-go127-flag-only"

mkdir "$scratch/flag-ablation"
for file in mr sao webster xml; do
  cp "$silesia/$file" "$scratch/flag-ablation/$file"
done
for variant in bucket rans combined; do
  GODEBUG=cpu.sha=off taskset -c "$cpu" "$scratch/go127-$variant" benchmark "$scratch/flag-ablation" --matrix balanced \
    --baseline "$scratch/go127-flag-only" --jobs 1 --repeat 3 --out "$output/sha-off-$variant"
done
