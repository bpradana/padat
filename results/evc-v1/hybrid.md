# Benchmark results

1 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | hybrid | greedy | 2810784 | 1273702 | 0.45315 | 10.89 | 48.48 | 8.8 | 8.8 |
| canterbury | hybrid | beam | 2810784 | 1264493 | 0.44987 | 10.44 | 48.53 | 8.9 | 8.8 |
| canterbury | hybrid | evolution | 2810784 | 1272481 | 0.45271 | 7.65 | 51.95 | 10.4 | 8.8 |
| real-world | hybrid | greedy | 266647 | 174681 | 0.65510 | 10.17 | 28.01 | 8.8 | 8.8 |
| real-world | hybrid | beam | 266647 | 174492 | 0.65439 | 10.10 | 23.94 | 8.8 | 8.8 |
| real-world | hybrid | evolution | 266647 | 174681 | 0.65510 | 4.42 | 23.65 | 8.8 | 8.8 |
| silesia | hybrid | greedy | 211938580 | 129009626 | 0.60871 | 9.56 | 63.75 | 9.0 | 8.8 |
| silesia | hybrid | beam | 211938580 | 128718026 | 0.60734 | 8.75 | 64.73 | 9.8 | 8.8 |
| silesia | hybrid | evolution | 211938580 | 128934409 | 0.60836 | 6.55 | 68.27 | 11.8 | 8.8 |
| synthetic | hybrid | greedy | 6143921 | 2839629 | 0.46219 | 17.08 | 74.87 | 8.8 | 8.8 |
| synthetic | hybrid | beam | 6143921 | 2838877 | 0.46206 | 16.34 | 66.68 | 8.8 | 8.8 |
| synthetic | hybrid | evolution | 6143921 | 2839518 | 0.46217 | 11.50 | 76.04 | 9.1 | 8.8 |
