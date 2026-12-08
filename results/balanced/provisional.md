# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat-baseline | balanced | 2810784 | 690566 | 0.24568 | 20.49 | 60.39 | 14.4 | 10.0 |
| canterbury | padat | balanced | 2810784 | 652387 | 0.23210 | 23.48 | 70.20 | 12.4 | 10.0 |
| independent | padat-baseline | balanced | 11056876 | 2928331 | 0.26484 | 30.52 | 108.53 | 16.2 | 10.0 |
| independent | padat | balanced | 11056876 | 2751191 | 0.24882 | 37.22 | 155.75 | 13.9 | 10.0 |
| real-world | padat-baseline | balanced | 266647 | 105634 | 0.39616 | 13.87 | 30.82 | 10.0 | 10.0 |
| real-world | padat | balanced | 266647 | 103821 | 0.38936 | 13.75 | 33.87 | 10.0 | 10.0 |
| silesia | padat-baseline | balanced | 211938580 | 65589050 | 0.30947 | 25.46 | 114.58 | 20.9 | 10.3 |
| silesia | padat | balanced | 211938580 | 63329003 | 0.29881 | 33.82 | 191.79 | 19.6 | 10.0 |
| synthetic | padat-baseline | balanced | 6143921 | 1833246 | 0.29838 | 27.68 | 92.73 | 13.2 | 10.0 |
| synthetic | padat | balanced | 6143921 | 1823220 | 0.29675 | 36.11 | 98.92 | 11.8 | 10.0 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1142 | 652387 | — | — | — |
| independent | 0.2833 | 2751191 | — | — | — |
| real-world | 0.0185 | 103821 | padat-baseline balanced | 0.0183 | 105634 |
| silesia | 5.9755 | 63329003 | — | — | — |
| synthetic | 0.1623 | 1823220 | — | — | — |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | balanced | 652387 | 0.1142 | 0.0382 |
| independent | padat | balanced | 2751191 | 0.2833 | 0.0677 |
| real-world | padat-baseline | balanced | 105634 | 0.0183 | 0.0083 |
| real-world | padat | balanced | 103821 | 0.0185 | 0.0075 |
| silesia | padat | balanced | 63329003 | 5.9755 | 1.0538 |
| synthetic | padat | balanced | 1823220 | 0.1623 | 0.0592 |
