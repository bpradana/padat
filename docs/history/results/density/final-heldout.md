# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v3.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 2810784 | 632583 | 0.22506 | 30.21 | 117.15 | 9.2 | 9.2 |
| canterbury | lz4 | 3 | 2810784 | 984046 | 0.35010 | 54.82 | 116.11 | 9.2 | 9.2 |
| canterbury | gzip | 6 | 2810784 | 733662 | 0.26102 | 17.61 | 81.12 | 9.2 | 9.2 |
| canterbury | brotli | 6-128KiB | 2810784 | 561007 | 0.19959 | 26.57 | 105.23 | 9.2 | 9.2 |
| canterbury | xz | 2-16MiB | 2810784 | 556784 | 0.19809 | 12.32 | 59.45 | 9.2 | 9.2 |
| canterbury | padat-baseline | balanced | 2810784 | 622379 | 0.22143 | 18.15 | 74.02 | 12.1 | 9.2 |
| canterbury | padat | balanced | 2810784 | 614781 | 0.21872 | 15.71 | 69.55 | 12.2 | 9.2 |
| canterbury | zstd | 6-512KiB-serial | 2810784 | 614223 | 0.21852 | 40.40 | 90.16 | 9.2 | 9.2 |
| canterbury | zstd | 8-512KiB-serial | 2810784 | 611389 | 0.21752 | 32.00 | 90.32 | 9.2 | 9.2 |
| canterbury | zstd | 6-1MiB-serial | 2810784 | 606625 | 0.21582 | 39.49 | 91.24 | 9.2 | 9.2 |
| canterbury | zstd | 8-1MiB-serial | 2810784 | 602863 | 0.21448 | 31.97 | 90.96 | 9.2 | 9.2 |
| canterbury | zstd | 3-1MiB | 2810784 | 631961 | 0.22483 | 57.99 | 96.99 | 9.2 | 9.2 |
| canterbury | zstd | 6-1MiB | 2810784 | 606625 | 0.21582 | 38.00 | 95.57 | 9.2 | 9.2 |
| canterbury | zstd | 8-1MiB | 2810784 | 602863 | 0.21448 | 32.75 | 92.97 | 9.2 | 9.2 |
| canterbury | klauspost | fastest-1MiB | 2810784 | 676056 | 0.24052 | 58.61 | 101.61 | 9.2 | 9.2 |
| canterbury | klauspost | default-1MiB | 2810784 | 644733 | 0.22938 | 46.96 | 118.58 | 9.2 | 9.2 |
| independent | zstd | 6-1MiB | 11056876 | 2654238 | 0.24005 | 50.60 | 398.89 | 13.5 | 9.2 |
| independent | zstd | 8-1MiB | 11056876 | 2599059 | 0.23506 | 37.34 | 324.39 | 13.4 | 9.2 |
| independent | klauspost | fastest-1MiB | 11056876 | 3237299 | 0.29279 | 125.35 | 300.72 | 9.2 | 9.2 |
| independent | klauspost | default-1MiB | 11056876 | 2930202 | 0.26501 | 101.36 | 309.09 | 9.2 | 9.2 |
| independent | klauspost | better-1MiB | 11056876 | 2711608 | 0.24524 | 68.82 | 364.28 | 9.2 | 9.2 |
| independent | lz4 | 3 | 11056876 | 3516126 | 0.31800 | 73.26 | 350.07 | 10.9 | 12.5 |
| independent | gzip | 6 | 11056876 | 2884943 | 0.26092 | 22.15 | 104.82 | 9.2 | 9.2 |
| independent | brotli | 6-128KiB | 11056876 | 2649120 | 0.23959 | 31.98 | 294.15 | 9.2 | 9.2 |
| independent | xz | 2-16MiB | 11056876 | 2539024 | 0.22963 | 10.74 | 75.39 | 9.4 | 9.2 |
| independent | padat-baseline | balanced | 11056876 | 2673710 | 0.24181 | 30.44 | 160.87 | 11.7 | 9.2 |
| independent | padat | balanced | 11056876 | 2658891 | 0.24047 | 28.18 | 170.56 | 11.9 | 9.2 |
| independent | zstd | 6-512KiB-serial | 11056876 | 2726293 | 0.24657 | 56.60 | 273.93 | 9.2 | 9.2 |
| independent | zstd | 8-512KiB-serial | 11056876 | 2680516 | 0.24243 | 41.67 | 289.20 | 9.2 | 9.2 |
| independent | zstd | 6-1MiB-serial | 11056876 | 2652503 | 0.23990 | 56.41 | 282.06 | 9.2 | 9.2 |
| independent | zstd | 8-1MiB-serial | 11056876 | 2598797 | 0.23504 | 39.53 | 395.54 | 9.2 | 9.2 |
| independent | zstd | 3-1MiB | 11056876 | 2880394 | 0.26051 | 101.03 | 375.75 | 14.0 | 9.2 |
| real-world | zstd | 8-512KiB-serial | 266647 | 101558 | 0.38087 | 22.52 | 41.04 | 9.2 | 9.2 |
| real-world | zstd | 6-1MiB-serial | 266647 | 101983 | 0.38246 | 23.16 | 38.51 | 9.2 | 9.2 |
| real-world | zstd | 8-1MiB-serial | 266647 | 101314 | 0.37996 | 19.94 | 37.83 | 9.2 | 9.2 |
| real-world | zstd | 3-1MiB | 266647 | 106326 | 0.39875 | 26.32 | 37.28 | 9.2 | 9.2 |
| real-world | zstd | 6-1MiB | 266647 | 101983 | 0.38246 | 19.04 | 38.70 | 9.2 | 9.2 |
| real-world | zstd | 8-1MiB | 266647 | 101314 | 0.37996 | 20.56 | 40.95 | 9.2 | 9.2 |
| real-world | klauspost | fastest-1MiB | 266647 | 119189 | 0.44699 | 31.20 | 51.82 | 9.2 | 9.2 |
| real-world | klauspost | default-1MiB | 266647 | 107068 | 0.40153 | 19.67 | 50.03 | 9.2 | 9.2 |
| real-world | klauspost | better-1MiB | 266647 | 105386 | 0.39523 | 12.19 | 49.87 | 9.2 | 9.2 |
| real-world | lz4 | 3 | 266647 | 123828 | 0.46439 | 29.67 | 45.00 | 9.2 | 9.2 |
| real-world | gzip | 6 | 266647 | 100500 | 0.37690 | 14.42 | 41.42 | 9.2 | 9.2 |
| real-world | brotli | 6-128KiB | 266647 | 95983 | 0.35996 | 17.06 | 41.63 | 9.2 | 9.2 |
| real-world | xz | 2-16MiB | 266647 | 94184 | 0.35322 | 8.19 | 28.77 | 9.2 | 9.2 |
| real-world | padat-baseline | balanced | 266647 | 104581 | 0.39221 | 9.20 | 33.30 | 9.3 | 9.2 |
| real-world | padat | balanced | 266647 | 102798 | 0.38552 | 8.59 | 30.27 | 9.2 | 9.2 |
| real-world | zstd | 6-512KiB-serial | 266647 | 102182 | 0.38321 | 21.45 | 36.24 | 9.2 | 9.2 |
| synthetic | zstd | 8-1MiB-serial | 6143921 | 1845277 | 0.30034 | 58.32 | 108.79 | 9.2 | 9.2 |
| synthetic | zstd | 3-1MiB | 6143921 | 1893915 | 0.30826 | 79.55 | 111.52 | 9.2 | 9.2 |
| synthetic | zstd | 6-1MiB | 6143921 | 1855381 | 0.30199 | 68.84 | 117.53 | 9.2 | 9.2 |
| synthetic | zstd | 8-1MiB | 6143921 | 1845341 | 0.30035 | 57.71 | 114.04 | 9.2 | 9.2 |
| synthetic | klauspost | fastest-1MiB | 6143921 | 1933970 | 0.31478 | 105.93 | 156.41 | 9.2 | 9.2 |
| synthetic | klauspost | default-1MiB | 6143921 | 1889464 | 0.30753 | 77.76 | 150.98 | 9.2 | 9.2 |
| synthetic | klauspost | better-1MiB | 6143921 | 1873759 | 0.30498 | 49.80 | 153.45 | 9.4 | 9.2 |
| synthetic | lz4 | 3 | 6143921 | 2215466 | 0.36059 | 64.84 | 136.51 | 9.2 | 9.2 |
| synthetic | gzip | 6 | 6143921 | 1961255 | 0.31922 | 26.47 | 102.47 | 9.2 | 9.2 |
| synthetic | brotli | 6-128KiB | 6143921 | 1841254 | 0.29969 | 47.52 | 130.56 | 9.2 | 9.2 |
| synthetic | xz | 2-16MiB | 6143921 | 1806608 | 0.29405 | 13.78 | 86.59 | 9.2 | 9.2 |
| synthetic | padat-baseline | balanced | 6143921 | 1821256 | 0.29643 | 28.63 | 88.99 | 11.8 | 9.2 |
| synthetic | padat | balanced | 6143921 | 1815293 | 0.29546 | 27.77 | 85.90 | 11.7 | 9.2 |
| synthetic | zstd | 6-512KiB-serial | 6143921 | 1855501 | 0.30201 | 67.57 | 110.77 | 9.2 | 9.2 |
| synthetic | zstd | 8-512KiB-serial | 6143921 | 1846644 | 0.30056 | 62.71 | 106.80 | 9.2 | 9.2 |
| synthetic | zstd | 6-1MiB-serial | 6143921 | 1855150 | 0.30195 | 66.29 | 110.10 | 9.2 | 9.2 |
| telemetry | klauspost | default-1MiB | 5768205 | 1061018 | 0.18394 | 99.00 | 281.87 | 9.0 | 9.0 |
| telemetry | klauspost | better-1MiB | 5768205 | 1040011 | 0.18030 | 74.91 | 323.90 | 9.6 | 9.0 |
| telemetry | lz4 | 3 | 5768205 | 1528901 | 0.26506 | 105.47 | 494.07 | 9.0 | 9.0 |
| telemetry | gzip | 6 | 5768205 | 1058496 | 0.18351 | 24.65 | 163.64 | 9.0 | 9.0 |
| telemetry | brotli | 6-128KiB | 5768205 | 847057 | 0.14685 | 35.26 | 252.49 | 9.0 | 9.0 |
| telemetry | xz | 2-16MiB | 5768205 | 790620 | 0.13707 | 14.93 | 96.97 | 9.0 | 9.0 |
| telemetry | padat-baseline | balanced | 5768205 | 1009858 | 0.17507 | 35.65 | 193.67 | 12.3 | 9.0 |
| telemetry | padat | balanced | 5768205 | 937791 | 0.16258 | 32.50 | 199.30 | 12.5 | 9.0 |
| telemetry | zstd | 6-512KiB-serial | 5768205 | 958461 | 0.16616 | 69.05 | 331.87 | 9.0 | 9.0 |
| telemetry | zstd | 8-512KiB-serial | 5768205 | 894266 | 0.15503 | 46.63 | 341.58 | 9.0 | 9.0 |
| telemetry | zstd | 6-1MiB-serial | 5768205 | 968935 | 0.16798 | 66.34 | 359.55 | 9.0 | 9.0 |
| telemetry | zstd | 8-1MiB-serial | 5768205 | 911455 | 0.15801 | 49.82 | 333.73 | 9.0 | 9.0 |
| telemetry | zstd | 3-1MiB | 5768205 | 1045857 | 0.18131 | 156.26 | 352.48 | 9.0 | 9.0 |
| telemetry | zstd | 6-1MiB | 5768205 | 968938 | 0.16798 | 66.50 | 358.40 | 9.0 | 9.0 |
| telemetry | zstd | 8-1MiB | 5768205 | 911458 | 0.15801 | 53.48 | 373.59 | 9.0 | 9.0 |
| telemetry | klauspost | fastest-1MiB | 5768205 | 1132424 | 0.19632 | 154.54 | 292.08 | 9.0 | 9.0 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1706 | 614781 | brotli 6-128KiB | 0.1009 | 561007 |
| independent | 0.3742 | 2658891 | zstd 8-1MiB-serial | 0.2667 | 2598797 |
| real-world | 0.0296 | 102798 | brotli 6-128KiB | 0.0149 | 95983 |
| synthetic | 0.2110 | 1815293 | padat-baseline balanced | 0.2047 | 1821256 |
| telemetry | 0.1693 | 937791 | brotli 6-128KiB | 0.1560 | 847057 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 632583 | 0.0887 | 0.0229 |
| canterbury | lz4 | 3 | 984046 | 0.0489 | 0.0231 |
| canterbury | brotli | 6-128KiB | 561007 | 0.1009 | 0.0255 |
| canterbury | xz | 2-16MiB | 556784 | 0.2176 | 0.0451 |
| canterbury | zstd | 6-512KiB-serial | 614223 | 0.0664 | 0.0297 |
| canterbury | zstd | 6-1MiB-serial | 606625 | 0.0679 | 0.0294 |
| canterbury | zstd | 3-1MiB | 631961 | 0.0462 | 0.0276 |
| canterbury | zstd | 6-1MiB | 606625 | 0.0705 | 0.0280 |
| canterbury | zstd | 8-1MiB | 602863 | 0.0818 | 0.0288 |
| canterbury | klauspost | fastest-1MiB | 676056 | 0.0457 | 0.0264 |
| canterbury | klauspost | default-1MiB | 644733 | 0.0571 | 0.0226 |
| independent | zstd | 6-1MiB | 2654238 | 0.2084 | 0.0264 |
| independent | klauspost | fastest-1MiB | 3237299 | 0.0841 | 0.0351 |
| independent | klauspost | default-1MiB | 2930202 | 0.1040 | 0.0341 |
| independent | klauspost | better-1MiB | 2711608 | 0.1532 | 0.0289 |
| independent | xz | 2-16MiB | 2539024 | 0.9819 | 0.1399 |
| independent | zstd | 6-1MiB-serial | 2652503 | 0.1869 | 0.0374 |
| independent | zstd | 8-1MiB-serial | 2598797 | 0.2667 | 0.0267 |
| independent | zstd | 3-1MiB | 2880394 | 0.1044 | 0.0281 |
| real-world | zstd | 8-512KiB-serial | 101558 | 0.0113 | 0.0062 |
| real-world | zstd | 6-1MiB-serial | 101983 | 0.0110 | 0.0066 |
| real-world | zstd | 3-1MiB | 106326 | 0.0097 | 0.0068 |
| real-world | zstd | 8-1MiB | 101314 | 0.0124 | 0.0062 |
| real-world | klauspost | fastest-1MiB | 119189 | 0.0082 | 0.0049 |
| real-world | klauspost | default-1MiB | 107068 | 0.0129 | 0.0051 |
| real-world | klauspost | better-1MiB | 105386 | 0.0209 | 0.0051 |
| real-world | brotli | 6-128KiB | 95983 | 0.0149 | 0.0061 |
| real-world | xz | 2-16MiB | 94184 | 0.0311 | 0.0088 |
| synthetic | zstd | 8-1MiB-serial | 1845277 | 0.1005 | 0.0539 |
| synthetic | zstd | 3-1MiB | 1893915 | 0.0737 | 0.0525 |
| synthetic | zstd | 6-1MiB | 1855381 | 0.0851 | 0.0499 |
| synthetic | zstd | 8-1MiB | 1845341 | 0.1015 | 0.0514 |
| synthetic | klauspost | fastest-1MiB | 1933970 | 0.0553 | 0.0375 |
| synthetic | klauspost | default-1MiB | 1889464 | 0.0754 | 0.0388 |
| synthetic | klauspost | better-1MiB | 1873759 | 0.1177 | 0.0382 |
| synthetic | brotli | 6-128KiB | 1841254 | 0.1233 | 0.0449 |
| synthetic | xz | 2-16MiB | 1806608 | 0.4252 | 0.0677 |
| synthetic | padat-baseline | balanced | 1821256 | 0.2047 | 0.0658 |
| synthetic | padat | balanced | 1815293 | 0.2110 | 0.0682 |
| synthetic | zstd | 8-512KiB-serial | 1846644 | 0.0934 | 0.0549 |
| synthetic | zstd | 6-1MiB-serial | 1855150 | 0.0884 | 0.0532 |
| telemetry | klauspost | better-1MiB | 1040011 | 0.0734 | 0.0170 |
| telemetry | lz4 | 3 | 1528901 | 0.0522 | 0.0111 |
| telemetry | brotli | 6-128KiB | 847057 | 0.1560 | 0.0218 |
| telemetry | xz | 2-16MiB | 790620 | 0.3684 | 0.0567 |
| telemetry | zstd | 6-512KiB-serial | 958461 | 0.0797 | 0.0166 |
| telemetry | zstd | 8-512KiB-serial | 894266 | 0.1180 | 0.0161 |
| telemetry | zstd | 6-1MiB-serial | 968935 | 0.0829 | 0.0153 |
| telemetry | zstd | 8-1MiB-serial | 911455 | 0.1104 | 0.0165 |
| telemetry | zstd | 3-1MiB | 1045857 | 0.0352 | 0.0156 |
| telemetry | zstd | 6-1MiB | 968938 | 0.0827 | 0.0153 |
| telemetry | zstd | 8-1MiB | 911458 | 0.1029 | 0.0147 |
