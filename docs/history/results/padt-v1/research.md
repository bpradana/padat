# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | high | 176692 | 54405 | 0.30791 | 2.97 | 14.21 | 10.9 | 10.6 |
| canterbury | padat | extreme | 176692 | 54405 | 0.30791 | 1.52 | 13.57 | 13.2 | 10.6 |
| canterbury | zpaq | 3 | 176692 | 50326 | 0.28482 | 2.82 | 3.07 | 10.6 | 10.6 |
| canterbury | zpaq | 5 | 176692 | 45009 | 0.25473 | 0.23 | 0.23 | 88.3 | 88.2 |
| independent | padat | high | 707325 | 206445 | 0.29187 | 6.65 | 33.53 | 13.7 | 9.6 |
| independent | padat | extreme | 707325 | 178364 | 0.25217 | 1.16 | 18.40 | 27.5 | 10.6 |
| independent | zpaq | 3 | 707325 | 158482 | 0.22406 | 3.43 | 3.55 | 10.6 | 10.6 |
| independent | zpaq | 5 | 707325 | 137028 | 0.19373 | 0.29 | 0.28 | 89.1 | 88.9 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | high | 54405 | 0.0568 | 0.0119 |
| canterbury | zpaq | 3 | 50326 | 0.0598 | 0.0549 |
| canterbury | zpaq | 5 | 45009 | 0.7243 | 0.7366 |
| independent | padat | high | 206445 | 0.1015 | 0.0201 |
| independent | padat | extreme | 178364 | 0.5799 | 0.0367 |
| independent | zpaq | 3 | 158482 | 0.1966 | 0.1898 |
| independent | zpaq | 5 | 137028 | 2.3669 | 2.3696 |
