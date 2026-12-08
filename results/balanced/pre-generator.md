# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat-baseline | balanced | 2810784 | 690566 | 0.24568 | 19.86 | 56.73 | 14.4 | 10.0 |
| canterbury | padat | balanced | 2810784 | 652387 | 0.23210 | 23.00 | 74.77 | 12.4 | 10.0 |
| independent | padat-baseline | balanced | 11056876 | 2928331 | 0.26484 | 28.08 | 102.20 | 16.0 | 10.0 |
| independent | padat | balanced | 11056876 | 2751191 | 0.24882 | 36.51 | 176.04 | 13.8 | 10.0 |
| real-world | padat-baseline | balanced | 266647 | 105634 | 0.39616 | 13.39 | 29.16 | 10.0 | 10.0 |
| real-world | padat | balanced | 266647 | 103821 | 0.38936 | 12.36 | 33.53 | 10.0 | 10.0 |
| silesia | padat-baseline | balanced | 211938580 | 65589050 | 0.30947 | 24.45 | 109.55 | 21.0 | 9.4 |
| silesia | padat | balanced | 211938580 | 63329003 | 0.29881 | 32.69 | 194.99 | 19.2 | 9.4 |
| synthetic | padat-baseline | balanced | 6143921 | 1833246 | 0.29838 | 25.91 | 88.69 | 13.2 | 10.0 |
| synthetic | padat | balanced | 6143921 | 1823220 | 0.29675 | 35.21 | 94.97 | 11.9 | 10.0 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1166 | 652387 | — | — | — |
| independent | 0.2888 | 2751191 | — | — | — |
| real-world | 0.0206 | 103821 | padat-baseline balanced | 0.0190 | 105634 |
| silesia | 6.1832 | 63329003 | — | — | — |
| synthetic | 0.1664 | 1823220 | — | — | — |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | balanced | 652387 | 0.1166 | 0.0358 |
| independent | padat | balanced | 2751191 | 0.2888 | 0.0599 |
| real-world | padat-baseline | balanced | 105634 | 0.0190 | 0.0087 |
| real-world | padat | balanced | 103821 | 0.0206 | 0.0076 |
| silesia | padat | balanced | 63329003 | 6.1832 | 1.0366 |
| synthetic | padat | balanced | 1823220 | 0.1664 | 0.0617 |
