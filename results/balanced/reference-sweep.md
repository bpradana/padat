# Benchmark results

1 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | zstd | 1 | 211938580 | 73276889 | 0.34575 | 152.12 | 248.19 | 15.1 | 8.6 |
| silesia | zstd | 3 | 211938580 | 66216521 | 0.31243 | 138.68 | 457.95 | 40.9 | 8.6 |
| silesia | zstd | 6 | 211938580 | 61352016 | 0.28948 | 63.05 | 522.85 | 42.2 | 8.6 |
| silesia | zstd | 9 | 211938580 | 59182131 | 0.27924 | 41.83 | 517.96 | 68.6 | 8.6 |
| silesia | zstd | 12 | 211938580 | 58033888 | 0.27382 | 21.29 | 505.66 | 98.6 | 8.6 |
| silesia | zstd | 15 | 211938580 | 57013315 | 0.26901 | 6.21 | 450.81 | 122.6 | 8.6 |
| silesia | lz4 | 1 | 211938580 | 100934427 | 0.47624 | 254.94 | 394.85 | 16.9 | 26.9 |
| silesia | lz4 | 3 | 211938580 | 81434811 | 0.38424 | 81.09 | 768.21 | 13.0 | 30.6 |
| silesia | lz4 | 6 | 211938580 | 78491204 | 0.37035 | 44.28 | 738.07 | 14.3 | 30.6 |
| silesia | lz4 | 9 | 211938580 | 77992601 | 0.36800 | 27.90 | 800.10 | 12.8 | 30.6 |
| silesia | lz4 | 12 | 211938580 | 77372720 | 0.36507 | 9.55 | 749.43 | 14.2 | 30.6 |
| silesia | brotli | 1 | 211938580 | 74247418 | 0.35033 | 211.19 | 149.54 | 8.6 | 17.9 |
| silesia | brotli | 3 | 211938580 | 67367063 | 0.31786 | 92.89 | 228.25 | 34.4 | 18.0 |
| silesia | brotli | 5 | 211938580 | 60850321 | 0.28711 | 27.28 | 312.75 | 82.6 | 19.5 |
| silesia | brotli | 7 | 211938580 | 57934221 | 0.27335 | 11.34 | 293.59 | 81.6 | 19.4 |
| silesia | brotli | 9 | 211938580 | 56491650 | 0.26655 | 5.14 | 311.05 | 106.5 | 19.3 |
| silesia | bzip2 | 1 | 211938580 | 60509041 | 0.28550 | 13.04 | 38.85 | 8.6 | 8.6 |
| silesia | bzip2 | 3 | 211938580 | 56965167 | 0.26878 | 12.56 | 37.27 | 8.6 | 8.6 |
| silesia | bzip2 | 6 | 211938580 | 55315155 | 0.26100 | 11.87 | 31.25 | 8.6 | 8.6 |
| silesia | bzip2 | 9 | 211938580 | 54506769 | 0.25718 | 11.13 | 26.43 | 8.6 | 8.6 |
| silesia | xz | 0 | 211938580 | 62590492 | 0.29532 | 18.00 | 70.08 | 8.6 | 8.6 |
| silesia | xz | 2 | 211938580 | 56716756 | 0.26761 | 8.74 | 90.14 | 16.9 | 8.6 |
| silesia | xz | 4 | 211938580 | 52128188 | 0.24596 | 3.66 | 95.39 | 48.0 | 8.6 |
| silesia | xz | 6 | 211938580 | 49233340 | 0.23230 | 2.38 | 97.41 | 94.0 | 9.0 |
| silesia | zstd | 9-small-window | 211938580 | 64758422 | 0.30555 | 43.70 | 248.44 | 9.5 | 8.6 |
| silesia | lz4 | 9-64KiB | 211938580 | 85609320 | 0.40393 | 38.66 | 384.53 | 16.2 | 26.8 |
| silesia | brotli | 6-small-window | 211938580 | 62248908 | 0.29371 | 31.84 | 205.76 | 8.6 | 8.6 |
| silesia | xz | 6-16MiB | 211938580 | 51160796 | 0.24139 | 2.99 | 80.14 | 13.5 | 8.6 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| silesia | zstd | 1 | 73276889 | 1.3287 | 0.8144 |
| silesia | zstd | 3 | 66216521 | 1.4575 | 0.4414 |
| silesia | zstd | 6 | 61352016 | 3.2059 | 0.3866 |
| silesia | zstd | 9 | 59182131 | 4.8320 | 0.3902 |
| silesia | zstd | 12 | 58033888 | 9.4945 | 0.3997 |
| silesia | zstd | 15 | 57013315 | 32.5633 | 0.4483 |
| silesia | lz4 | 1 | 100934427 | 0.7928 | 0.5119 |
| silesia | lz4 | 3 | 81434811 | 2.4925 | 0.2631 |
| silesia | lz4 | 6 | 78491204 | 4.5650 | 0.2738 |
| silesia | lz4 | 9 | 77992601 | 7.2454 | 0.2526 |
| silesia | lz4 | 12 | 77372720 | 21.1589 | 0.2697 |
| silesia | brotli | 1 | 74247418 | 0.9571 | 1.3516 |
| silesia | brotli | 7 | 57934221 | 17.8204 | 0.6884 |
| silesia | brotli | 9 | 56491650 | 39.3443 | 0.6498 |
| silesia | bzip2 | 3 | 56965167 | 16.0884 | 5.4230 |
| silesia | bzip2 | 6 | 55315155 | 17.0217 | 6.4681 |
| silesia | bzip2 | 9 | 54506769 | 18.1562 | 7.6467 |
| silesia | xz | 2 | 56716756 | 23.1198 | 2.2424 |
| silesia | xz | 4 | 52128188 | 55.2112 | 2.1189 |
| silesia | xz | 6 | 49233340 | 85.0884 | 2.0749 |
| silesia | xz | 6-16MiB | 51160796 | 67.5916 | 2.5220 |
