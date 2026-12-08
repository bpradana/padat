# Benchmark results

1 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | padat | fast | 22567788 | 10843113 | 0.48047 | 41.67 | 79.02 | 12.3 | 12.3 |
| silesia | padat | balanced | 22567788 | 9926908 | 0.43987 | 16.88 | 92.33 | 18.8 | 12.3 |
| silesia | padat | high | 22567788 | 9531035 | 0.42233 | 4.05 | 61.61 | 45.9 | 12.3 |
| silesia | padat | extreme | 22567788 | 9401778 | 0.41660 | 2.05 | 63.44 | 67.5 | 12.3 |
| silesia | gzip | 1 | 22567788 | 10381845 | 0.46003 | 51.18 | 104.47 | 12.3 | 12.3 |
| silesia | gzip | 9 | 22567788 | 9663254 | 0.42819 | 8.15 | 130.58 | 12.3 | 12.3 |
| silesia | zstd | 1 | 22567788 | 10761785 | 0.47686 | 130.82 | 329.68 | 12.5 | 12.3 |
| silesia | zstd | 9 | 22567788 | 9050527 | 0.40104 | 31.08 | 349.52 | 25.6 | 12.3 |
| silesia | brotli | 1 | 22567788 | 10522872 | 0.46628 | 177.07 | 136.42 | 12.3 | 17.9 |
| silesia | brotli | 9 | 22567788 | 8827744 | 0.39117 | 4.12 | 190.98 | 68.7 | 12.3 |
| silesia | lz4 | 1 | 22567788 | 13461092 | 0.59647 | 195.56 | 342.38 | 14.2 | 17.0 |
| silesia | lz4 | 9 | 22567788 | 10756655 | 0.47664 | 20.31 | 471.55 | 12.3 | 15.6 |
| silesia | xz | 0 | 22567788 | 8905248 | 0.39460 | 13.55 | 53.34 | 12.3 | 12.3 |
| silesia | xz | 6 | 22567788 | 7618560 | 0.33759 | 2.38 | 63.11 | 90.9 | 12.3 |
| silesia | bzip2 | 1 | 22567788 | 8209845 | 0.36379 | 13.21 | 35.32 | 12.3 | 12.3 |
| silesia | bzip2 | 9 | 22567788 | 7822990 | 0.34664 | 12.24 | 24.26 | 12.3 | 12.3 |
| synthetic | padat | fast | 1572864 | 444663 | 0.28271 | 70.96 | 127.96 | 12.3 | 12.3 |
| synthetic | padat | balanced | 1572864 | 442247 | 0.28117 | 30.00 | 116.24 | 12.3 | 12.3 |
| synthetic | padat | high | 1572864 | 438930 | 0.27906 | 7.25 | 123.58 | 13.7 | 12.3 |
| synthetic | padat | extreme | 1572864 | 438170 | 0.27858 | 4.38 | 110.07 | 15.5 | 12.3 |
| synthetic | gzip | 1 | 1572864 | 453332 | 0.28822 | 59.92 | 111.95 | 12.3 | 12.3 |
| synthetic | gzip | 9 | 1572864 | 440539 | 0.28009 | 41.95 | 130.43 | 12.3 | 12.3 |
| synthetic | zstd | 1 | 1572864 | 432671 | 0.27508 | 125.13 | 143.65 | 12.3 | 12.3 |
| synthetic | zstd | 9 | 1572864 | 434857 | 0.27647 | 47.66 | 147.98 | 12.8 | 12.3 |
| synthetic | brotli | 1 | 1572864 | 435019 | 0.27658 | 168.47 | 173.26 | 12.3 | 12.3 |
| synthetic | brotli | 9 | 1572864 | 435649 | 0.27698 | 38.78 | 157.87 | 34.8 | 12.3 |
| synthetic | lz4 | 1 | 1572864 | 472959 | 0.30070 | 189.59 | 185.98 | 12.3 | 12.3 |
| synthetic | lz4 | 9 | 1572864 | 453782 | 0.28851 | 79.27 | 183.90 | 12.3 | 12.3 |
| synthetic | xz | 0 | 1572864 | 436712 | 0.27765 | 17.95 | 140.57 | 12.3 | 12.3 |
| synthetic | xz | 6 | 1572864 | 427780 | 0.27198 | 11.14 | 142.97 | 20.8 | 12.3 |
| synthetic | bzip2 | 1 | 1572864 | 444655 | 0.28270 | 6.43 | 43.22 | 12.3 | 12.3 |
| synthetic | bzip2 | 9 | 1572864 | 431854 | 0.27457 | 4.82 | 28.56 | 12.3 | 12.3 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| silesia | 1.2751 | 9926908 | zstd 9 | 0.6926 | 9050527 |
| synthetic | 0.0500 | 442247 | zstd 1 | 0.0120 | 432671 |
