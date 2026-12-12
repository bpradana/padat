# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 125439417 | 42091098 | 0.33555 | 34.35 | 197.60 | 13.6 | 6.8 |
| ungrouped | padat | balanced | 125439417 | 41941843 | 0.33436 | 33.56 | 212.57 | 14.6 | 7.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 3.5643 | 41941843 | padat-baseline balanced | 3.4827 | 42091098 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 42091098 | 3.4827 | 0.6054 |
| ungrouped | padat | balanced | 41941843 | 3.5643 | 0.5628 |
