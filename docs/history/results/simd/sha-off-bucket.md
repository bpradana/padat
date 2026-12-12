# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | balanced | 64026491 | 20444237 | 0.31931 | 28.63 | 167.51 | 12.5 | 6.9 |
| ungrouped | padat-baseline | balanced | 64026491 | 20444237 | 0.31931 | 32.39 | 166.93 | 12.4 | 7.3 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 2.1327 | 20444237 | padat-baseline balanced | 1.8849 | 20444237 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat | balanced | 20444237 | 2.1327 | 0.3645 |
| ungrouped | padat-baseline | balanced | 20444237 | 1.8849 | 0.3658 |
