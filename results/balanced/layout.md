# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| independent | padat-baseline | balanced | 1569626 | 420493 | 0.26789 | 25.46 | 87.63 | 14.5 | 9.7 |
| independent | padat | balanced | 1569626 | 419613 | 0.26733 | 29.98 | 104.40 | 13.7 | 9.7 |
| independent | padat-trial | packed | 1569626 | 397165 | 0.25303 | 27.77 | 100.05 | 13.6 | 9.7 |
| independent | padat-trial | screen | 1569626 | 419613 | 0.26733 | 29.95 | 104.57 | 13.7 | 9.7 |
| independent | padat-trial | adaptive-depth | 1569626 | 419613 | 0.26733 | 30.61 | 92.36 | 13.7 | 9.7 |
| independent | padat-trial | packed-interleaved | 1569626 | 397370 | 0.25316 | 30.65 | 114.16 | 13.6 | 9.7 |
| independent | padat-trial | packed-screen | 1569626 | 397165 | 0.25303 | 31.36 | 114.47 | 13.6 | 9.7 |
| independent | padat-trial | all | 1569626 | 397370 | 0.25316 | 30.61 | 127.38 | 13.6 | 9.7 |
| silesia | padat-baseline | balanced | 111123987 | 38532609 | 0.34675 | 23.02 | 108.93 | 21.2 | 9.7 |
| silesia | padat | balanced | 111123987 | 38423311 | 0.34577 | 27.51 | 144.91 | 21.8 | 9.7 |
| silesia | padat-trial | packed | 111123987 | 37217162 | 0.33492 | 27.79 | 155.36 | 22.2 | 9.7 |
| silesia | padat-trial | screen | 111123987 | 38477430 | 0.34626 | 27.24 | 143.92 | 21.6 | 9.7 |
| silesia | padat-trial | adaptive-depth | 111123987 | 38498492 | 0.34645 | 29.18 | 147.83 | 21.7 | 9.7 |
| silesia | padat-trial | packed-interleaved | 111123987 | 37230826 | 0.33504 | 29.35 | 177.09 | 22.2 | 9.7 |
| silesia | padat-trial | packed-screen | 111123987 | 37282257 | 0.33550 | 28.11 | 157.96 | 21.5 | 9.7 |
| silesia | padat-trial | all | 111123987 | 37403952 | 0.33660 | 30.40 | 156.61 | 21.6 | 9.7 |
| synthetic | padat-baseline | balanced | 1302528 | 426184 | 0.32720 | 29.30 | 101.60 | 10.9 | 9.7 |
| synthetic | padat | balanced | 1302528 | 426184 | 0.32720 | 28.63 | 122.63 | 10.5 | 9.7 |
| synthetic | padat-trial | packed | 1302528 | 426184 | 0.32720 | 29.74 | 120.99 | 10.3 | 9.7 |
| synthetic | padat-trial | screen | 1302528 | 426184 | 0.32720 | 38.27 | 124.15 | 10.5 | 9.7 |
| synthetic | padat-trial | adaptive-depth | 1302528 | 426184 | 0.32720 | 30.06 | 107.42 | 10.5 | 9.7 |
| synthetic | padat-trial | packed-interleaved | 1302528 | 426364 | 0.32734 | 29.86 | 143.63 | 10.3 | 9.7 |
| synthetic | padat-trial | packed-screen | 1302528 | 426184 | 0.32720 | 43.84 | 120.09 | 10.3 | 9.7 |
| synthetic | padat-trial | all | 1302528 | 426364 | 0.32734 | 45.66 | 133.08 | 10.3 | 9.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| independent | 0.0499 | 419613 | padat-trial packed-screen | 0.0477 | 397165 |
| silesia | 3.8524 | 38423311 | padat-trial packed | 3.8131 | 37217162 |
| synthetic | 0.0434 | 426184 | padat-baseline balanced | 0.0424 | 426184 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| independent | padat-trial | packed-screen | 397165 | 0.0477 | 0.0131 |
| independent | padat-trial | all | 397370 | 0.0489 | 0.0118 |
| silesia | padat-trial | packed | 37217162 | 3.8131 | 0.6822 |
| silesia | padat-trial | packed-interleaved | 37230826 | 3.6103 | 0.5984 |
| silesia | padat-trial | all | 37403952 | 3.4860 | 0.6767 |
| synthetic | padat-trial | screen | 426184 | 0.0325 | 0.0100 |
| synthetic | padat-trial | packed-interleaved | 426364 | 0.0416 | 0.0086 |
| synthetic | padat-trial | packed-screen | 426184 | 0.0283 | 0.0103 |
| synthetic | padat-trial | all | 426364 | 0.0272 | 0.0093 |
