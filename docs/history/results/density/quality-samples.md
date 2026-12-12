# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v3.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 3670016 | 1180887 | 0.32177 | 18.81 | 92.84 | 12.4 | 8.9 |
| ungrouped | padat | balanced | 3670016 | 1173958 | 0.31988 | 18.51 | 100.67 | 12.2 | 8.9 |
| ungrouped | quality | high | 3670016 | 1078789 | 0.29395 | 7.36 | 35.63 | 34.0 | 8.9 |
| ungrouped | quality | extreme | 3670016 | 981634 | 0.26747 | 0.96 | 21.27 | 52.4 | 8.9 |
| ungrouped | ablation | no-literal-context | 3670016 | 1176570 | 0.32059 | 18.75 | 96.05 | 12.4 | 8.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 0.1890 | 1173958 | padat-baseline balanced | 0.1861 | 1180887 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 1180887 | 0.1861 | 0.0377 |
| ungrouped | padat | balanced | 1173958 | 0.1890 | 0.0348 |
| ungrouped | quality | high | 1078789 | 0.4755 | 0.0982 |
| ungrouped | quality | extreme | 981634 | 3.6562 | 0.1646 |
| ungrouped | ablation | no-literal-context | 1176570 | 0.1867 | 0.0364 |
