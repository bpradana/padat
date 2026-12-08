#!/usr/bin/env bash
set -euo pipefail

root=${1:-datasets}
mkdir -p "$root"
root=$(cd "$root" && pwd)
cache="$root/.downloads"
mkdir -p "$cache" "$root/canterbury" "$root/silesia" "$root/real-world"

go run -buildvcs=false ./cmd/padat-datasets --out "$root"

fetch() {
  local url=$1 file=$2 digest=$3
  if [[ ! -f "$file" ]]; then
    curl --fail --location --retry 2 "$url" --output "$file.partial"
    mv "$file.partial" "$file"
  fi
  printf '%s  %s\n' "$digest" "$file" | sha256sum --check --status
}

fetch https://corpus.canterbury.ac.nz/resources/cantrbry.tar.gz "$cache/cantrbry.tar.gz" f140e8a5b73d3f53198555a63bfb827889394a42f20825df33c810c3d5e3f8fb
fetch https://sun.aei.polsl.pl/~sdeor/corpus/silesia.zip "$cache/silesia.zip" 0626e25f45c0ffb5dc801f13b7c82a3b75743ba07e3a71835a41e3d9f63c77af
tar -xzf "$cache/cantrbry.tar.gz" -C "$root/canterbury"
unzip -oq "$cache/silesia.zip" -d "$root/silesia"

goroot=$(go env GOROOT)
cp "$goroot/src/fmt/print.go" "$root/real-world/go-fmt-print.go"
cp "$goroot/src/net/http/server.go" "$root/real-world/go-http-server.go"
cp "$(command -v gzip)" "$root/real-world/gzip-$(go env GOOS)-$(go env GOARCH)"

mkdir -p "$root/independent"
fetch https://www.sqlite.org/2025/sqlite-amalgamation-3500400.zip "$cache/sqlite-amalgamation.zip" 1d3049dd0f830a025a53105fc79fd2ab9431aea99e137809d064d8ee8356b032
fetch https://www.rfc-editor.org/rfc/rfc9110.txt "$cache/rfc9110.txt" 21c1cdce6ab0e5509b04d84a28000836c7a087cf786efe6f04877ebfff47232a
fetch https://www.gutenberg.org/cache/epub/35/pg35.txt "$cache/time-machine.txt" 2892e919000e17c83e1dac51b30f4675db50536b644d7579fe8a89bb399a9bdc
unzip -p "$cache/sqlite-amalgamation.zip" '*/sqlite3.c' > "$root/independent/sqlite3.c"
unzip -p "$cache/sqlite-amalgamation.zip" '*/shell.c' > "$root/independent/sqlite-shell.c"
cp "$cache/rfc9110.txt" "$cache/time-machine.txt" "$root/independent/"
