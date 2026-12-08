# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 8-1MiB | 211938580 | 62556015 | 0.29516 | 51.74 | 606.65 | 24.6 | 10.2 |
| ungrouped | klauspost | fastest-1MiB | 211938580 | 73867912 | 0.34853 | 189.88 | 420.33 | 10.2 | 10.2 |
| ungrouped | klauspost | default-1MiB | 211938580 | 67945922 | 0.32059 | 135.31 | 343.11 | 10.2 | 10.2 |
| ungrouped | klauspost | better-1MiB | 211938580 | 65728608 | 0.31013 | 85.87 | 462.82 | 10.9 | 10.2 |
| ungrouped | lz4 | 3 | 211938580 | 81434811 | 0.38424 | 80.03 | 556.48 | 14.3 | 30.6 |
| ungrouped | gzip | 6 | 211938580 | 68227893 | 0.32192 | 23.44 | 145.17 | 10.2 | 10.2 |
| ungrouped | brotli | 6-128KiB | 211938580 | 62248908 | 0.29371 | 32.63 | 280.29 | 10.2 | 10.2 |
| ungrouped | xz | 2-16MiB | 211938580 | 57125388 | 0.26954 | 10.80 | 88.95 | 10.2 | 10.2 |
| ungrouped | padat-baseline | balanced | 211938580 | 62746953 | 0.29606 | 33.97 | 200.25 | 21.6 | 10.2 |
| ungrouped | padat | balanced | 211938580 | 62746953 | 0.29606 | 37.14 | 225.20 | 16.9 | 10.2 |
| ungrouped | zstd | 3-1MiB | 211938580 | 66062549 | 0.31171 | 135.26 | 479.37 | 24.0 | 10.2 |
| ungrouped | zstd | 6-1MiB | 211938580 | 63408871 | 0.29919 | 64.72 | 577.59 | 23.5 | 10.2 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 5.4421 | 62746953 | zstd 8-1MiB | 3.9068 | 62556015 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 8-1MiB | 62556015 | 3.9068 | 0.3332 |
| ungrouped | klauspost | fastest-1MiB | 73867912 | 1.0645 | 0.4809 |
| ungrouped | klauspost | default-1MiB | 67945922 | 1.4938 | 0.5891 |
| ungrouped | klauspost | better-1MiB | 65728608 | 2.3539 | 0.4367 |
| ungrouped | lz4 | 3 | 81434811 | 2.5254 | 0.3632 |
| ungrouped | brotli | 6-128KiB | 62248908 | 6.1949 | 0.7211 |
| ungrouped | xz | 2-16MiB | 57125388 | 18.7231 | 2.2723 |
| ungrouped | zstd | 3-1MiB | 66062549 | 1.4943 | 0.4216 |
| ungrouped | zstd | 6-1MiB | 63408871 | 3.1228 | 0.3499 |
