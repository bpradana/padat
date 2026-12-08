# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | dictionary | balanced | 22567788 | 9374691 | 0.41540 | 12.84 | 73.91 | 23.5 | 23.5 |
| silesia | dictionary | dense-history | 22567788 | 9390667 | 0.41611 | 14.71 | 87.87 | 23.5 | 23.5 |
| silesia | dictionary | sparse-history | 22567788 | 9386409 | 0.41592 | 18.58 | 95.02 | 23.5 | 23.5 |
| silesia | dictionary | no-predictor | 22567788 | 9952048 | 0.44098 | 20.03 | 94.39 | 23.5 | 23.5 |
| silesia | dictionary | planes | 22567788 | 12980816 | 0.57519 | 69.49 | 84.81 | 23.5 | 23.5 |
| silesia | dictionary | no-history | 22567788 | 9477417 | 0.41995 | 22.74 | 96.21 | 23.5 | 23.5 |
| silesia | dictionary | no-repeat | 22567788 | 9379701 | 0.41562 | 14.71 | 86.16 | 23.5 | 23.5 |
| silesia | dictionary | plain-lanes | 22567788 | 14061618 | 0.62308 | 15.72 | 117.61 | 23.5 | 23.5 |
| silesia | dictionary | lz-ans | 22567788 | 9952048 | 0.44098 | 14.50 | 82.06 | 23.5 | 23.5 |
| silesia | dictionary | greedy | 22567788 | 9425386 | 0.41765 | 13.32 | 81.63 | 23.5 | 23.5 |
| silesia | dictionary | optimal | 22567788 | 9300078 | 0.41210 | 5.46 | 79.13 | 25.5 | 23.5 |
| silesia | dictionary | literal-context | 22567788 | 9374691 | 0.41540 | 11.74 | 80.41 | 23.5 | 23.5 |
| silesia | dictionary | extreme-no-bwt | 22567788 | 8993050 | 0.39849 | 1.87 | 84.15 | 68.2 | 23.5 |
| silesia | dictionary | extreme | 22567788 | 8476933 | 0.37562 | 1.24 | 26.22 | 106.0 | 23.5 |
| silesia | dictionary | bwt | 22567788 | 8611106 | 0.38157 | 4.17 | 30.79 | 26.0 | 23.7 |
| synthetic | dictionary | balanced | 1572864 | 442437 | 0.28129 | 31.73 | 95.19 | 23.7 | 23.7 |
| synthetic | dictionary | dense-history | 1572864 | 442247 | 0.28117 | 28.96 | 115.21 | 23.7 | 23.7 |
| synthetic | dictionary | sparse-history | 1572864 | 442518 | 0.28135 | 33.76 | 106.52 | 23.7 | 23.7 |
| synthetic | dictionary | no-predictor | 1572864 | 442437 | 0.28129 | 34.44 | 109.35 | 23.7 | 23.7 |
| synthetic | dictionary | planes | 1572864 | 636341 | 0.40457 | 55.60 | 66.69 | 23.7 | 23.7 |
| synthetic | dictionary | no-history | 1572864 | 444597 | 0.28267 | 43.36 | 113.83 | 23.7 | 23.7 |
| synthetic | dictionary | no-repeat | 1572864 | 442485 | 0.28132 | 30.45 | 108.41 | 23.7 | 23.7 |
| synthetic | dictionary | plain-lanes | 1572864 | 480747 | 0.30565 | 34.00 | 125.31 | 23.7 | 23.7 |
| synthetic | dictionary | lz-ans | 1572864 | 442710 | 0.28147 | 31.83 | 115.03 | 23.7 | 23.7 |
| synthetic | dictionary | greedy | 1572864 | 443405 | 0.28191 | 32.94 | 120.75 | 23.7 | 23.7 |
| synthetic | dictionary | optimal | 1572864 | 439547 | 0.27946 | 10.72 | 105.46 | 23.7 | 23.7 |
| synthetic | dictionary | literal-context | 1572864 | 442437 | 0.28129 | 31.52 | 119.92 | 23.7 | 23.7 |
| synthetic | dictionary | extreme-no-bwt | 1572864 | 438170 | 0.27858 | 4.45 | 114.93 | 23.7 | 23.7 |
| synthetic | dictionary | extreme | 1572864 | 429379 | 0.27299 | 3.72 | 58.26 | 23.7 | 23.7 |
| synthetic | dictionary | bwt | 1572864 | 433782 | 0.27579 | 2.48 | 39.24 | 23.7 | 23.7 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| silesia | dictionary | balanced | 9374691 | 1.6760 | 0.2912 |
| silesia | dictionary | sparse-history | 9386409 | 1.1581 | 0.2265 |
| silesia | dictionary | planes | 12980816 | 0.3097 | 0.2538 |
| silesia | dictionary | no-history | 9477417 | 0.9465 | 0.2237 |
| silesia | dictionary | no-repeat | 9379701 | 1.4630 | 0.2498 |
| silesia | dictionary | plain-lanes | 14061618 | 1.3692 | 0.1830 |
| silesia | dictionary | optimal | 9300078 | 3.9438 | 0.2720 |
| silesia | dictionary | literal-context | 9374691 | 1.8334 | 0.2676 |
| silesia | dictionary | extreme-no-bwt | 8993050 | 11.5169 | 0.2558 |
| silesia | dictionary | extreme | 8476933 | 17.4012 | 0.8207 |
| silesia | dictionary | bwt | 8611106 | 5.1586 | 0.6991 |
| synthetic | dictionary | dense-history | 442247 | 0.0518 | 0.0130 |
| synthetic | dictionary | no-predictor | 442437 | 0.0436 | 0.0137 |
| synthetic | dictionary | planes | 636341 | 0.0270 | 0.0225 |
| synthetic | dictionary | no-history | 444597 | 0.0346 | 0.0132 |
| synthetic | dictionary | plain-lanes | 480747 | 0.0441 | 0.0120 |
| synthetic | dictionary | lz-ans | 442710 | 0.0471 | 0.0130 |
| synthetic | dictionary | greedy | 443405 | 0.0455 | 0.0124 |
| synthetic | dictionary | optimal | 439547 | 0.1400 | 0.0142 |
| synthetic | dictionary | literal-context | 442437 | 0.0476 | 0.0125 |
| synthetic | dictionary | extreme-no-bwt | 438170 | 0.3369 | 0.0131 |
| synthetic | dictionary | extreme | 429379 | 0.4037 | 0.0257 |
