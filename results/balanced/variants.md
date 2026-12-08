# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat-baseline | balanced | 2810784 | 690566 | 0.24568 | 23.24 | 61.56 | 14.4 | 9.9 |
| canterbury | padat | balanced | 2810784 | 639156 | 0.22739 | 24.09 | 76.95 | 12.4 | 9.9 |
| canterbury | padat-trial | screen | 2810784 | 639156 | 0.22739 | 24.93 | 74.26 | 12.4 | 9.9 |
| canterbury | padat-trial | depth | 2810784 | 646280 | 0.22993 | 26.13 | 75.14 | 12.4 | 9.9 |
| canterbury | padat-trial | short-window | 2810784 | 639760 | 0.22761 | 25.25 | 78.75 | 12.1 | 9.9 |
| independent | padat-baseline | balanced | 11056876 | 2928331 | 0.26484 | 31.51 | 109.98 | 16.2 | 9.9 |
| independent | padat | balanced | 11056876 | 2751191 | 0.24882 | 39.21 | 166.21 | 13.4 | 9.9 |
| independent | padat-trial | screen | 11056876 | 2751191 | 0.24882 | 40.22 | 165.71 | 13.4 | 9.9 |
| independent | padat-trial | depth | 11056876 | 2751191 | 0.24882 | 39.25 | 173.22 | 13.4 | 9.9 |
| independent | padat-trial | short-window | 11056876 | 2778994 | 0.25134 | 41.02 | 166.77 | 13.4 | 9.9 |
| real-world | padat-baseline | balanced | 266647 | 105634 | 0.39616 | 10.86 | 24.13 | 9.9 | 9.9 |
| real-world | padat | balanced | 266647 | 103821 | 0.38936 | 14.70 | 33.45 | 9.9 | 9.9 |
| real-world | padat-trial | screen | 266647 | 103821 | 0.38936 | 13.89 | 32.77 | 9.9 | 9.9 |
| real-world | padat-trial | depth | 266647 | 104357 | 0.39137 | 14.60 | 35.03 | 9.9 | 9.9 |
| real-world | padat-trial | short-window | 266647 | 103821 | 0.38936 | 14.36 | 33.36 | 9.9 | 9.9 |
| silesia | padat-baseline | balanced | 211938580 | 65589050 | 0.30947 | 27.34 | 122.90 | 21.0 | 9.8 |
| silesia | padat | balanced | 211938580 | 63299925 | 0.29867 | 34.13 | 206.33 | 21.4 | 9.8 |
| silesia | padat-trial | screen | 211938580 | 63299925 | 0.29867 | 33.94 | 205.98 | 21.4 | 9.8 |
| silesia | padat-trial | depth | 211938580 | 63497538 | 0.29960 | 35.58 | 199.03 | 21.2 | 9.8 |
| silesia | padat-trial | short-window | 211938580 | 63781597 | 0.30094 | 36.52 | 191.61 | 19.0 | 9.8 |
| synthetic | padat-baseline | balanced | 6143921 | 1833246 | 0.29838 | 25.96 | 82.42 | 13.2 | 9.9 |
| synthetic | padat | balanced | 6143921 | 1823220 | 0.29675 | 27.53 | 99.22 | 11.7 | 9.9 |
| synthetic | padat-trial | screen | 6143921 | 1823220 | 0.29675 | 30.62 | 91.15 | 11.9 | 9.9 |
| synthetic | padat-trial | depth | 6143921 | 1826530 | 0.29729 | 26.43 | 96.26 | 11.7 | 9.9 |
| synthetic | padat-trial | short-window | 6143921 | 1823167 | 0.29674 | 26.26 | 93.34 | 11.7 | 9.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1113 | 639156 | padat-trial screen | 0.1075 | 639156 |
| independent | 0.2689 | 2751191 | padat-trial screen | 0.2622 | 2751191 |
| real-world | 0.0173 | 103821 | — | — | — |
| silesia | 5.9226 | 63299925 | padat-trial depth | 5.6813 | 63497538 |
| synthetic | 0.2129 | 1823220 | padat-trial screen | 0.1914 | 1823220 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | balanced | 639156 | 0.1113 | 0.0348 |
| canterbury | padat-trial | screen | 639156 | 0.1075 | 0.0361 |
| canterbury | padat-trial | depth | 646280 | 0.1026 | 0.0357 |
| canterbury | padat-trial | short-window | 639760 | 0.1062 | 0.0340 |
| independent | padat-trial | screen | 2751191 | 0.2622 | 0.0636 |
| independent | padat-trial | depth | 2751191 | 0.2687 | 0.0609 |
| independent | padat-trial | short-window | 2778994 | 0.2571 | 0.0632 |
| real-world | padat | balanced | 103821 | 0.0173 | 0.0076 |
| real-world | padat-trial | depth | 104357 | 0.0174 | 0.0073 |
| silesia | padat | balanced | 63299925 | 5.9226 | 0.9796 |
| silesia | padat-trial | depth | 63497538 | 5.6813 | 1.0155 |
| silesia | padat-trial | short-window | 63781597 | 5.5349 | 1.0549 |
| synthetic | padat | balanced | 1823220 | 0.2129 | 0.0591 |
| synthetic | padat-trial | screen | 1823220 | 0.1914 | 0.0643 |
| synthetic | padat-trial | short-window | 1823167 | 0.2231 | 0.0628 |
