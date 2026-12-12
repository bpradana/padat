# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat-baseline | balanced | 2810784 | 652387 | 0.23210 | 22.95 | 70.97 | 12.3 | 9.6 |
| canterbury | padat | balanced | 2810784 | 640129 | 0.22774 | 19.75 | 73.53 | 13.5 | 9.6 |
| independent | padat-baseline | balanced | 11056876 | 2751191 | 0.24882 | 35.31 | 158.30 | 13.9 | 9.6 |
| independent | padat | balanced | 11056876 | 2686261 | 0.24295 | 34.52 | 184.09 | 13.9 | 9.6 |
| real-world | padat-baseline | balanced | 266647 | 103821 | 0.38936 | 14.17 | 35.37 | 9.6 | 9.6 |
| real-world | padat | balanced | 266647 | 105234 | 0.39466 | 8.92 | 35.24 | 9.6 | 9.6 |
| synthetic | padat-baseline | balanced | 6143921 | 1823220 | 0.29675 | 33.42 | 93.16 | 12.4 | 9.6 |
| synthetic | padat | balanced | 6143921 | 1818252 | 0.29594 | 31.85 | 97.44 | 14.5 | 9.6 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1357 | 640129 | padat-baseline balanced | 0.1168 | 652387 |
| independent | 0.3055 | 2686261 | padat-baseline balanced | 0.2987 | 2751191 |
| real-world | 0.0285 | 105234 | padat-baseline balanced | 0.0179 | 103821 |
| synthetic | 0.1840 | 1818252 | padat-baseline balanced | 0.1753 | 1823220 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat-baseline | balanced | 652387 | 0.1168 | 0.0378 |
| canterbury | padat | balanced | 640129 | 0.1357 | 0.0365 |
| independent | padat-baseline | balanced | 2751191 | 0.2987 | 0.0666 |
| independent | padat | balanced | 2686261 | 0.3055 | 0.0573 |
| real-world | padat-baseline | balanced | 103821 | 0.0179 | 0.0072 |
| synthetic | padat-baseline | balanced | 1823220 | 0.1753 | 0.0629 |
| synthetic | padat | balanced | 1818252 | 0.1840 | 0.0601 |
