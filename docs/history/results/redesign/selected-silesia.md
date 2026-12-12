# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 211938580 | 63504162 | 0.29963 | 73.72 | 619.14 | 8.4 | 8.4 |
| ungrouped | zstd | 8-1MiB-serial | 211938580 | 62677913 | 0.29574 | 54.72 | 647.10 | 8.4 | 8.4 |
| ungrouped | zstd | 3-1MiB | 211938580 | 66062549 | 0.31171 | 155.19 | 603.92 | 24.1 | 8.4 |
| ungrouped | zstd | 6-1MiB | 211938580 | 63408871 | 0.29919 | 73.52 | 644.83 | 24.6 | 8.4 |
| ungrouped | zstd | 8-1MiB | 211938580 | 62556015 | 0.29516 | 55.02 | 648.21 | 24.6 | 8.4 |
| ungrouped | klauspost | fastest-1MiB | 211938580 | 73867912 | 0.34853 | 206.74 | 480.31 | 8.4 | 8.4 |
| ungrouped | klauspost | default-1MiB | 211938580 | 67945922 | 0.32059 | 145.72 | 425.75 | 8.4 | 8.4 |
| ungrouped | klauspost | better-1MiB | 211938580 | 65728608 | 0.31013 | 90.99 | 558.62 | 10.9 | 8.4 |
| ungrouped | lz4 | 3 | 211938580 | 81434811 | 0.38424 | 86.38 | 739.43 | 14.2 | 30.6 |
| ungrouped | gzip | 6 | 211938580 | 68227893 | 0.32192 | 25.05 | 153.90 | 8.4 | 8.4 |
| ungrouped | brotli | 6-128KiB | 211938580 | 62248908 | 0.29371 | 36.86 | 285.41 | 8.4 | 8.4 |
| ungrouped | xz | 2-16MiB | 211938580 | 57125388 | 0.26954 | 11.87 | 97.03 | 9.4 | 8.4 |
| ungrouped | padat-baseline | balanced | 211938580 | 62746953 | 0.29606 | 39.74 | 228.13 | 16.9 | 8.4 |
| ungrouped | padat | balanced | 211938580 | 62509424 | 0.29494 | 38.89 | 255.80 | 13.3 | 8.4 |
| ungrouped | zstd | 6-512KiB-serial | 211938580 | 64979454 | 0.30660 | 73.31 | 574.82 | 8.4 | 8.4 |
| ungrouped | zstd | 8-512KiB-serial | 211938580 | 64261909 | 0.30321 | 57.25 | 611.43 | 8.4 | 8.4 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 5.1979 | 62509424 | zstd 8-1MiB | 3.6737 | 62556015 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 6-1MiB-serial | 63504162 | 2.7417 | 0.3265 |
| ungrouped | zstd | 3-1MiB | 66062549 | 1.3024 | 0.3347 |
| ungrouped | zstd | 6-1MiB | 63408871 | 2.7490 | 0.3134 |
| ungrouped | zstd | 8-1MiB | 62556015 | 3.6737 | 0.3118 |
| ungrouped | klauspost | fastest-1MiB | 73867912 | 0.9776 | 0.4208 |
| ungrouped | klauspost | better-1MiB | 65728608 | 2.2213 | 0.3618 |
| ungrouped | lz4 | 3 | 81434811 | 2.3398 | 0.2733 |
| ungrouped | brotli | 6-128KiB | 62248908 | 5.4835 | 0.7082 |
| ungrouped | xz | 2-16MiB | 57125388 | 17.0231 | 2.0831 |
| ungrouped | padat | balanced | 62509424 | 5.1979 | 0.7902 |
