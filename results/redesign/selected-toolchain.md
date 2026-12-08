# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 8-512KiB-serial | 1304987 | 360456 | 0.27621 | 50.98 | 104.07 | 8.7 | 8.7 |
| ungrouped | zstd | 6-1MiB-serial | 1304987 | 362981 | 0.27815 | 54.76 | 102.71 | 8.7 | 8.7 |
| ungrouped | zstd | 8-1MiB-serial | 1304987 | 359594 | 0.27555 | 49.50 | 99.95 | 8.7 | 8.7 |
| ungrouped | zstd | 3-1MiB | 1304987 | 375352 | 0.28763 | 71.27 | 102.48 | 8.7 | 8.7 |
| ungrouped | zstd | 6-1MiB | 1304987 | 362981 | 0.27815 | 53.37 | 100.19 | 8.7 | 8.7 |
| ungrouped | zstd | 8-1MiB | 1304987 | 359594 | 0.27555 | 47.90 | 102.62 | 8.7 | 8.7 |
| ungrouped | klauspost | fastest-1MiB | 1304987 | 381958 | 0.29269 | 86.65 | 138.81 | 8.7 | 8.7 |
| ungrouped | klauspost | default-1MiB | 1304987 | 376595 | 0.28858 | 59.52 | 140.93 | 8.7 | 8.7 |
| ungrouped | klauspost | better-1MiB | 1304987 | 367730 | 0.28179 | 36.75 | 148.05 | 8.7 | 8.7 |
| ungrouped | lz4 | 3 | 1304987 | 451124 | 0.34569 | 64.53 | 125.64 | 8.7 | 8.7 |
| ungrouped | gzip | 6 | 1304987 | 379821 | 0.29105 | 37.85 | 94.87 | 8.7 | 8.7 |
| ungrouped | brotli | 6-128KiB | 1304987 | 360350 | 0.27613 | 36.50 | 115.40 | 8.7 | 8.7 |
| ungrouped | xz | 2-16MiB | 1304987 | 360676 | 0.27638 | 15.65 | 65.66 | 8.7 | 8.7 |
| ungrouped | padat-baseline | balanced | 1304987 | 373928 | 0.28654 | 24.16 | 77.23 | 10.7 | 8.7 |
| ungrouped | padat | balanced | 1304987 | 375249 | 0.28755 | 21.79 | 86.72 | 9.9 | 8.7 |
| ungrouped | zstd | 6-512KiB-serial | 1304987 | 363712 | 0.27871 | 54.80 | 100.13 | 8.7 | 8.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 0.0571 | 375249 | zstd 8-1MiB-serial | 0.0251 | 359594 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 8-512KiB-serial | 360456 | 0.0244 | 0.0120 |
| ungrouped | zstd | 6-1MiB-serial | 362981 | 0.0227 | 0.0121 |
| ungrouped | zstd | 8-1MiB-serial | 359594 | 0.0251 | 0.0125 |
| ungrouped | zstd | 3-1MiB | 375352 | 0.0175 | 0.0121 |
| ungrouped | zstd | 8-1MiB | 359594 | 0.0260 | 0.0121 |
| ungrouped | klauspost | fastest-1MiB | 381958 | 0.0144 | 0.0090 |
| ungrouped | klauspost | default-1MiB | 376595 | 0.0209 | 0.0088 |
| ungrouped | klauspost | better-1MiB | 367730 | 0.0339 | 0.0084 |
| ungrouped | brotli | 6-128KiB | 360350 | 0.0341 | 0.0108 |
| ungrouped | zstd | 6-512KiB-serial | 363712 | 0.0227 | 0.0124 |
