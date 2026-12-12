# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 2810784 | 632583 | 0.22506 | 35.76 | 136.63 | 9.1 | 8.7 |
| canterbury | lz4 | 3 | 2810784 | 984046 | 0.35010 | 65.55 | 130.64 | 8.7 | 8.7 |
| canterbury | gzip | 6 | 2810784 | 733662 | 0.26102 | 20.74 | 96.80 | 8.7 | 8.7 |
| canterbury | brotli | 6-128KiB | 2810784 | 561007 | 0.19959 | 31.32 | 123.55 | 8.7 | 8.7 |
| canterbury | xz | 2-16MiB | 2810784 | 556784 | 0.19809 | 15.24 | 71.75 | 8.7 | 8.7 |
| canterbury | padat-baseline | balanced | 2810784 | 640129 | 0.22774 | 21.46 | 79.98 | 13.6 | 8.7 |
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 20.53 | 85.54 | 11.4 | 8.7 |
| canterbury | zstd | 6-512KiB-serial | 2810784 | 614223 | 0.21852 | 47.88 | 108.55 | 8.7 | 8.7 |
| canterbury | zstd | 8-512KiB-serial | 2810784 | 611389 | 0.21752 | 39.65 | 109.06 | 8.7 | 8.7 |
| canterbury | zstd | 6-1MiB-serial | 2810784 | 606625 | 0.21582 | 48.56 | 110.25 | 8.7 | 8.7 |
| canterbury | zstd | 8-1MiB-serial | 2810784 | 602863 | 0.21448 | 39.49 | 111.77 | 8.7 | 8.7 |
| canterbury | zstd | 3-1MiB | 2810784 | 631961 | 0.22483 | 70.18 | 105.80 | 8.7 | 8.7 |
| canterbury | zstd | 6-1MiB | 2810784 | 606625 | 0.21582 | 47.00 | 109.70 | 8.7 | 8.7 |
| canterbury | zstd | 8-1MiB | 2810784 | 602863 | 0.21448 | 38.50 | 111.49 | 8.7 | 8.7 |
| canterbury | klauspost | fastest-1MiB | 2810784 | 676056 | 0.24052 | 75.18 | 138.77 | 8.7 | 8.7 |
| canterbury | klauspost | default-1MiB | 2810784 | 644733 | 0.22938 | 53.07 | 133.29 | 8.7 | 8.7 |
| independent | zstd | 6-1MiB | 11056876 | 2654238 | 0.24005 | 61.09 | 430.35 | 13.5 | 8.7 |
| independent | zstd | 8-1MiB | 11056876 | 2599059 | 0.23506 | 43.10 | 428.15 | 13.4 | 8.7 |
| independent | klauspost | fastest-1MiB | 11056876 | 3237299 | 0.29279 | 145.76 | 318.85 | 8.7 | 8.7 |
| independent | klauspost | default-1MiB | 11056876 | 2930202 | 0.26501 | 109.92 | 366.06 | 8.7 | 8.7 |
| independent | klauspost | better-1MiB | 11056876 | 2711608 | 0.24524 | 84.33 | 419.46 | 9.2 | 8.7 |
| independent | lz4 | 3 | 11056876 | 3516126 | 0.31800 | 89.71 | 517.89 | 10.9 | 12.5 |
| independent | gzip | 6 | 11056876 | 2884943 | 0.26092 | 24.48 | 123.50 | 8.7 | 8.7 |
| independent | brotli | 6-128KiB | 11056876 | 2649120 | 0.23959 | 36.98 | 325.42 | 8.7 | 8.7 |
| independent | xz | 2-16MiB | 11056876 | 2539024 | 0.22963 | 13.37 | 113.37 | 9.4 | 8.7 |
| independent | padat-baseline | balanced | 11056876 | 2686261 | 0.24295 | 40.92 | 204.15 | 14.0 | 8.7 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 38.03 | 218.46 | 11.0 | 8.7 |
| independent | zstd | 6-512KiB-serial | 11056876 | 2726293 | 0.24657 | 60.75 | 359.50 | 8.7 | 8.7 |
| independent | zstd | 8-512KiB-serial | 11056876 | 2680516 | 0.24243 | 44.83 | 432.02 | 8.7 | 8.7 |
| independent | zstd | 6-1MiB-serial | 11056876 | 2652503 | 0.23990 | 55.39 | 429.10 | 8.7 | 8.7 |
| independent | zstd | 8-1MiB-serial | 11056876 | 2598797 | 0.23504 | 44.62 | 440.53 | 8.7 | 8.7 |
| independent | zstd | 3-1MiB | 11056876 | 2880394 | 0.26051 | 130.54 | 416.30 | 14.2 | 8.7 |
| real-world | zstd | 8-512KiB-serial | 266647 | 101558 | 0.38087 | 23.71 | 44.08 | 8.7 | 8.7 |
| real-world | zstd | 6-1MiB-serial | 266647 | 101983 | 0.38246 | 25.18 | 44.34 | 8.7 | 8.7 |
| real-world | zstd | 8-1MiB-serial | 266647 | 101314 | 0.37996 | 23.20 | 44.52 | 8.7 | 8.7 |
| real-world | zstd | 3-1MiB | 266647 | 106326 | 0.39875 | 31.44 | 44.96 | 8.7 | 8.7 |
| real-world | zstd | 6-1MiB | 266647 | 101983 | 0.38246 | 24.67 | 44.23 | 8.7 | 8.7 |
| real-world | zstd | 8-1MiB | 266647 | 101314 | 0.37996 | 22.55 | 44.55 | 8.7 | 8.7 |
| real-world | klauspost | fastest-1MiB | 266647 | 119189 | 0.44699 | 44.23 | 50.80 | 8.7 | 8.7 |
| real-world | klauspost | default-1MiB | 266647 | 107068 | 0.40153 | 24.04 | 56.48 | 8.7 | 8.7 |
| real-world | klauspost | better-1MiB | 266647 | 105386 | 0.39523 | 15.66 | 59.54 | 8.7 | 8.7 |
| real-world | lz4 | 3 | 266647 | 123828 | 0.46439 | 35.38 | 54.43 | 8.7 | 8.7 |
| real-world | gzip | 6 | 266647 | 100500 | 0.37690 | 16.62 | 49.57 | 8.7 | 8.7 |
| real-world | brotli | 6-128KiB | 266647 | 95983 | 0.35996 | 18.92 | 50.43 | 8.7 | 8.7 |
| real-world | xz | 2-16MiB | 266647 | 94184 | 0.35322 | 9.60 | 31.46 | 8.7 | 8.7 |
| real-world | padat-baseline | balanced | 266647 | 105234 | 0.39466 | 12.95 | 36.68 | 8.7 | 8.7 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 10.91 | 34.86 | 8.7 | 8.7 |
| real-world | zstd | 6-512KiB-serial | 266647 | 102182 | 0.38321 | 24.81 | 43.02 | 8.7 | 8.7 |
| synthetic | zstd | 8-1MiB-serial | 6143921 | 1845277 | 0.30034 | 71.29 | 130.66 | 8.7 | 8.7 |
| synthetic | zstd | 3-1MiB | 6143921 | 1893915 | 0.30826 | 95.10 | 132.30 | 8.7 | 8.7 |
| synthetic | zstd | 6-1MiB | 6143921 | 1855381 | 0.30199 | 79.34 | 131.90 | 8.7 | 8.7 |
| synthetic | zstd | 8-1MiB | 6143921 | 1845341 | 0.30035 | 68.73 | 132.16 | 8.7 | 8.7 |
| synthetic | klauspost | fastest-1MiB | 6143921 | 1933970 | 0.31478 | 123.97 | 183.74 | 8.7 | 8.7 |
| synthetic | klauspost | default-1MiB | 6143921 | 1889464 | 0.30753 | 89.59 | 183.42 | 8.7 | 8.7 |
| synthetic | klauspost | better-1MiB | 6143921 | 1873759 | 0.30498 | 58.55 | 180.50 | 9.2 | 8.7 |
| synthetic | lz4 | 3 | 6143921 | 2215466 | 0.36059 | 74.48 | 159.22 | 8.7 | 8.7 |
| synthetic | gzip | 6 | 6143921 | 1961255 | 0.31922 | 30.16 | 119.35 | 8.7 | 8.7 |
| synthetic | brotli | 6-128KiB | 6143921 | 1841254 | 0.29969 | 55.81 | 152.78 | 8.7 | 8.7 |
| synthetic | xz | 2-16MiB | 6143921 | 1806608 | 0.29405 | 16.73 | 99.32 | 8.7 | 8.7 |
| synthetic | padat-baseline | balanced | 6143921 | 1818252 | 0.29594 | 36.37 | 104.60 | 14.6 | 8.7 |
| synthetic | padat | balanced | 6143921 | 1821223 | 0.29643 | 25.61 | 109.77 | 11.1 | 8.7 |
| synthetic | zstd | 6-512KiB-serial | 6143921 | 1855501 | 0.30201 | 81.42 | 126.40 | 8.7 | 8.7 |
| synthetic | zstd | 8-512KiB-serial | 6143921 | 1846644 | 0.30056 | 72.71 | 127.54 | 8.7 | 8.7 |
| synthetic | zstd | 6-1MiB-serial | 6143921 | 1855150 | 0.30195 | 80.52 | 127.56 | 8.7 | 8.7 |
| telemetry | klauspost | default-1MiB | 5768205 | 1061018 | 0.18394 | 113.65 | 282.70 | 8.7 | 8.7 |
| telemetry | klauspost | better-1MiB | 5768205 | 1040011 | 0.18030 | 96.37 | 407.26 | 9.6 | 8.7 |
| telemetry | lz4 | 3 | 5768205 | 1528901 | 0.26506 | 132.23 | 583.17 | 8.7 | 8.7 |
| telemetry | gzip | 6 | 5768205 | 1058496 | 0.18351 | 27.58 | 192.21 | 8.7 | 8.7 |
| telemetry | brotli | 6-128KiB | 5768205 | 847057 | 0.14685 | 35.73 | 310.30 | 8.7 | 8.7 |
| telemetry | xz | 2-16MiB | 5768205 | 790620 | 0.13707 | 15.63 | 121.28 | 8.8 | 8.7 |
| telemetry | padat-baseline | balanced | 5768205 | 999469 | 0.17327 | 37.11 | 192.37 | 14.9 | 8.7 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 36.51 | 184.84 | 11.8 | 8.7 |
| telemetry | zstd | 6-512KiB-serial | 5768205 | 958461 | 0.16616 | 81.10 | 416.14 | 8.7 | 8.7 |
| telemetry | zstd | 8-512KiB-serial | 5768205 | 894266 | 0.15503 | 57.08 | 439.09 | 8.7 | 8.7 |
| telemetry | zstd | 6-1MiB-serial | 5768205 | 968935 | 0.16798 | 80.61 | 408.93 | 8.7 | 8.7 |
| telemetry | zstd | 8-1MiB-serial | 5768205 | 911455 | 0.15801 | 58.37 | 433.23 | 8.7 | 8.7 |
| telemetry | zstd | 3-1MiB | 5768205 | 1045857 | 0.18131 | 189.10 | 416.42 | 8.7 | 8.7 |
| telemetry | zstd | 6-1MiB | 5768205 | 968938 | 0.16798 | 80.16 | 380.60 | 8.7 | 8.7 |
| telemetry | zstd | 8-1MiB | 5768205 | 911458 | 0.15801 | 48.73 | 334.34 | 8.7 | 8.7 |
| telemetry | klauspost | fastest-1MiB | 5768205 | 1132424 | 0.19632 | 150.57 | 326.31 | 8.7 | 8.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1306 | 622379 | brotli 6-128KiB | 0.0856 | 561007 |
| independent | 0.2773 | 2673710 | zstd 8-1MiB-serial | 0.2363 | 2598797 |
| real-world | 0.0233 | 104581 | brotli 6-128KiB | 0.0134 | 95983 |
| synthetic | 0.2288 | 1821223 | padat-baseline balanced | 0.1611 | 1818252 |
| telemetry | 0.1507 | 1009858 | zstd 8-512KiB-serial | 0.0964 | 894266 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 632583 | 0.0750 | 0.0196 |
| canterbury | brotli | 6-128KiB | 561007 | 0.0856 | 0.0217 |
| canterbury | xz | 2-16MiB | 556784 | 0.1759 | 0.0374 |
| canterbury | zstd | 6-1MiB-serial | 606625 | 0.0552 | 0.0243 |
| canterbury | zstd | 8-1MiB-serial | 602863 | 0.0679 | 0.0240 |
| canterbury | zstd | 3-1MiB | 631961 | 0.0382 | 0.0253 |
| canterbury | klauspost | fastest-1MiB | 676056 | 0.0357 | 0.0193 |
| canterbury | klauspost | default-1MiB | 644733 | 0.0505 | 0.0201 |
| independent | zstd | 6-1MiB | 2654238 | 0.1726 | 0.0245 |
| independent | klauspost | fastest-1MiB | 3237299 | 0.0723 | 0.0331 |
| independent | klauspost | better-1MiB | 2711608 | 0.1250 | 0.0251 |
| independent | lz4 | 3 | 3516126 | 0.1175 | 0.0204 |
| independent | xz | 2-16MiB | 2539024 | 0.7888 | 0.0930 |
| independent | zstd | 8-512KiB-serial | 2680516 | 0.2352 | 0.0244 |
| independent | zstd | 6-1MiB-serial | 2652503 | 0.1904 | 0.0246 |
| independent | zstd | 8-1MiB-serial | 2598797 | 0.2363 | 0.0239 |
| independent | zstd | 3-1MiB | 2880394 | 0.0808 | 0.0253 |
| real-world | zstd | 8-512KiB-serial | 101558 | 0.0107 | 0.0058 |
| real-world | zstd | 6-1MiB-serial | 101983 | 0.0101 | 0.0057 |
| real-world | zstd | 8-1MiB-serial | 101314 | 0.0110 | 0.0057 |
| real-world | zstd | 3-1MiB | 106326 | 0.0081 | 0.0057 |
| real-world | zstd | 8-1MiB | 101314 | 0.0113 | 0.0057 |
| real-world | klauspost | fastest-1MiB | 119189 | 0.0057 | 0.0050 |
| real-world | klauspost | default-1MiB | 107068 | 0.0106 | 0.0045 |
| real-world | klauspost | better-1MiB | 105386 | 0.0162 | 0.0043 |
| real-world | lz4 | 3 | 123828 | 0.0072 | 0.0047 |
| real-world | brotli | 6-128KiB | 95983 | 0.0134 | 0.0050 |
| real-world | xz | 2-16MiB | 94184 | 0.0265 | 0.0081 |
| synthetic | zstd | 8-1MiB-serial | 1845277 | 0.0822 | 0.0448 |
| synthetic | zstd | 3-1MiB | 1893915 | 0.0616 | 0.0443 |
| synthetic | zstd | 6-1MiB | 1855381 | 0.0739 | 0.0444 |
| synthetic | zstd | 8-1MiB | 1845341 | 0.0852 | 0.0443 |
| synthetic | klauspost | fastest-1MiB | 1933970 | 0.0473 | 0.0319 |
| synthetic | klauspost | default-1MiB | 1889464 | 0.0654 | 0.0319 |
| synthetic | klauspost | better-1MiB | 1873759 | 0.1001 | 0.0325 |
| synthetic | brotli | 6-128KiB | 1841254 | 0.1050 | 0.0384 |
| synthetic | xz | 2-16MiB | 1806608 | 0.3503 | 0.0590 |
| synthetic | padat-baseline | balanced | 1818252 | 0.1611 | 0.0560 |
| synthetic | padat | balanced | 1821223 | 0.2288 | 0.0534 |
| synthetic | zstd | 6-512KiB-serial | 1855501 | 0.0720 | 0.0464 |
| synthetic | zstd | 8-512KiB-serial | 1846644 | 0.0806 | 0.0459 |
| synthetic | zstd | 6-1MiB-serial | 1855150 | 0.0728 | 0.0459 |
| telemetry | klauspost | better-1MiB | 1040011 | 0.0571 | 0.0135 |
| telemetry | lz4 | 3 | 1528901 | 0.0416 | 0.0094 |
| telemetry | brotli | 6-128KiB | 847057 | 0.1540 | 0.0177 |
| telemetry | xz | 2-16MiB | 790620 | 0.3519 | 0.0454 |
| telemetry | zstd | 6-512KiB-serial | 958461 | 0.0678 | 0.0132 |
| telemetry | zstd | 8-512KiB-serial | 894266 | 0.0964 | 0.0125 |
| telemetry | zstd | 8-1MiB-serial | 911455 | 0.0942 | 0.0127 |
| telemetry | zstd | 3-1MiB | 1045857 | 0.0291 | 0.0132 |
