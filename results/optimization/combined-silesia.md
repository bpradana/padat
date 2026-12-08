# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 211938580 | 62746953 | 0.29606 | 34.00 | 210.29 | 22.5 | 10.1 |
| ungrouped | padat | balanced | 211938580 | 62746953 | 0.29606 | 33.49 | 225.42 | 16.7 | 10.1 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 6.0359 | 62746953 | padat-baseline balanced | 5.9445 | 62746953 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 62746953 | 5.9445 | 0.9611 |
| ungrouped | padat | balanced | 62746953 | 6.0359 | 0.8966 |
