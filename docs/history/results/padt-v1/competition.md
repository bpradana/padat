# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | fast | 2810784 | 851219 | 0.30284 | 21.86 | 34.03 | 18.8 | 18.8 |
| canterbury | padat | balanced | 2810784 | 690566 | 0.24568 | 13.35 | 42.54 | 18.8 | 18.8 |
| canterbury | padat | high | 2810784 | 617965 | 0.21986 | 4.58 | 27.26 | 22.5 | 18.8 |
| canterbury | padat | extreme | 2810784 | 592343 | 0.21074 | 1.25 | 24.48 | 54.0 | 18.8 |
| canterbury | gzip | 1 | 2810784 | 865428 | 0.30790 | 41.04 | 65.51 | 18.8 | 18.8 |
| canterbury | gzip | 9 | 2810784 | 730625 | 0.25994 | 3.90 | 70.82 | 18.8 | 18.8 |
| canterbury | zstd | 1 | 2810784 | 688938 | 0.24511 | 51.97 | 71.83 | 18.8 | 18.8 |
| canterbury | zstd | 9 | 2810784 | 597255 | 0.21249 | 15.51 | 76.65 | 18.8 | 18.8 |
| canterbury | brotli | 1 | 2810784 | 736300 | 0.26196 | 62.71 | 71.23 | 18.8 | 18.8 |
| canterbury | brotli | 9 | 2810784 | 543558 | 0.19338 | 6.47 | 83.42 | 36.4 | 18.8 |
| canterbury | lz4 | 1 | 2810784 | 1229454 | 0.43741 | 78.89 | 98.31 | 18.8 | 18.8 |
| canterbury | lz4 | 9 | 2810784 | 942040 | 0.33515 | 11.74 | 98.03 | 18.8 | 18.8 |
| canterbury | xz | 0 | 2810784 | 618240 | 0.21995 | 14.04 | 45.07 | 18.8 | 18.8 |
| canterbury | xz | 6 | 2810784 | 492276 | 0.17514 | 1.66 | 47.69 | 26.4 | 18.8 |
| canterbury | bzip2 | 1 | 2810784 | 575983 | 0.20492 | 11.46 | 29.87 | 18.8 | 18.8 |
| canterbury | bzip2 | 9 | 2810784 | 542710 | 0.19308 | 11.23 | 22.48 | 18.8 | 18.8 |
| independent | padat | fast | 11056876 | 3613894 | 0.32685 | 37.77 | 50.30 | 18.8 | 18.8 |
| independent | padat | balanced | 11056876 | 2928331 | 0.26484 | 18.31 | 77.25 | 18.8 | 18.8 |
| independent | padat | high | 11056876 | 2758220 | 0.24946 | 6.89 | 63.19 | 35.5 | 18.8 |
| independent | padat | extreme | 11056876 | 2330039 | 0.21073 | 0.85 | 20.69 | 82.4 | 21.1 |
| independent | gzip | 1 | 11056876 | 3601663 | 0.32574 | 54.02 | 112.07 | 18.8 | 18.8 |
| independent | gzip | 9 | 11056876 | 2863568 | 0.25899 | 8.75 | 125.90 | 18.8 | 18.8 |
| independent | zstd | 1 | 11056876 | 3249991 | 0.29393 | 102.09 | 292.52 | 18.8 | 18.8 |
| independent | zstd | 9 | 11056876 | 2469463 | 0.22334 | 25.31 | 277.99 | 23.8 | 18.8 |
| independent | brotli | 1 | 11056876 | 3274653 | 0.29616 | 133.78 | 107.66 | 18.8 | 18.8 |
| independent | brotli | 9 | 11056876 | 2341510 | 0.21177 | 5.82 | 230.19 | 59.5 | 18.8 |
| independent | lz4 | 1 | 11056876 | 4678214 | 0.42310 | 197.86 | 364.87 | 18.8 | 18.8 |
| independent | lz4 | 9 | 11056876 | 3333765 | 0.30151 | 16.75 | 396.97 | 18.8 | 18.8 |
| independent | xz | 0 | 11056876 | 2948468 | 0.26666 | 14.97 | 68.42 | 18.8 | 18.8 |
| independent | xz | 6 | 11056876 | 2085020 | 0.18857 | 1.67 | 87.97 | 90.4 | 19.2 |
| independent | bzip2 | 1 | 11056876 | 2576499 | 0.23302 | 10.53 | 30.01 | 18.8 | 18.8 |
| independent | bzip2 | 9 | 11056876 | 2173033 | 0.19653 | 10.51 | 24.85 | 19.2 | 19.2 |
| real-world | padat | fast | 266647 | 115426 | 0.43288 | 12.17 | 21.03 | 18.8 | 18.8 |
| real-world | padat | balanced | 266647 | 105634 | 0.39616 | 8.40 | 21.78 | 18.8 | 18.8 |
| real-world | padat | high | 266647 | 103903 | 0.38966 | 4.75 | 22.52 | 18.8 | 18.8 |
| real-world | padat | extreme | 266647 | 98427 | 0.36913 | 1.65 | 19.09 | 18.8 | 18.8 |
| real-world | gzip | 1 | 266647 | 113165 | 0.42440 | 22.49 | 33.20 | 18.8 | 18.8 |
| real-world | gzip | 9 | 266647 | 100291 | 0.37612 | 6.78 | 34.70 | 18.8 | 18.8 |
| real-world | zstd | 1 | 266647 | 114899 | 0.43090 | 24.03 | 30.91 | 18.8 | 18.8 |
| real-world | zstd | 9 | 266647 | 101206 | 0.37955 | 8.08 | 30.70 | 18.8 | 18.8 |
| real-world | brotli | 1 | 266647 | 115824 | 0.43437 | 31.90 | 35.39 | 18.8 | 18.8 |
| real-world | brotli | 9 | 266647 | 95412 | 0.35782 | 4.23 | 35.14 | 33.5 | 18.8 |
| real-world | lz4 | 1 | 266647 | 149998 | 0.56253 | 38.58 | 36.91 | 18.8 | 18.8 |
| real-world | lz4 | 9 | 266647 | 120788 | 0.45299 | 16.01 | 36.89 | 18.8 | 18.8 |
| real-world | xz | 0 | 266647 | 99052 | 0.37147 | 8.44 | 22.16 | 18.8 | 18.8 |
| real-world | xz | 6 | 266647 | 89520 | 0.33572 | 1.92 | 22.67 | 18.8 | 18.8 |
| real-world | bzip2 | 1 | 266647 | 95797 | 0.35927 | 8.53 | 16.05 | 18.8 | 18.8 |
| real-world | bzip2 | 9 | 266647 | 93286 | 0.34985 | 8.22 | 16.05 | 18.8 | 18.8 |
| silesia | padat | fast | 211938580 | 78258580 | 0.36925 | 48.32 | 79.26 | 21.4 | 21.4 |
| silesia | padat | balanced | 211938580 | 65589050 | 0.30947 | 21.51 | 106.53 | 21.4 | 21.4 |
| silesia | padat | high | 211938580 | 62577244 | 0.29526 | 7.58 | 77.88 | 52.5 | 21.4 |
| silesia | padat | extreme | 211938580 | 57104088 | 0.26944 | 1.16 | 38.04 | 111.7 | 21.6 |
| silesia | gzip | 1 | 211938580 | 77366636 | 0.36504 | 60.22 | 128.35 | 22.0 | 22.0 |
| silesia | gzip | 9 | 211938580 | 67631918 | 0.31911 | 9.62 | 140.03 | 23.4 | 23.4 |
| silesia | zstd | 1 | 211938580 | 73276889 | 0.34575 | 166.13 | 532.49 | 22.0 | 22.0 |
| silesia | zstd | 9 | 211938580 | 59182131 | 0.27924 | 38.74 | 450.86 | 68.6 | 23.4 |
| silesia | brotli | 1 | 211938580 | 74247418 | 0.35033 | 190.95 | 204.57 | 23.4 | 23.4 |
| silesia | brotli | 9 | 211938580 | 56491650 | 0.26655 | 4.09 | 269.98 | 106.5 | 23.4 |
| silesia | lz4 | 1 | 211938580 | 100934427 | 0.47624 | 329.76 | 699.87 | 23.4 | 26.9 |
| silesia | lz4 | 9 | 211938580 | 77992601 | 0.36800 | 24.05 | 633.84 | 23.4 | 30.6 |
| silesia | xz | 0 | 211938580 | 62590492 | 0.29532 | 15.96 | 69.06 | 23.4 | 23.4 |
| silesia | xz | 6 | 211938580 | 49233340 | 0.23230 | 1.88 | 85.09 | 94.0 | 23.4 |
| silesia | bzip2 | 1 | 211938580 | 60509041 | 0.28550 | 12.12 | 36.18 | 23.4 | 23.4 |
| silesia | bzip2 | 9 | 211938580 | 54506769 | 0.25718 | 9.04 | 23.96 | 23.4 | 23.4 |
| synthetic | padat | fast | 6143921 | 1969542 | 0.32057 | 35.48 | 60.59 | 18.8 | 18.8 |
| synthetic | padat | balanced | 6143921 | 1833246 | 0.29838 | 15.40 | 51.06 | 18.8 | 18.8 |
| synthetic | padat | high | 6143921 | 1767922 | 0.28775 | 8.75 | 52.91 | 20.8 | 18.8 |
| synthetic | padat | extreme | 6143921 | 1755505 | 0.28573 | 1.78 | 46.28 | 25.8 | 18.8 |
| synthetic | gzip | 1 | 6143921 | 2046318 | 0.33306 | 43.76 | 78.30 | 18.8 | 18.8 |
| synthetic | gzip | 9 | 6143921 | 1945651 | 0.31668 | 11.35 | 88.04 | 18.8 | 18.8 |
| synthetic | zstd | 1 | 6143921 | 1871352 | 0.30459 | 72.94 | 89.17 | 18.8 | 18.8 |
| synthetic | zstd | 9 | 6143921 | 1843842 | 0.30011 | 23.15 | 89.35 | 18.8 | 18.8 |
| synthetic | brotli | 1 | 6143921 | 1916147 | 0.31188 | 91.47 | 90.65 | 18.8 | 18.8 |
| synthetic | brotli | 9 | 6143921 | 1830862 | 0.29800 | 10.41 | 98.54 | 34.9 | 18.8 |
| synthetic | lz4 | 1 | 6143921 | 2297447 | 0.37394 | 111.71 | 108.38 | 18.8 | 18.8 |
| synthetic | lz4 | 9 | 6143921 | 2145365 | 0.34918 | 23.50 | 111.77 | 18.8 | 18.8 |
| synthetic | xz | 0 | 6143921 | 1820484 | 0.29631 | 11.56 | 66.52 | 18.8 | 18.8 |
| synthetic | xz | 6 | 6143921 | 1754964 | 0.28564 | 3.67 | 68.66 | 21.8 | 18.8 |
| synthetic | bzip2 | 1 | 6143921 | 1921572 | 0.31276 | 5.28 | 28.34 | 18.8 | 18.8 |
| synthetic | bzip2 | 9 | 6143921 | 1852412 | 0.30150 | 4.47 | 23.07 | 18.8 | 18.8 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.2007 | 690566 | zstd 9 | 0.1728 | 597255 |
| independent | 0.5759 | 2928331 | zstd 9 | 0.4166 | 2469463 |
| real-world | 0.0303 | 105634 | bzip2 1 | 0.0298 | 95797 |
| silesia | 9.3948 | 65589050 | zstd 9 | 5.2177 | 59182131 |
| synthetic | 0.3804 | 1833246 | zstd 9 | 0.2531 | 1843842 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | zstd | 1 | 688938 | 0.0516 | 0.0373 |
| canterbury | zstd | 9 | 597255 | 0.1728 | 0.0350 |
| canterbury | brotli | 1 | 736300 | 0.0427 | 0.0376 |
| canterbury | brotli | 9 | 543558 | 0.4142 | 0.0321 |
| canterbury | lz4 | 1 | 1229454 | 0.0340 | 0.0273 |
| canterbury | lz4 | 9 | 942040 | 0.2283 | 0.0273 |
| canterbury | xz | 6 | 492276 | 1.6130 | 0.0562 |
| canterbury | bzip2 | 1 | 575983 | 0.2338 | 0.0897 |
| canterbury | bzip2 | 9 | 542710 | 0.2387 | 0.1192 |
| independent | zstd | 1 | 3249991 | 0.1033 | 0.0360 |
| independent | zstd | 9 | 2469463 | 0.4166 | 0.0379 |
| independent | brotli | 1 | 3274653 | 0.0788 | 0.0979 |
| independent | brotli | 9 | 2341510 | 1.8118 | 0.0458 |
| independent | lz4 | 1 | 4678214 | 0.0533 | 0.0289 |
| independent | lz4 | 9 | 3333765 | 0.6296 | 0.0266 |
| independent | xz | 6 | 2085020 | 6.3008 | 0.1199 |
| independent | bzip2 | 9 | 2173033 | 1.0031 | 0.4244 |
| real-world | gzip | 1 | 113165 | 0.0113 | 0.0077 |
| real-world | gzip | 9 | 100291 | 0.0375 | 0.0073 |
| real-world | zstd | 1 | 114899 | 0.0106 | 0.0082 |
| real-world | zstd | 9 | 101206 | 0.0315 | 0.0083 |
| real-world | brotli | 1 | 115824 | 0.0080 | 0.0072 |
| real-world | brotli | 9 | 95412 | 0.0601 | 0.0072 |
| real-world | lz4 | 1 | 149998 | 0.0066 | 0.0069 |
| real-world | lz4 | 9 | 120788 | 0.0159 | 0.0069 |
| real-world | xz | 0 | 99052 | 0.0301 | 0.0115 |
| real-world | xz | 6 | 89520 | 0.1324 | 0.0112 |
| real-world | bzip2 | 1 | 95797 | 0.0298 | 0.0158 |
| real-world | bzip2 | 9 | 93286 | 0.0309 | 0.0158 |
| silesia | zstd | 1 | 73276889 | 1.2166 | 0.3796 |
| silesia | zstd | 9 | 59182131 | 5.2177 | 0.4483 |
| silesia | brotli | 1 | 74247418 | 1.0585 | 0.9880 |
| silesia | brotli | 9 | 56491650 | 49.4062 | 0.7486 |
| silesia | lz4 | 1 | 100934427 | 0.6129 | 0.2888 |
| silesia | lz4 | 9 | 77992601 | 8.4026 | 0.3189 |
| silesia | xz | 6 | 49233340 | 107.4534 | 2.3755 |
| silesia | bzip2 | 9 | 54506769 | 22.3622 | 8.4366 |
| synthetic | padat | balanced | 1833246 | 0.3804 | 0.1147 |
| synthetic | padat | high | 1767922 | 0.6693 | 0.1107 |
| synthetic | zstd | 1 | 1871352 | 0.0803 | 0.0657 |
| synthetic | zstd | 9 | 1843842 | 0.2531 | 0.0656 |
| synthetic | brotli | 1 | 1916147 | 0.0641 | 0.0646 |
| synthetic | brotli | 9 | 1830862 | 0.5629 | 0.0595 |
| synthetic | lz4 | 1 | 2297447 | 0.0525 | 0.0541 |
| synthetic | lz4 | 9 | 2145365 | 0.2494 | 0.0524 |
| synthetic | xz | 0 | 1820484 | 0.5069 | 0.0881 |
| synthetic | xz | 6 | 1754964 | 1.5987 | 0.0853 |
