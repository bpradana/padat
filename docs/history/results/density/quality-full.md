# Benchmark results

1 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v3.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | ablation | no-literal-context | 211938580 | 62031857 | 0.29269 | 30.52 | 125.12 | 13.6 | 8.7 |
| ungrouped | padat-baseline | balanced | 211938580 | 62509424 | 0.29494 | 33.91 | 145.02 | 13.4 | 8.7 |
| ungrouped | padat | balanced | 211938580 | 61610729 | 0.29070 | 31.34 | 190.96 | 15.1 | 8.7 |
| ungrouped | quality | high | 211938580 | 60772838 | 0.28675 | 10.68 | 110.03 | 56.6 | 11.4 |
| ungrouped | quality | extreme | 211938580 | 54037558 | 0.25497 | 0.75 | 41.51 | 189.9 | 16.2 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 6.4499 | 61610729 | padat-baseline balanced | 5.9611 | 62509424 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 62509424 | 5.9611 | 1.3938 |
| ungrouped | padat | balanced | 61610729 | 6.4499 | 1.0584 |
| ungrouped | quality | high | 60772838 | 18.9223 | 1.8370 |
| ungrouped | quality | extreme | 54037558 | 268.5508 | 4.8687 |
