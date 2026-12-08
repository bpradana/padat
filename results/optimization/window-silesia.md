# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | balanced | 211938580 | 62746953 | 0.29606 | 37.80 | 216.23 | 16.9 | 9.7 |
| ungrouped | padat-trial | 768KiB | 211938580 | 62430510 | 0.29457 | 35.26 | 241.35 | 17.4 | 9.7 |
| ungrouped | padat-trial | 1MiB | 211938580 | 62142601 | 0.29321 | 33.07 | 246.16 | 22.4 | 9.7 |
| ungrouped | padat-trial | 1MiB-depth12 | 211938580 | 61672735 | 0.29099 | 28.85 | 240.46 | 22.4 | 9.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 5.3475 | 62746953 | — | — | — |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat | balanced | 62746953 | 5.3475 | 0.9347 |
| ungrouped | padat-trial | 768KiB | 62430510 | 5.7326 | 0.8375 |
| ungrouped | padat-trial | 1MiB | 62142601 | 6.1120 | 0.8211 |
| ungrouped | padat-trial | 1MiB-depth12 | 61672735 | 7.0058 | 0.8406 |
