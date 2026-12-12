# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 211938580 | 63504162 | 0.29963 | 69.43 | 625.55 | 8.3 | 8.3 |
| ungrouped | zstd | 8-1MiB-serial | 211938580 | 62677913 | 0.29574 | 53.27 | 623.09 | 8.3 | 8.3 |
| ungrouped | zstd | 3-1MiB | 211938580 | 66062549 | 0.31171 | 146.07 | 571.95 | 23.8 | 8.3 |
| ungrouped | zstd | 6-1MiB | 211938580 | 63408871 | 0.29919 | 71.90 | 621.02 | 25.0 | 8.3 |
| ungrouped | zstd | 8-1MiB | 211938580 | 62556015 | 0.29516 | 55.62 | 638.42 | 23.4 | 8.3 |
| ungrouped | klauspost | fastest-1MiB | 211938580 | 73867912 | 0.34853 | 205.08 | 445.23 | 8.3 | 8.3 |
| ungrouped | klauspost | default-1MiB | 211938580 | 67945922 | 0.32059 | 144.73 | 402.66 | 8.3 | 8.3 |
| ungrouped | klauspost | better-1MiB | 211938580 | 65728608 | 0.31013 | 91.44 | 507.28 | 10.9 | 8.3 |
| ungrouped | lz4 | 3 | 211938580 | 81434811 | 0.38424 | 84.66 | 690.25 | 14.3 | 30.6 |
| ungrouped | gzip | 6 | 211938580 | 68227893 | 0.32192 | 24.79 | 151.68 | 8.3 | 8.3 |
| ungrouped | brotli | 6-128KiB | 211938580 | 62248908 | 0.29371 | 35.34 | 288.65 | 8.3 | 8.3 |
| ungrouped | xz | 2-16MiB | 211938580 | 57125388 | 0.26954 | 11.18 | 92.68 | 9.4 | 8.3 |
| ungrouped | padat-baseline | balanced | 211938580 | 62746953 | 0.29606 | 39.15 | 225.66 | 16.9 | 8.3 |
| ungrouped | padat | balanced | 211938580 | 62501833 | 0.29491 | 35.03 | 238.20 | 13.3 | 8.3 |
| ungrouped | zstd | 6-512KiB-serial | 211938580 | 64979454 | 0.30660 | 72.46 | 468.41 | 8.3 | 8.3 |
| ungrouped | zstd | 8-512KiB-serial | 211938580 | 64261909 | 0.30321 | 53.82 | 604.16 | 8.3 | 8.3 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 5.7701 | 62501833 | brotli 6-128KiB | 5.7188 | 62248908 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 63504162 | 2.9111 | 0.3231 |
| ungrouped | zstd | 3-1MiB | 66062549 | 1.3838 | 0.3534 |
| ungrouped | zstd | 6-1MiB | 63408871 | 2.8113 | 0.3255 |
| ungrouped | zstd | 8-1MiB | 62556015 | 3.6342 | 0.3166 |
| ungrouped | klauspost | fastest-1MiB | 73867912 | 0.9856 | 0.4540 |
| ungrouped | klauspost | better-1MiB | 65728608 | 2.2105 | 0.3984 |
| ungrouped | lz4 | 3 | 81434811 | 2.3875 | 0.2928 |
| ungrouped | brotli | 6-128KiB | 62248908 | 5.7188 | 0.7002 |
| ungrouped | xz | 2-16MiB | 57125388 | 18.0812 | 2.1808 |
| ungrouped | zstd | 6-512KiB-serial | 64979454 | 2.7893 | 0.4315 |
