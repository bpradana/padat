# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 211938580 | 63329003 | 0.29881 | 32.40 | 174.09 | 18.9 | 9.6 |
| ungrouped | padat | balanced | 211938580 | 62746953 | 0.29606 | 32.85 | 220.11 | 22.0 | 9.6 |
| ungrouped | zstd | 1 | 211938580 | 73276889 | 0.34575 | 183.30 | 385.53 | 15.1 | 9.6 |
| ungrouped | zstd | 5 | 211938580 | 62852514 | 0.29656 | 74.41 | 475.23 | 42.4 | 9.6 |
| ungrouped | zstd | 6 | 211938580 | 61352016 | 0.28948 | 54.27 | 473.36 | 44.9 | 9.6 |
| ungrouped | zstd | 6-1MiB-window | 211938580 | 63408871 | 0.29919 | 58.44 | 507.78 | 23.4 | 9.6 |
| ungrouped | zstd | 8-1MiB-window | 211938580 | 62556015 | 0.29516 | 47.61 | 552.65 | 24.5 | 9.6 |
| ungrouped | zstd | 9-1MiB-window | 211938580 | 62556015 | 0.29516 | 48.22 | 572.40 | 24.4 | 9.6 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 6.1533 | 62746953 | zstd 6 | 3.7244 | 61352016 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 1 | 73276889 | 1.1027 | 0.5243 |
| ungrouped | zstd | 5 | 62852514 | 2.7162 | 0.4253 |
| ungrouped | zstd | 6 | 61352016 | 3.7244 | 0.4270 |
| ungrouped | zstd | 6-1MiB-window | 63408871 | 3.4584 | 0.3980 |
| ungrouped | zstd | 9-1MiB-window | 62556015 | 4.1912 | 0.3531 |
