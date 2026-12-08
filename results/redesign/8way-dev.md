# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 125439417 | 42311372 | 0.33731 | 29.73 | 167.78 | 16.9 | 7.0 |
| ungrouped | padat | balanced | 125439417 | 41814025 | 0.33334 | 26.42 | 177.22 | 14.9 | 6.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 4.5284 | 41814025 | padat-baseline balanced | 4.0237 | 42311372 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 42311372 | 4.0237 | 0.7130 |
| ungrouped | padat | balanced | 41814025 | 4.5284 | 0.6750 |
