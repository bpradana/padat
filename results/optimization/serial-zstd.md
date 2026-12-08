# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 8-1MiB-serial | 211938580 | 62677913 | 0.29574 | 50.30 | 604.78 | 9.7 | 9.7 |
| ungrouped | padat | balanced | 211938580 | 62746953 | 0.29606 | 36.39 | 213.19 | 17.0 | 9.7 |
| ungrouped | zstd | 6-512KiB-serial | 211938580 | 64979454 | 0.30660 | 68.75 | 546.35 | 9.7 | 9.7 |
| ungrouped | zstd | 8-512KiB-serial | 211938580 | 64261909 | 0.30321 | 48.92 | 588.24 | 9.7 | 9.7 |
| ungrouped | zstd | 6-1MiB-serial | 211938580 | 63504162 | 0.29963 | 67.02 | 594.40 | 9.7 | 9.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 5.5538 | 62746953 | zstd 8-1MiB-serial | 4.0185 | 62677913 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 8-1MiB-serial | 62677913 | 4.0185 | 0.3342 |
| ungrouped | zstd | 6-512KiB-serial | 64979454 | 2.9398 | 0.3699 |
| ungrouped | zstd | 6-1MiB-serial | 63504162 | 3.0158 | 0.3400 |
