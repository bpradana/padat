# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v3.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 211938580 | 63504162 | 0.29963 | 63.70 | 553.73 | 9.2 | 9.2 |
| ungrouped | zstd | 8-1MiB-serial | 211938580 | 62677913 | 0.29574 | 47.15 | 558.13 | 9.2 | 9.2 |
| ungrouped | zstd | 3-1MiB | 211938580 | 66062549 | 0.31171 | 126.69 | 505.73 | 25.5 | 9.2 |
| ungrouped | zstd | 6-1MiB | 211938580 | 63408871 | 0.29919 | 60.68 | 518.45 | 24.2 | 9.2 |
| ungrouped | zstd | 8-1MiB | 211938580 | 62556015 | 0.29516 | 45.41 | 539.98 | 24.6 | 9.2 |
| ungrouped | klauspost | fastest-1MiB | 211938580 | 73867912 | 0.34853 | 173.16 | 356.87 | 9.2 | 9.2 |
| ungrouped | klauspost | default-1MiB | 211938580 | 67945922 | 0.32059 | 116.67 | 286.32 | 9.2 | 9.2 |
| ungrouped | klauspost | better-1MiB | 211938580 | 65728608 | 0.31013 | 76.43 | 421.33 | 11.0 | 9.2 |
| ungrouped | lz4 | 3 | 211938580 | 81434811 | 0.38424 | 75.74 | 477.71 | 14.3 | 30.6 |
| ungrouped | gzip | 6 | 211938580 | 68227893 | 0.32192 | 21.49 | 132.10 | 9.2 | 9.2 |
| ungrouped | brotli | 6-128KiB | 211938580 | 62248908 | 0.29371 | 29.98 | 222.02 | 9.2 | 9.2 |
| ungrouped | xz | 2-16MiB | 211938580 | 57125388 | 0.26954 | 9.63 | 79.62 | 9.4 | 9.2 |
| ungrouped | padat-baseline | balanced | 211938580 | 62509424 | 0.29494 | 33.39 | 185.62 | 13.9 | 9.2 |
| ungrouped | padat | balanced | 211938580 | 61610729 | 0.29070 | 30.32 | 181.30 | 16.4 | 9.2 |
| ungrouped | zstd | 6-512KiB-serial | 211938580 | 64979454 | 0.30660 | 65.34 | 442.29 | 9.2 | 9.2 |
| ungrouped | zstd | 8-512KiB-serial | 211938580 | 64261909 | 0.30321 | 49.17 | 550.62 | 9.2 | 9.2 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 6.6653 | 61610729 | padat-baseline balanced | 6.0526 | 62509424 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 63504162 | 3.1732 | 0.3650 |
| ungrouped | zstd | 8-1MiB-serial | 62677913 | 4.2866 | 0.3621 |
| ungrouped | zstd | 3-1MiB | 66062549 | 1.5954 | 0.3997 |
| ungrouped | zstd | 6-1MiB | 63408871 | 3.3308 | 0.3899 |
| ungrouped | zstd | 8-1MiB | 62556015 | 4.4513 | 0.3743 |
| ungrouped | klauspost | fastest-1MiB | 73867912 | 1.1672 | 0.5664 |
| ungrouped | klauspost | better-1MiB | 65728608 | 2.6444 | 0.4797 |
| ungrouped | brotli | 6-128KiB | 62248908 | 6.7426 | 0.9104 |
| ungrouped | xz | 2-16MiB | 57125388 | 20.9828 | 2.5387 |
| ungrouped | padat-baseline | balanced | 62509424 | 6.0526 | 1.0889 |
| ungrouped | padat | balanced | 61610729 | 6.6653 | 1.1148 |
| ungrouped | zstd | 6-512KiB-serial | 64979454 | 3.0933 | 0.4570 |
