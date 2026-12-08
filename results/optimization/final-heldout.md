# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | zstd | 6-1MiB | 2810784 | 606625 | 0.21582 | 40.22 | 94.43 | 10.7 | 10.7 |
| canterbury | zstd | 8-1MiB | 2810784 | 602863 | 0.21448 | 32.50 | 96.01 | 10.7 | 10.7 |
| canterbury | klauspost | fastest-1MiB | 2810784 | 676056 | 0.24052 | 64.31 | 102.05 | 10.7 | 10.7 |
| canterbury | klauspost | default-1MiB | 2810784 | 644733 | 0.22938 | 48.68 | 123.88 | 10.7 | 10.7 |
| canterbury | klauspost | better-1MiB | 2810784 | 632583 | 0.22506 | 31.43 | 123.94 | 10.7 | 10.7 |
| canterbury | lz4 | 3 | 2810784 | 984046 | 0.35010 | 58.91 | 125.83 | 10.7 | 10.7 |
| canterbury | gzip | 6 | 2810784 | 733662 | 0.26102 | 18.74 | 88.84 | 10.7 | 10.7 |
| canterbury | brotli | 6-128KiB | 2810784 | 561007 | 0.19959 | 28.38 | 115.78 | 10.7 | 10.7 |
| canterbury | xz | 2-16MiB | 2810784 | 556784 | 0.19809 | 13.26 | 60.52 | 10.7 | 10.7 |
| canterbury | padat-baseline | balanced | 2810784 | 640129 | 0.22774 | 20.31 | 74.01 | 13.5 | 10.7 |
| canterbury | padat | balanced | 2810784 | 640129 | 0.22774 | 20.05 | 75.76 | 13.7 | 10.7 |
| canterbury | zstd | 3-1MiB | 2810784 | 631961 | 0.22483 | 60.41 | 99.99 | 10.7 | 10.7 |
| independent | klauspost | better-1MiB | 11056876 | 2711608 | 0.24524 | 78.43 | 396.81 | 10.6 | 10.6 |
| independent | lz4 | 3 | 11056876 | 3516126 | 0.31800 | 77.37 | 458.69 | 10.7 | 12.5 |
| independent | gzip | 6 | 11056876 | 2884943 | 0.26092 | 24.18 | 132.43 | 10.6 | 10.6 |
| independent | brotli | 6-128KiB | 11056876 | 2649120 | 0.23959 | 35.10 | 336.28 | 10.6 | 10.6 |
| independent | xz | 2-16MiB | 11056876 | 2539024 | 0.22963 | 12.19 | 87.80 | 10.6 | 10.6 |
| independent | padat-baseline | balanced | 11056876 | 2686261 | 0.24295 | 35.00 | 147.43 | 13.9 | 10.6 |
| independent | padat | balanced | 11056876 | 2686261 | 0.24295 | 38.13 | 201.41 | 14.0 | 10.6 |
| independent | zstd | 3-1MiB | 11056876 | 2880394 | 0.26051 | 130.38 | 381.78 | 14.1 | 10.6 |
| independent | zstd | 6-1MiB | 11056876 | 2654238 | 0.24005 | 58.61 | 447.18 | 13.5 | 10.6 |
| independent | zstd | 8-1MiB | 11056876 | 2599059 | 0.23506 | 44.07 | 423.48 | 13.4 | 10.6 |
| independent | klauspost | fastest-1MiB | 11056876 | 3237299 | 0.29279 | 143.28 | 319.44 | 10.6 | 10.6 |
| independent | klauspost | default-1MiB | 11056876 | 2930202 | 0.26501 | 103.92 | 350.00 | 10.6 | 10.6 |
| real-world | xz | 2-16MiB | 266647 | 94184 | 0.35322 | 7.86 | 27.43 | 10.6 | 10.6 |
| real-world | padat-baseline | balanced | 266647 | 105234 | 0.39466 | 10.36 | 32.35 | 10.6 | 10.6 |
| real-world | padat | balanced | 266647 | 105234 | 0.39466 | 10.88 | 33.00 | 10.6 | 10.6 |
| real-world | zstd | 3-1MiB | 266647 | 106326 | 0.39875 | 25.98 | 35.56 | 10.6 | 10.6 |
| real-world | zstd | 6-1MiB | 266647 | 101983 | 0.38246 | 20.41 | 34.98 | 10.6 | 10.6 |
| real-world | zstd | 8-1MiB | 266647 | 101314 | 0.37996 | 20.47 | 41.80 | 10.6 | 10.6 |
| real-world | klauspost | fastest-1MiB | 266647 | 119189 | 0.44699 | 32.68 | 49.21 | 10.6 | 10.6 |
| real-world | klauspost | default-1MiB | 266647 | 107068 | 0.40153 | 20.91 | 53.98 | 10.6 | 10.6 |
| real-world | klauspost | better-1MiB | 266647 | 105386 | 0.39523 | 14.28 | 51.45 | 10.6 | 10.6 |
| real-world | lz4 | 3 | 266647 | 123828 | 0.46439 | 29.69 | 49.88 | 10.6 | 10.6 |
| real-world | gzip | 6 | 266647 | 100500 | 0.37690 | 14.73 | 45.36 | 10.6 | 10.6 |
| real-world | brotli | 6-128KiB | 266647 | 95983 | 0.35996 | 14.74 | 43.52 | 10.6 | 10.6 |
| synthetic | gzip | 6 | 6143921 | 1961255 | 0.31922 | 28.18 | 111.70 | 10.7 | 10.7 |
| synthetic | brotli | 6-128KiB | 6143921 | 1841254 | 0.29969 | 51.70 | 139.72 | 10.7 | 10.7 |
| synthetic | xz | 2-16MiB | 6143921 | 1806608 | 0.29405 | 14.96 | 91.89 | 10.7 | 10.7 |
| synthetic | padat-baseline | balanced | 6143921 | 1818252 | 0.29594 | 32.65 | 102.68 | 14.5 | 10.7 |
| synthetic | padat | balanced | 6143921 | 1818252 | 0.29594 | 32.63 | 102.12 | 14.7 | 10.7 |
| synthetic | zstd | 3-1MiB | 6143921 | 1893915 | 0.30826 | 81.98 | 114.90 | 10.7 | 10.7 |
| synthetic | zstd | 6-1MiB | 6143921 | 1855381 | 0.30199 | 71.92 | 121.56 | 10.7 | 10.7 |
| synthetic | zstd | 8-1MiB | 6143921 | 1845341 | 0.30035 | 61.14 | 119.63 | 10.7 | 10.7 |
| synthetic | klauspost | fastest-1MiB | 6143921 | 1933970 | 0.31478 | 116.39 | 167.80 | 10.7 | 10.7 |
| synthetic | klauspost | default-1MiB | 6143921 | 1889464 | 0.30753 | 82.84 | 178.52 | 10.7 | 10.7 |
| synthetic | klauspost | better-1MiB | 6143921 | 1873759 | 0.30498 | 50.13 | 155.10 | 10.7 | 10.7 |
| synthetic | lz4 | 3 | 6143921 | 2215466 | 0.36059 | 67.68 | 141.85 | 10.7 | 10.7 |
| telemetry | brotli | 6-128KiB | 5768205 | 847057 | 0.14685 | 39.13 | 351.99 | 10.6 | 10.6 |
| telemetry | xz | 2-16MiB | 5768205 | 790620 | 0.13707 | 16.79 | 130.99 | 10.6 | 10.6 |
| telemetry | padat-baseline | balanced | 5768205 | 999469 | 0.17327 | 40.33 | 195.58 | 14.8 | 10.6 |
| telemetry | padat | balanced | 5768205 | 999469 | 0.17327 | 42.33 | 190.75 | 14.9 | 10.6 |
| telemetry | zstd | 3-1MiB | 5768205 | 1045857 | 0.18131 | 174.67 | 366.50 | 10.6 | 10.6 |
| telemetry | zstd | 6-1MiB | 5768205 | 968938 | 0.16798 | 76.61 | 361.67 | 10.6 | 10.6 |
| telemetry | zstd | 8-1MiB | 5768205 | 911458 | 0.15801 | 55.42 | 402.29 | 10.6 | 10.6 |
| telemetry | klauspost | fastest-1MiB | 5768205 | 1132424 | 0.19632 | 172.25 | 414.61 | 10.6 | 10.6 |
| telemetry | klauspost | default-1MiB | 5768205 | 1061018 | 0.18394 | 119.90 | 368.33 | 10.6 | 10.6 |
| telemetry | klauspost | better-1MiB | 5768205 | 1040011 | 0.18030 | 90.72 | 409.92 | 10.6 | 10.6 |
| telemetry | lz4 | 3 | 5768205 | 1528901 | 0.26506 | 120.93 | 516.30 | 10.6 | 10.6 |
| telemetry | gzip | 6 | 5768205 | 1058496 | 0.18351 | 25.82 | 162.34 | 10.6 | 10.6 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1337 | 640129 | brotli 6-128KiB | 0.0944 | 561007 |
| independent | 0.2765 | 2686261 | zstd 8-1MiB | 0.2393 | 2599059 |
| real-world | 0.0234 | 105234 | brotli 6-128KiB | 0.0173 | 95983 |
| synthetic | 0.1796 | 1818252 | padat-baseline balanced | 0.1795 | 1818252 |
| telemetry | 0.1299 | 999469 | zstd 8-1MiB | 0.0993 | 911458 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | zstd | 6-1MiB | 606625 | 0.0666 | 0.0284 |
| canterbury | zstd | 8-1MiB | 602863 | 0.0825 | 0.0279 |
| canterbury | klauspost | fastest-1MiB | 676056 | 0.0417 | 0.0263 |
| canterbury | klauspost | default-1MiB | 644733 | 0.0551 | 0.0216 |
| canterbury | klauspost | better-1MiB | 632583 | 0.0853 | 0.0216 |
| canterbury | lz4 | 3 | 984046 | 0.0455 | 0.0213 |
| canterbury | brotli | 6-128KiB | 561007 | 0.0944 | 0.0232 |
| canterbury | xz | 2-16MiB | 556784 | 0.2022 | 0.0443 |
| canterbury | zstd | 3-1MiB | 631961 | 0.0444 | 0.0268 |
| independent | klauspost | better-1MiB | 2711608 | 0.1345 | 0.0266 |
| independent | lz4 | 3 | 3516126 | 0.1363 | 0.0230 |
| independent | xz | 2-16MiB | 2539024 | 0.8652 | 0.1201 |
| independent | zstd | 3-1MiB | 2880394 | 0.0809 | 0.0276 |
| independent | zstd | 6-1MiB | 2654238 | 0.1799 | 0.0236 |
| independent | zstd | 8-1MiB | 2599059 | 0.2393 | 0.0249 |
| independent | klauspost | fastest-1MiB | 3237299 | 0.0736 | 0.0330 |
| real-world | xz | 2-16MiB | 94184 | 0.0324 | 0.0093 |
| real-world | zstd | 3-1MiB | 106326 | 0.0098 | 0.0072 |
| real-world | zstd | 8-1MiB | 101314 | 0.0124 | 0.0061 |
| real-world | klauspost | fastest-1MiB | 119189 | 0.0078 | 0.0052 |
| real-world | klauspost | default-1MiB | 107068 | 0.0122 | 0.0047 |
| real-world | klauspost | better-1MiB | 105386 | 0.0178 | 0.0049 |
| real-world | lz4 | 3 | 123828 | 0.0086 | 0.0051 |
| real-world | gzip | 6 | 100500 | 0.0173 | 0.0056 |
| real-world | brotli | 6-128KiB | 95983 | 0.0173 | 0.0058 |
| synthetic | brotli | 6-128KiB | 1841254 | 0.1133 | 0.0419 |
| synthetic | xz | 2-16MiB | 1806608 | 0.3916 | 0.0638 |
| synthetic | padat-baseline | balanced | 1818252 | 0.1795 | 0.0571 |
| synthetic | zstd | 6-1MiB | 1855381 | 0.0815 | 0.0482 |
| synthetic | zstd | 8-1MiB | 1845341 | 0.0958 | 0.0490 |
| synthetic | klauspost | fastest-1MiB | 1933970 | 0.0503 | 0.0349 |
| synthetic | klauspost | default-1MiB | 1889464 | 0.0707 | 0.0328 |
| synthetic | klauspost | better-1MiB | 1873759 | 0.1169 | 0.0378 |
| telemetry | brotli | 6-128KiB | 847057 | 0.1406 | 0.0156 |
| telemetry | xz | 2-16MiB | 790620 | 0.3277 | 0.0420 |
| telemetry | zstd | 3-1MiB | 1045857 | 0.0315 | 0.0150 |
| telemetry | zstd | 6-1MiB | 968938 | 0.0718 | 0.0152 |
| telemetry | zstd | 8-1MiB | 911458 | 0.0993 | 0.0137 |
| telemetry | klauspost | fastest-1MiB | 1132424 | 0.0319 | 0.0133 |
| telemetry | klauspost | default-1MiB | 1061018 | 0.0459 | 0.0149 |
| telemetry | klauspost | better-1MiB | 1040011 | 0.0606 | 0.0134 |
| telemetry | lz4 | 3 | 1528901 | 0.0455 | 0.0107 |
