# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat-baseline | balanced | 2810784 | 690566 | 0.24568 | 20.48 | 55.75 | 14.4 | 9.9 |
| canterbury | padat | balanced | 2810784 | 652387 | 0.23210 | 21.88 | 71.04 | 12.3 | 9.9 |
| independent | padat-baseline | balanced | 11056876 | 2928331 | 0.26484 | 29.08 | 102.89 | 16.2 | 9.9 |
| independent | padat | balanced | 11056876 | 2751191 | 0.24882 | 35.76 | 166.50 | 13.9 | 9.9 |
| real-world | padat-baseline | balanced | 266647 | 105634 | 0.39616 | 13.09 | 30.14 | 9.9 | 9.9 |
| real-world | padat | balanced | 266647 | 103821 | 0.38936 | 12.48 | 34.14 | 9.9 | 9.9 |
| silesia | padat-baseline | balanced | 211938580 | 65589050 | 0.30947 | 16.49 | 84.70 | 21.2 | 9.1 |
| silesia | padat | balanced | 211938580 | 63329003 | 0.29881 | 22.84 | 139.90 | 19.1 | 9.1 |
| synthetic | padat-baseline | balanced | 6143921 | 1833246 | 0.29838 | 25.67 | 87.26 | 13.2 | 9.9 |
| synthetic | padat | balanced | 6143921 | 1823220 | 0.29675 | 34.77 | 94.61 | 12.6 | 9.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1225 | 652387 | — | — | — |
| independent | 0.2949 | 2751191 | — | — | — |
| real-world | 0.0204 | 103821 | padat-baseline balanced | 0.0194 | 105634 |
| silesia | 8.8504 | 63329003 | — | — | — |
| synthetic | 0.1685 | 1823220 | — | — | — |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | balanced | 652387 | 0.1225 | 0.0377 |
| independent | padat | balanced | 2751191 | 0.2949 | 0.0633 |
| real-world | padat-baseline | balanced | 105634 | 0.0194 | 0.0084 |
| real-world | padat | balanced | 103821 | 0.0204 | 0.0074 |
| silesia | padat | balanced | 63329003 | 8.8504 | 1.4447 |
| synthetic | padat | balanced | 1823220 | 0.1685 | 0.0619 |
