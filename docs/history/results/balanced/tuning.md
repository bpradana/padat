# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | padat-baseline | balanced | 32760234 | 13354895 | 0.40766 | 12.59 | 71.71 | 21.0 | 9.6 |
| silesia | padat | balanced | 32760234 | 13354098 | 0.40763 | 13.60 | 95.07 | 20.3 | 9.6 |
| silesia | padat-trial | block-local | 32760234 | 13354895 | 0.40766 | 13.46 | 99.07 | 20.4 | 9.6 |
| silesia | padat-trial | depth-3 | 32760234 | 13678721 | 0.41754 | 19.61 | 94.43 | 19.7 | 9.6 |
| silesia | padat-trial | depth-5 | 32760234 | 13494357 | 0.41191 | 16.95 | 94.06 | 19.6 | 9.6 |
| silesia | padat-trial | greedy | 32760234 | 13528995 | 0.41297 | 17.44 | 93.74 | 19.7 | 9.6 |
| silesia | padat-trial | short-window | 32760234 | 13365159 | 0.40797 | 16.98 | 96.60 | 19.2 | 9.6 |
| silesia | padat-trial | interleaved | 32760234 | 13357734 | 0.40774 | 14.27 | 99.26 | 19.8 | 9.6 |
| silesia | padat-trial | depth-3-interleaved | 32760234 | 13682381 | 0.41765 | 18.90 | 94.81 | 19.6 | 9.6 |
| synthetic | padat-baseline | balanced | 1302528 | 426184 | 0.32720 | 18.29 | 76.02 | 10.8 | 9.6 |
| synthetic | padat | balanced | 1302528 | 426184 | 0.32720 | 19.54 | 99.93 | 10.5 | 9.6 |
| synthetic | padat-trial | block-local | 1302528 | 426184 | 0.32720 | 19.16 | 104.49 | 11.0 | 9.6 |
| synthetic | padat-trial | depth-3 | 1302528 | 426184 | 0.32720 | 21.84 | 108.15 | 10.5 | 9.6 |
| synthetic | padat-trial | depth-5 | 1302528 | 426184 | 0.32720 | 19.45 | 100.72 | 10.5 | 9.6 |
| synthetic | padat-trial | greedy | 1302528 | 426184 | 0.32720 | 20.45 | 105.55 | 10.5 | 9.6 |
| synthetic | padat-trial | short-window | 1302528 | 426184 | 0.32720 | 20.53 | 108.48 | 10.2 | 9.6 |
| synthetic | padat-trial | interleaved | 1302528 | 426364 | 0.32734 | 20.67 | 112.04 | 10.5 | 9.6 |
| synthetic | padat-trial | depth-3-interleaved | 1302528 | 426364 | 0.32734 | 21.41 | 107.98 | 10.5 | 9.6 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| silesia | 2.2981 | 13354098 | padat-trial interleaved | 2.1896 | 13357734 |
| synthetic | 0.0636 | 426184 | padat-trial depth-3 | 0.0569 | 426184 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| silesia | padat | balanced | 13354098 | 2.2981 | 0.3286 |
| silesia | padat-trial | block-local | 13354895 | 2.3215 | 0.3153 |
| silesia | padat-trial | depth-3 | 13678721 | 1.5934 | 0.3308 |
| silesia | padat-trial | greedy | 13528995 | 1.7915 | 0.3333 |
| silesia | padat-trial | short-window | 13365159 | 1.8396 | 0.3234 |
| silesia | padat-trial | interleaved | 13357734 | 2.1896 | 0.3147 |
| silesia | padat-trial | depth-3-interleaved | 13682381 | 1.6528 | 0.3295 |
| synthetic | padat-trial | depth-3 | 426184 | 0.0569 | 0.0115 |
| synthetic | padat-trial | short-window | 426184 | 0.0605 | 0.0115 |
| synthetic | padat-trial | interleaved | 426364 | 0.0601 | 0.0111 |
