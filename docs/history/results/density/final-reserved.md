# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v3.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| binary | zstd | 6-1MiB | 21158 | 16475 | 0.77867 | 4.41 | 5.66 | 9.0 | 9.0 |
| binary | zstd | 8-1MiB | 21158 | 16477 | 0.77876 | 4.46 | 4.91 | 9.0 | 9.0 |
| binary | klauspost | fastest-1MiB | 21158 | 16540 | 0.78174 | 5.80 | 6.49 | 9.0 | 9.0 |
| binary | klauspost | default-1MiB | 21158 | 16512 | 0.78041 | 4.60 | 8.43 | 9.0 | 9.0 |
| binary | klauspost | better-1MiB | 21158 | 16526 | 0.78108 | 2.63 | 7.52 | 9.0 | 9.0 |
| binary | lz4 | 3 | 21158 | 16929 | 0.80012 | 6.22 | 6.50 | 9.0 | 9.0 |
| binary | gzip | 6 | 21158 | 16517 | 0.78065 | 6.83 | 7.20 | 9.0 | 9.0 |
| binary | brotli | 6-128KiB | 21158 | 16375 | 0.77394 | 3.54 | 6.20 | 9.0 | 9.0 |
| binary | xz | 2-16MiB | 21158 | 16384 | 0.77436 | 2.11 | 5.08 | 9.0 | 9.0 |
| binary | padat-baseline | balanced | 21158 | 16803 | 0.79417 | 1.76 | 4.70 | 9.0 | 9.0 |
| binary | padat | balanced | 21158 | 16799 | 0.79398 | 1.86 | 3.84 | 9.0 | 9.0 |
| binary | zstd | 6-512KiB-serial | 21158 | 16475 | 0.77867 | 4.14 | 4.33 | 9.0 | 9.0 |
| binary | zstd | 8-512KiB-serial | 21158 | 16477 | 0.77876 | 3.64 | 4.62 | 9.0 | 9.0 |
| binary | zstd | 6-1MiB-serial | 21158 | 16475 | 0.77867 | 4.50 | 5.02 | 9.0 | 9.0 |
| binary | zstd | 8-1MiB-serial | 21158 | 16477 | 0.77876 | 4.15 | 5.25 | 9.0 | 9.0 |
| binary | zstd | 3-1MiB | 21158 | 16507 | 0.78018 | 3.98 | 4.93 | 9.0 | 9.0 |
| scientific | zstd | 8-512KiB-serial | 1310720 | 688984 | 0.52565 | 39.73 | 143.71 | 8.9 | 8.9 |
| scientific | zstd | 6-1MiB-serial | 1310720 | 663404 | 0.50614 | 42.87 | 160.96 | 8.9 | 8.9 |
| scientific | zstd | 8-1MiB-serial | 1310720 | 663507 | 0.50622 | 38.99 | 157.37 | 8.9 | 8.9 |
| scientific | zstd | 3-1MiB | 1310720 | 673605 | 0.51392 | 66.18 | 166.54 | 8.9 | 8.9 |
| scientific | zstd | 6-1MiB | 1310720 | 662920 | 0.50577 | 42.21 | 175.16 | 8.9 | 8.9 |
| scientific | zstd | 8-1MiB | 1310720 | 662400 | 0.50537 | 35.50 | 156.41 | 8.9 | 8.9 |
| scientific | klauspost | fastest-1MiB | 1310720 | 796775 | 0.60789 | 63.66 | 138.92 | 8.9 | 8.9 |
| scientific | klauspost | default-1MiB | 1310720 | 767230 | 0.58535 | 47.48 | 129.11 | 8.9 | 8.9 |
| scientific | klauspost | better-1MiB | 1310720 | 746941 | 0.56987 | 31.17 | 143.35 | 9.6 | 8.9 |
| scientific | lz4 | 3 | 1310720 | 881193 | 0.67230 | 42.65 | 221.03 | 8.9 | 8.9 |
| scientific | gzip | 6 | 1310720 | 618366 | 0.47178 | 12.50 | 82.50 | 9.0 | 9.0 |
| scientific | brotli | 6-128KiB | 1310720 | 511930 | 0.39057 | 17.27 | 124.81 | 9.0 | 9.0 |
| scientific | xz | 2-16MiB | 1310720 | 437544 | 0.33382 | 7.85 | 49.03 | 9.0 | 9.0 |
| scientific | padat-baseline | balanced | 1310720 | 368326 | 0.28101 | 13.41 | 86.84 | 12.4 | 9.0 |
| scientific | padat | balanced | 1310720 | 368326 | 0.28101 | 11.42 | 93.50 | 12.9 | 9.0 |
| scientific | zstd | 6-512KiB-serial | 1310720 | 688557 | 0.52533 | 42.84 | 150.13 | 9.0 | 9.0 |
| source | zstd | 8-1MiB-serial | 740437 | 58286 | 0.07872 | 44.55 | 78.59 | 9.0 | 9.0 |
| source | zstd | 3-1MiB | 740437 | 71625 | 0.09673 | 71.16 | 93.19 | 9.0 | 9.0 |
| source | zstd | 6-1MiB | 740437 | 59940 | 0.08095 | 52.06 | 101.96 | 9.0 | 9.0 |
| source | zstd | 8-1MiB | 740437 | 58286 | 0.07872 | 42.82 | 93.12 | 9.0 | 9.0 |
| source | klauspost | fastest-1MiB | 740437 | 77481 | 0.10464 | 91.73 | 121.79 | 9.0 | 9.0 |
| source | klauspost | default-1MiB | 740437 | 72565 | 0.09800 | 51.81 | 96.27 | 9.0 | 9.0 |
| source | klauspost | better-1MiB | 740437 | 64000 | 0.08644 | 26.72 | 102.45 | 9.0 | 9.0 |
| source | lz4 | 3 | 740437 | 86378 | 0.11666 | 72.75 | 119.66 | 9.0 | 9.0 |
| source | gzip | 6 | 740437 | 66938 | 0.09040 | 45.89 | 89.17 | 9.0 | 9.0 |
| source | brotli | 6-128KiB | 740437 | 57379 | 0.07749 | 39.76 | 102.87 | 9.0 | 9.0 |
| source | xz | 2-16MiB | 740437 | 56188 | 0.07588 | 22.02 | 71.91 | 9.0 | 9.0 |
| source | padat-baseline | balanced | 740437 | 68252 | 0.09218 | 22.38 | 70.08 | 9.0 | 9.0 |
| source | padat | balanced | 740437 | 67849 | 0.09163 | 20.05 | 61.99 | 9.0 | 9.0 |
| source | zstd | 6-512KiB-serial | 740437 | 60139 | 0.08122 | 50.22 | 87.84 | 9.0 | 9.0 |
| source | zstd | 8-512KiB-serial | 740437 | 58454 | 0.07895 | 44.86 | 103.49 | 9.0 | 9.0 |
| source | zstd | 6-1MiB-serial | 740437 | 59940 | 0.08095 | 54.23 | 107.43 | 9.0 | 9.0 |
| structured | padat | balanced | 777724 | 115614 | 0.14866 | 31.90 | 150.23 | 10.7 | 8.1 |
| structured | zstd | 6-512KiB-serial | 777724 | 108028 | 0.13890 | 64.94 | 175.81 | 8.2 | 8.2 |
| structured | zstd | 8-512KiB-serial | 777724 | 101859 | 0.13097 | 48.31 | 212.39 | 8.6 | 8.6 |
| structured | zstd | 6-1MiB-serial | 777724 | 108451 | 0.13945 | 68.43 | 194.16 | 8.6 | 8.6 |
| structured | zstd | 8-1MiB-serial | 777724 | 102257 | 0.13148 | 50.47 | 234.19 | 8.6 | 8.6 |
| structured | zstd | 3-1MiB | 777724 | 117728 | 0.15138 | 132.12 | 214.65 | 8.6 | 8.6 |
| structured | zstd | 6-1MiB | 777724 | 108451 | 0.13945 | 61.16 | 209.16 | 8.6 | 8.6 |
| structured | zstd | 8-1MiB | 777724 | 102257 | 0.13148 | 53.99 | 205.58 | 8.6 | 8.6 |
| structured | klauspost | fastest-1MiB | 777724 | 115868 | 0.14898 | 122.11 | 205.17 | 8.6 | 8.6 |
| structured | klauspost | default-1MiB | 777724 | 120485 | 0.15492 | 88.07 | 209.16 | 8.6 | 8.6 |
| structured | klauspost | better-1MiB | 777724 | 117210 | 0.15071 | 54.20 | 161.50 | 8.6 | 8.6 |
| structured | lz4 | 3 | 777724 | 176680 | 0.22718 | 107.99 | 291.06 | 8.6 | 8.6 |
| structured | gzip | 6 | 777724 | 116785 | 0.15016 | 37.55 | 143.71 | 8.7 | 8.7 |
| structured | brotli | 6-128KiB | 777724 | 104917 | 0.13490 | 38.97 | 209.02 | 8.7 | 8.7 |
| structured | xz | 2-16MiB | 777724 | 91904 | 0.11817 | 19.25 | 108.20 | 8.7 | 8.7 |
| structured | padat-baseline | balanced | 777724 | 126894 | 0.16316 | 32.17 | 147.78 | 10.6 | 8.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| binary | 0.0109 | 16799 | brotli 6-128KiB | 0.0057 | 16375 |
| scientific | 0.1094 | 368326 | padat-baseline balanced | 0.0932 | 368326 |
| source | 0.0352 | 67849 | xz 2-16MiB | 0.0321 | 56188 |
| structured | 0.0232 | 115614 | zstd 8-512KiB-serial | 0.0154 | 101859 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| binary | zstd | 6-1MiB | 16475 | 0.0046 | 0.0036 |
| binary | klauspost | default-1MiB | 16512 | 0.0044 | 0.0024 |
| binary | gzip | 6 | 16517 | 0.0030 | 0.0028 |
| binary | brotli | 6-128KiB | 16375 | 0.0057 | 0.0033 |
| binary | zstd | 6-1MiB-serial | 16475 | 0.0045 | 0.0040 |
| scientific | zstd | 6-1MiB-serial | 663404 | 0.0292 | 0.0078 |
| scientific | zstd | 3-1MiB | 673605 | 0.0189 | 0.0075 |
| scientific | zstd | 6-1MiB | 662920 | 0.0296 | 0.0071 |
| scientific | zstd | 8-1MiB | 662400 | 0.0352 | 0.0080 |
| scientific | lz4 | 3 | 881193 | 0.0293 | 0.0057 |
| scientific | brotli | 6-128KiB | 511930 | 0.0724 | 0.0100 |
| scientific | padat-baseline | balanced | 368326 | 0.0932 | 0.0144 |
| scientific | padat | balanced | 368326 | 0.1094 | 0.0134 |
| source | zstd | 8-1MiB-serial | 58286 | 0.0159 | 0.0090 |
| source | zstd | 3-1MiB | 71625 | 0.0099 | 0.0076 |
| source | zstd | 8-1MiB | 58286 | 0.0165 | 0.0076 |
| source | klauspost | fastest-1MiB | 77481 | 0.0077 | 0.0058 |
| source | brotli | 6-128KiB | 57379 | 0.0178 | 0.0069 |
| source | xz | 2-16MiB | 56188 | 0.0321 | 0.0098 |
| source | zstd | 8-512KiB-serial | 58454 | 0.0157 | 0.0068 |
| source | zstd | 6-1MiB-serial | 59940 | 0.0130 | 0.0066 |
| structured | zstd | 6-512KiB-serial | 108028 | 0.0114 | 0.0042 |
| structured | zstd | 8-512KiB-serial | 101859 | 0.0154 | 0.0035 |
| structured | zstd | 6-1MiB-serial | 108451 | 0.0108 | 0.0038 |
| structured | zstd | 8-1MiB-serial | 102257 | 0.0147 | 0.0032 |
| structured | zstd | 3-1MiB | 117728 | 0.0056 | 0.0035 |
| structured | zstd | 6-1MiB | 108451 | 0.0121 | 0.0035 |
| structured | zstd | 8-1MiB | 102257 | 0.0137 | 0.0036 |
| structured | klauspost | fastest-1MiB | 115868 | 0.0061 | 0.0036 |
| structured | lz4 | 3 | 176680 | 0.0069 | 0.0025 |
| structured | xz | 2-16MiB | 91904 | 0.0385 | 0.0069 |
