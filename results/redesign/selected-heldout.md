# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 2810784 | 632583 | 0.22506 | 35.31 | 142.89 | 9.1 | 8.7 |
| canterbury | lz4 | 3 | 2810784 | 984046 | 0.35010 | 65.65 | 141.66 | 8.7 | 8.7 |
| canterbury | gzip | 6 | 2810784 | 733662 | 0.26102 | 20.39 | 96.60 | 8.7 | 8.7 |
| canterbury | brotli | 6-128KiB | 2810784 | 561007 | 0.19959 | 31.31 | 123.49 | 8.7 | 8.7 |
| canterbury | xz | 2-16MiB | 2810784 | 556784 | 0.19809 | 15.02 | 70.84 | 8.7 | 8.7 |
| canterbury | padat-baseline | balanced | 2810784 | 640129 | 0.22774 | 22.76 | 85.13 | 13.6 | 8.7 |
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 20.58 | 87.41 | 11.3 | 8.7 |
| canterbury | zstd | 6-512KiB-serial | 2810784 | 614223 | 0.21852 | 46.55 | 111.69 | 8.7 | 8.7 |
| canterbury | zstd | 8-512KiB-serial | 2810784 | 611389 | 0.21752 | 39.66 | 110.05 | 8.7 | 8.7 |
| canterbury | zstd | 6-1MiB-serial | 2810784 | 606625 | 0.21582 | 48.05 | 111.20 | 8.7 | 8.7 |
| canterbury | zstd | 8-1MiB-serial | 2810784 | 602863 | 0.21448 | 39.17 | 110.00 | 8.7 | 8.7 |
| canterbury | zstd | 3-1MiB | 2810784 | 631961 | 0.22483 | 70.17 | 110.40 | 8.7 | 8.7 |
| canterbury | zstd | 6-1MiB | 2810784 | 606625 | 0.21582 | 47.58 | 111.73 | 8.7 | 8.7 |
| canterbury | zstd | 8-1MiB | 2810784 | 602863 | 0.21448 | 38.32 | 109.61 | 8.7 | 8.7 |
| canterbury | klauspost | fastest-1MiB | 2810784 | 676056 | 0.24052 | 71.20 | 127.85 | 8.7 | 8.7 |
| canterbury | klauspost | default-1MiB | 2810784 | 644733 | 0.22938 | 54.31 | 140.13 | 8.7 | 8.7 |
| independent | zstd | 6-1MiB | 11056876 | 2654238 | 0.24005 | 63.97 | 470.96 | 13.5 | 8.7 |
| independent | zstd | 8-1MiB | 11056876 | 2599059 | 0.23506 | 47.05 | 470.49 | 13.5 | 8.7 |
| independent | klauspost | fastest-1MiB | 11056876 | 3237299 | 0.29279 | 153.90 | 354.04 | 8.7 | 8.7 |
| independent | klauspost | default-1MiB | 11056876 | 2930202 | 0.26501 | 118.47 | 391.53 | 8.7 | 8.7 |
| independent | klauspost | better-1MiB | 11056876 | 2711608 | 0.24524 | 84.73 | 438.93 | 9.2 | 8.7 |
| independent | lz4 | 3 | 11056876 | 3516126 | 0.31800 | 88.82 | 558.24 | 10.7 | 12.5 |
| independent | gzip | 6 | 11056876 | 2884943 | 0.26092 | 25.79 | 158.71 | 8.7 | 8.7 |
| independent | brotli | 6-128KiB | 11056876 | 2649120 | 0.23959 | 39.39 | 344.15 | 8.7 | 8.7 |
| independent | xz | 2-16MiB | 11056876 | 2539024 | 0.22963 | 13.63 | 114.39 | 9.4 | 8.7 |
| independent | padat-baseline | balanced | 11056876 | 2686261 | 0.24295 | 40.11 | 191.00 | 14.0 | 8.7 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 38.45 | 220.37 | 11.1 | 8.7 |
| independent | zstd | 6-512KiB-serial | 11056876 | 2726293 | 0.24657 | 65.73 | 447.35 | 8.7 | 8.7 |
| independent | zstd | 8-512KiB-serial | 11056876 | 2680516 | 0.24243 | 48.29 | 465.05 | 8.7 | 8.7 |
| independent | zstd | 6-1MiB-serial | 11056876 | 2652503 | 0.23990 | 65.31 | 465.97 | 8.7 | 8.7 |
| independent | zstd | 8-1MiB-serial | 11056876 | 2598797 | 0.23504 | 45.91 | 460.72 | 8.7 | 8.7 |
| independent | zstd | 3-1MiB | 11056876 | 2880394 | 0.26051 | 136.23 | 448.85 | 14.2 | 8.7 |
| real-world | zstd | 8-512KiB-serial | 266647 | 101558 | 0.38087 | 24.02 | 45.32 | 8.7 | 8.7 |
| real-world | zstd | 6-1MiB-serial | 266647 | 101983 | 0.38246 | 23.31 | 43.05 | 8.7 | 8.7 |
| real-world | zstd | 8-1MiB-serial | 266647 | 101314 | 0.37996 | 23.40 | 44.25 | 8.7 | 8.7 |
| real-world | zstd | 3-1MiB | 266647 | 106326 | 0.39875 | 31.53 | 44.63 | 8.7 | 8.7 |
| real-world | zstd | 6-1MiB | 266647 | 101983 | 0.38246 | 25.06 | 46.45 | 8.7 | 8.7 |
| real-world | zstd | 8-1MiB | 266647 | 101314 | 0.37996 | 23.62 | 46.10 | 8.7 | 8.7 |
| real-world | klauspost | fastest-1MiB | 266647 | 119189 | 0.44699 | 41.09 | 56.65 | 8.7 | 8.7 |
| real-world | klauspost | default-1MiB | 266647 | 107068 | 0.40153 | 24.06 | 58.43 | 8.7 | 8.7 |
| real-world | klauspost | better-1MiB | 266647 | 105386 | 0.39523 | 16.05 | 54.39 | 8.7 | 8.7 |
| real-world | lz4 | 3 | 266647 | 123828 | 0.46439 | 35.25 | 54.23 | 8.7 | 8.7 |
| real-world | gzip | 6 | 266647 | 100500 | 0.37690 | 16.20 | 48.81 | 8.7 | 8.7 |
| real-world | brotli | 6-128KiB | 266647 | 95983 | 0.35996 | 18.40 | 52.28 | 8.7 | 8.7 |
| real-world | xz | 2-16MiB | 266647 | 94184 | 0.35322 | 9.79 | 32.77 | 8.7 | 8.7 |
| real-world | padat-baseline | balanced | 266647 | 105234 | 0.39466 | 12.63 | 36.27 | 8.7 | 8.7 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 10.84 | 37.51 | 8.7 | 8.7 |
| real-world | zstd | 6-512KiB-serial | 266647 | 102182 | 0.38321 | 26.03 | 44.82 | 8.7 | 8.7 |
| synthetic | zstd | 8-1MiB-serial | 6143921 | 1845277 | 0.30034 | 70.98 | 135.36 | 8.7 | 8.7 |
| synthetic | zstd | 3-1MiB | 6143921 | 1893915 | 0.30826 | 97.95 | 135.72 | 8.7 | 8.7 |
| synthetic | zstd | 6-1MiB | 6143921 | 1855381 | 0.30199 | 79.81 | 136.74 | 8.7 | 8.7 |
| synthetic | zstd | 8-1MiB | 6143921 | 1845341 | 0.30035 | 70.03 | 135.15 | 8.7 | 8.7 |
| synthetic | klauspost | fastest-1MiB | 6143921 | 1933970 | 0.31478 | 128.45 | 181.74 | 8.7 | 8.7 |
| synthetic | klauspost | default-1MiB | 6143921 | 1889464 | 0.30753 | 92.62 | 182.82 | 8.7 | 8.7 |
| synthetic | klauspost | better-1MiB | 6143921 | 1873759 | 0.30498 | 57.72 | 192.26 | 9.2 | 8.7 |
| synthetic | lz4 | 3 | 6143921 | 2215466 | 0.36059 | 74.50 | 160.39 | 8.7 | 8.7 |
| synthetic | gzip | 6 | 6143921 | 1961255 | 0.31922 | 30.35 | 119.68 | 8.7 | 8.7 |
| synthetic | brotli | 6-128KiB | 6143921 | 1841254 | 0.29969 | 55.20 | 151.49 | 8.7 | 8.7 |
| synthetic | xz | 2-16MiB | 6143921 | 1806608 | 0.29405 | 16.70 | 100.23 | 8.7 | 8.7 |
| synthetic | padat-baseline | balanced | 6143921 | 1818252 | 0.29594 | 37.24 | 111.44 | 14.6 | 8.7 |
| synthetic | padat | balanced | 6143921 | 1821223 | 0.29643 | 33.96 | 109.58 | 11.1 | 8.7 |
| synthetic | zstd | 6-512KiB-serial | 6143921 | 1855501 | 0.30201 | 79.49 | 126.04 | 8.7 | 8.7 |
| synthetic | zstd | 8-512KiB-serial | 6143921 | 1846644 | 0.30056 | 72.02 | 134.53 | 8.7 | 8.7 |
| synthetic | zstd | 6-1MiB-serial | 6143921 | 1855150 | 0.30195 | 80.96 | 132.46 | 8.7 | 8.7 |
| telemetry | klauspost | default-1MiB | 5768205 | 1061018 | 0.18394 | 131.18 | 326.65 | 8.7 | 8.7 |
| telemetry | klauspost | better-1MiB | 5768205 | 1040011 | 0.18030 | 95.67 | 419.01 | 9.6 | 8.7 |
| telemetry | lz4 | 3 | 5768205 | 1528901 | 0.26506 | 133.25 | 597.58 | 8.7 | 8.7 |
| telemetry | gzip | 6 | 5768205 | 1058496 | 0.18351 | 27.78 | 190.57 | 8.7 | 8.7 |
| telemetry | brotli | 6-128KiB | 5768205 | 847057 | 0.14685 | 40.53 | 358.70 | 8.7 | 8.7 |
| telemetry | xz | 2-16MiB | 5768205 | 790620 | 0.13707 | 18.76 | 138.91 | 8.8 | 8.7 |
| telemetry | padat-baseline | balanced | 5768205 | 999469 | 0.17327 | 45.21 | 209.00 | 14.9 | 8.7 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 40.10 | 231.01 | 11.6 | 8.7 |
| telemetry | zstd | 6-512KiB-serial | 5768205 | 958461 | 0.16616 | 82.25 | 404.41 | 8.7 | 8.7 |
| telemetry | zstd | 8-512KiB-serial | 5768205 | 894266 | 0.15503 | 57.09 | 428.72 | 8.7 | 8.7 |
| telemetry | zstd | 6-1MiB-serial | 5768205 | 968935 | 0.16798 | 78.76 | 403.34 | 8.7 | 8.7 |
| telemetry | zstd | 8-1MiB-serial | 5768205 | 911455 | 0.15801 | 57.84 | 419.18 | 8.7 | 8.7 |
| telemetry | zstd | 3-1MiB | 5768205 | 1045857 | 0.18131 | 182.91 | 394.44 | 8.7 | 8.7 |
| telemetry | zstd | 6-1MiB | 5768205 | 968938 | 0.16798 | 64.93 | 418.74 | 8.7 | 8.7 |
| telemetry | zstd | 8-1MiB | 5768205 | 911458 | 0.15801 | 59.79 | 425.84 | 8.7 | 8.7 |
| telemetry | klauspost | fastest-1MiB | 5768205 | 1132424 | 0.19632 | 185.09 | 400.53 | 8.7 | 8.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1302 | 622379 | brotli 6-128KiB | 0.0856 | 561007 |
| independent | 0.2742 | 2673710 | zstd 8-1MiB-serial | 0.2297 | 2598797 |
| real-world | 0.0235 | 104581 | brotli 6-128KiB | 0.0138 | 95983 |
| synthetic | 0.1725 | 1821223 | padat-baseline balanced | 0.1573 | 1818252 |
| telemetry | 0.1372 | 1009858 | brotli 6-128KiB | 0.1357 | 847057 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | klauspost | better-1MiB | 632583 | 0.0759 | 0.0188 |
| canterbury | lz4 | 3 | 984046 | 0.0408 | 0.0189 |
| canterbury | brotli | 6-128KiB | 561007 | 0.0856 | 0.0217 |
| canterbury | xz | 2-16MiB | 556784 | 0.1785 | 0.0378 |
| canterbury | zstd | 6-1MiB-serial | 606625 | 0.0558 | 0.0241 |
| canterbury | zstd | 8-1MiB-serial | 602863 | 0.0684 | 0.0244 |
| canterbury | zstd | 3-1MiB | 631961 | 0.0382 | 0.0243 |
| canterbury | zstd | 6-1MiB | 606625 | 0.0563 | 0.0240 |
| canterbury | klauspost | fastest-1MiB | 676056 | 0.0376 | 0.0210 |
| canterbury | klauspost | default-1MiB | 644733 | 0.0494 | 0.0191 |
| independent | zstd | 6-1MiB | 2654238 | 0.1648 | 0.0224 |
| independent | zstd | 8-1MiB | 2599059 | 0.2241 | 0.0224 |
| independent | klauspost | fastest-1MiB | 3237299 | 0.0685 | 0.0298 |
| independent | klauspost | better-1MiB | 2711608 | 0.1245 | 0.0240 |
| independent | lz4 | 3 | 3516126 | 0.1187 | 0.0189 |
| independent | xz | 2-16MiB | 2539024 | 0.7735 | 0.0922 |
| independent | zstd | 6-512KiB-serial | 2726293 | 0.1604 | 0.0236 |
| independent | zstd | 6-1MiB-serial | 2652503 | 0.1615 | 0.0226 |
| independent | zstd | 8-1MiB-serial | 2598797 | 0.2297 | 0.0229 |
| independent | zstd | 3-1MiB | 2880394 | 0.0774 | 0.0235 |
| real-world | zstd | 8-512KiB-serial | 101558 | 0.0106 | 0.0056 |
| real-world | zstd | 3-1MiB | 106326 | 0.0081 | 0.0057 |
| real-world | zstd | 6-1MiB | 101983 | 0.0101 | 0.0055 |
| real-world | zstd | 8-1MiB | 101314 | 0.0108 | 0.0055 |
| real-world | klauspost | fastest-1MiB | 119189 | 0.0062 | 0.0045 |
| real-world | klauspost | default-1MiB | 107068 | 0.0106 | 0.0044 |
| real-world | klauspost | better-1MiB | 105386 | 0.0158 | 0.0047 |
| real-world | brotli | 6-128KiB | 95983 | 0.0138 | 0.0049 |
| real-world | xz | 2-16MiB | 94184 | 0.0260 | 0.0078 |
| real-world | zstd | 6-512KiB-serial | 102182 | 0.0098 | 0.0057 |
| synthetic | zstd | 8-1MiB-serial | 1845277 | 0.0825 | 0.0433 |
| synthetic | zstd | 3-1MiB | 1893915 | 0.0598 | 0.0432 |
| synthetic | zstd | 6-1MiB | 1855381 | 0.0734 | 0.0428 |
| synthetic | klauspost | fastest-1MiB | 1933970 | 0.0456 | 0.0322 |
| synthetic | klauspost | default-1MiB | 1889464 | 0.0633 | 0.0320 |
| synthetic | klauspost | better-1MiB | 1873759 | 0.1015 | 0.0305 |
| synthetic | brotli | 6-128KiB | 1841254 | 0.1061 | 0.0387 |
| synthetic | xz | 2-16MiB | 1806608 | 0.3508 | 0.0585 |
| synthetic | padat-baseline | balanced | 1818252 | 0.1573 | 0.0526 |
| synthetic | zstd | 8-512KiB-serial | 1846644 | 0.0814 | 0.0436 |
| synthetic | zstd | 6-1MiB-serial | 1855150 | 0.0724 | 0.0442 |
| telemetry | klauspost | better-1MiB | 1040011 | 0.0575 | 0.0131 |
| telemetry | lz4 | 3 | 1528901 | 0.0413 | 0.0092 |
| telemetry | brotli | 6-128KiB | 847057 | 0.1357 | 0.0153 |
| telemetry | xz | 2-16MiB | 790620 | 0.2932 | 0.0396 |
| telemetry | zstd | 6-512KiB-serial | 958461 | 0.0669 | 0.0136 |
| telemetry | zstd | 8-512KiB-serial | 894266 | 0.0964 | 0.0128 |
| telemetry | zstd | 8-1MiB-serial | 911455 | 0.0951 | 0.0131 |
| telemetry | zstd | 3-1MiB | 1045857 | 0.0301 | 0.0139 |
| telemetry | zstd | 6-1MiB | 968938 | 0.0847 | 0.0131 |
| telemetry | zstd | 8-1MiB | 911458 | 0.0920 | 0.0129 |
| telemetry | klauspost | fastest-1MiB | 1132424 | 0.0297 | 0.0137 |
