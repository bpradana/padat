# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| independent | padat | packed | 1066685 | 260626 | 0.24433 | 32.92 | 118.05 | 13.6 | 9.8 |
| independent | padat-trial | short-matches | 1066685 | 260123 | 0.24386 | 30.10 | 116.97 | 13.6 | 9.8 |
| independent | padat-trial | offset-entropy | 1066685 | 260626 | 0.24433 | 33.25 | 123.06 | 13.6 | 9.8 |
| independent | padat-trial | short-and-offset | 1066685 | 260123 | 0.24386 | 27.82 | 119.42 | 13.7 | 9.8 |
| silesia | padat | packed | 59061735 | 10520989 | 0.17814 | 48.57 | 223.05 | 19.2 | 9.8 |
| silesia | padat-trial | short-matches | 59061735 | 10522352 | 0.17816 | 44.79 | 225.67 | 19.4 | 9.8 |
| silesia | padat-trial | offset-entropy | 59061735 | 10520452 | 0.17813 | 48.62 | 232.23 | 19.2 | 9.8 |
| silesia | padat-trial | short-and-offset | 59061735 | 10521770 | 0.17815 | 44.30 | 223.86 | 19.5 | 9.8 |
| synthetic | padat | packed | 786432 | 393381 | 0.50021 | 27.78 | 134.05 | 9.8 | 9.8 |
| synthetic | padat-trial | short-matches | 786432 | 393381 | 0.50021 | 28.90 | 149.26 | 9.8 | 9.8 |
| synthetic | padat-trial | offset-entropy | 786432 | 393381 | 0.50021 | 31.82 | 150.59 | 9.8 | 9.8 |
| synthetic | padat-trial | short-and-offset | 786432 | 393381 | 0.50021 | 31.01 | 148.84 | 9.8 | 9.8 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| independent | padat-trial | short-matches | 260123 | 0.0338 | 0.0087 |
| independent | padat-trial | offset-entropy | 260626 | 0.0306 | 0.0083 |
| independent | padat-trial | short-and-offset | 260123 | 0.0366 | 0.0085 |
| silesia | padat-trial | offset-entropy | 10520452 | 1.1586 | 0.2425 |
| synthetic | padat-trial | offset-entropy | 393381 | 0.0236 | 0.0050 |
