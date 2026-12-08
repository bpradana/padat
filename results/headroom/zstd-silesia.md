# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | zstd | 1 | 211938580 | 73276889 | 0.34575 | 164.20 | 508.39 | 15.2 | 8.2 |
| ungrouped | zstd | 2 | 211938580 | 69392889 | 0.32742 | 160.16 | 488.41 | 24.9 | 8.2 |
| ungrouped | zstd | 3 | 211938580 | 66216521 | 0.31243 | 126.93 | 444.35 | 41.1 | 8.2 |
| ungrouped | zstd | 4 | 211938580 | 65060298 | 0.30698 | 110.86 | 438.10 | 45.0 | 8.2 |
| ungrouped | zstd | 5 | 211938580 | 62852514 | 0.29656 | 67.28 | 437.82 | 42.2 | 8.2 |
| ungrouped | zstd | 6 | 211938580 | 61352016 | 0.28948 | 46.56 | 418.59 | 44.9 | 8.2 |
| ungrouped | zstd | 7 | 211938580 | 60400801 | 0.28499 | 41.21 | 414.63 | 44.8 | 8.2 |
| ungrouped | zstd | 8 | 211938580 | 59819987 | 0.28225 | 34.13 | 424.51 | 44.8 | 8.2 |
| ungrouped | zstd | 9 | 211938580 | 59182131 | 0.27924 | 31.78 | 402.60 | 68.6 | 8.2 |
| ungrouped | zstd | 10 | 211938580 | 58496498 | 0.27601 | 23.85 | 396.31 | 78.6 | 8.2 |
| ungrouped | zstd | 12 | 211938580 | 58033888 | 0.27382 | 14.71 | 351.52 | 98.6 | 8.2 |
| ungrouped | zstd | 15 | 211938580 | 57013315 | 0.26901 | 5.27 | 390.22 | 122.6 | 8.2 |
| ungrouped | zstd | 6-1MiB-window | 211938580 | 63408871 | 0.29919 | 53.74 | 446.73 | 23.5 | 8.2 |
| ungrouped | zstd | 9-2MiB-window | 211938580 | 60337015 | 0.28469 | 38.21 | 454.47 | 42.2 | 8.2 |
| ungrouped | zstd | 12-4MiB-window | 211938580 | 59612539 | 0.28127 | 23.93 | 416.84 | 61.2 | 8.2 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | zstd | 1 | 73276889 | 1.2309 | 0.3976 |
| ungrouped | zstd | 2 | 69392889 | 1.2620 | 0.4138 |
| ungrouped | zstd | 3 | 66216521 | 1.5924 | 0.4549 |
| ungrouped | zstd | 4 | 65060298 | 1.8231 | 0.4614 |
| ungrouped | zstd | 5 | 62852514 | 3.0043 | 0.4617 |
| ungrouped | zstd | 6 | 61352016 | 4.3413 | 0.4829 |
| ungrouped | zstd | 7 | 60400801 | 4.9045 | 0.4875 |
| ungrouped | zstd | 8 | 59819987 | 5.9227 | 0.4761 |
| ungrouped | zstd | 9 | 59182131 | 6.3604 | 0.5020 |
| ungrouped | zstd | 10 | 58496498 | 8.4740 | 0.5100 |
| ungrouped | zstd | 12 | 58033888 | 13.7413 | 0.5750 |
| ungrouped | zstd | 15 | 57013315 | 38.3893 | 0.5180 |
| ungrouped | zstd | 6-1MiB-window | 63408871 | 3.7614 | 0.4524 |
| ungrouped | zstd | 9-2MiB-window | 60337015 | 5.2902 | 0.4447 |
| ungrouped | zstd | 12-4MiB-window | 59612539 | 8.4457 | 0.4849 |
