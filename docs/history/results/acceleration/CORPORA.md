## Silesia

| Build | Stored | Encode MiB/s | Decode MiB/s | Median peak RSS encode/decode |
|---|---:|---:|---:|---:|
| Control | 29.07% | 36.78 | 197.61 | 15.24 / 6.68 MiB |
| Updated scalar | 29.07% | 36.60 | 199.81 | 15.37 / 6.80 MiB |
| Updated SIMD | 29.07% | 36.10 | 197.89 | 15.31 / 6.81 MiB |
| Updated SIMD with PGO | 29.07% | 37.96 | 202.96 | 15.51 / 6.95 MiB |

## Held-out

| Build | Stored | Encode MiB/s | Decode MiB/s | Median peak RSS encode/decode |
|---|---:|---:|---:|---:|
| Control | 23.53% | 31.77 | 128.95 | 11.99 / 5.30 MiB |
| Updated scalar | 23.53% | 32.08 | 133.36 | 12.12 / 5.30 MiB |
| Updated SIMD | 23.53% | 31.88 | 134.24 | 12.06 / 5.31 MiB |
| Updated SIMD with PGO | 23.53% | 33.32 | 134.05 | 12.13 / 5.32 MiB |

Five trials per file and build. Throughput sums per-file median wall times. RSS is the largest per-file median peak. Archive hashes matched across all builds for all 54 files. The PGO profiles were trained on Webster from Silesia. [Raw samples](corpora.csv)
