# Benchmark results

1 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | dictionary | balanced | 22567788 | 9926908 | 0.43987 | 18.52 | 82.16 | 20.2 | 20.2 |
| silesia | dictionary | no-history | 22567788 | 10057213 | 0.44564 | 33.46 | 102.19 | 20.2 | 20.2 |
| silesia | dictionary | no-repeat | 22567788 | 9931566 | 0.44008 | 18.71 | 97.93 | 20.2 | 20.2 |
| silesia | dictionary | plain-lanes | 22567788 | 13929929 | 0.61725 | 21.30 | 161.18 | 20.2 | 20.2 |
| silesia | dictionary | lz-ans | 22567788 | 9926908 | 0.43987 | 20.33 | 103.03 | 20.2 | 20.2 |
| silesia | dictionary | greedy | 22567788 | 10054666 | 0.44553 | 20.79 | 93.53 | 20.2 | 20.2 |
| silesia | dictionary | optimal | 22567788 | 9714645 | 0.43047 | 6.86 | 103.17 | 24.5 | 20.2 |
| silesia | dictionary | literal-context | 22567788 | 9926908 | 0.43987 | 18.71 | 91.31 | 20.2 | 20.2 |
| silesia | dictionary | extreme-no-bwt | 22567788 | 9401778 | 0.41660 | 2.17 | 71.98 | 68.8 | 20.2 |
| silesia | dictionary | extreme | 22567788 | 8476933 | 0.37562 | 1.41 | 27.68 | 108.2 | 21.2 |
| silesia | dictionary | bwt | 22567788 | 8611106 | 0.38157 | 4.53 | 33.67 | 25.7 | 22.4 |
| synthetic | dictionary | balanced | 1572864 | 442247 | 0.28117 | 32.50 | 101.71 | 22.4 | 22.4 |
| synthetic | dictionary | no-history | 1572864 | 444597 | 0.28267 | 43.20 | 122.76 | 22.4 | 22.4 |
| synthetic | dictionary | no-repeat | 1572864 | 442295 | 0.28120 | 36.34 | 111.34 | 22.4 | 22.4 |
| synthetic | dictionary | plain-lanes | 1572864 | 480398 | 0.30543 | 34.65 | 120.45 | 22.4 | 22.4 |
| synthetic | dictionary | lz-ans | 1572864 | 442520 | 0.28135 | 33.32 | 139.18 | 22.4 | 22.4 |
| synthetic | dictionary | greedy | 1572864 | 443223 | 0.28179 | 37.01 | 111.06 | 22.4 | 22.4 |
| synthetic | dictionary | optimal | 1572864 | 439370 | 0.27934 | 12.23 | 130.84 | 22.4 | 22.4 |
| synthetic | dictionary | literal-context | 1572864 | 442247 | 0.28117 | 37.39 | 135.92 | 22.4 | 22.4 |
| synthetic | dictionary | extreme-no-bwt | 1572864 | 438170 | 0.27858 | 4.64 | 125.80 | 22.4 | 22.4 |
| synthetic | dictionary | extreme | 1572864 | 429379 | 0.27299 | 3.80 | 67.78 | 23.3 | 22.4 |
| synthetic | dictionary | bwt | 1572864 | 433782 | 0.27579 | 2.41 | 47.92 | 22.4 | 22.4 |
