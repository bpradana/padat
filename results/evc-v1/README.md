# Historical EVC version 1

These reports record the predecessor container with magic bytes `45 56 43 00`.
The original competition matrix and profiles are preserved, along with an
isolated three-repetition baseline captured before the Padat changes. The
historical identifiers in the reports and source snapshot identify that format.

The source snapshot reproduces the original CLI. Extract it into an isolated
directory and run the commands in the historical report with Go 1.25.5.

```sh
mkdir -p /tmp/padat-legacy-source
tar -xzf results/evc-v1/source.tar.gz -C /tmp/padat-legacy-source
cd /tmp/padat-legacy-source
go build -buildvcs=false -trimpath -o /tmp/evc-v1 ./cmd/evocompress
GOMAXPROCS=1 /tmp/evc-v1 benchmark /path/to/heldout --matrix hybrid --repeat 3 --jobs 1 --out /tmp/evc-v1-hybrid
```

[Original report](report.md) · [Repeated baseline](isolated-hybrid.md)
