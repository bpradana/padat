# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | hybrid | greedy | 2810784 | 1273702 | 0.45315 | 11.79 | 56.97 | 9.1 | 9.1 |
| canterbury | hybrid | beam | 2810784 | 1264493 | 0.44987 | 11.47 | 60.57 | 9.1 | 9.1 |
| canterbury | hybrid | evolution | 2810784 | 1272481 | 0.45271 | 7.95 | 59.43 | 10.3 | 9.1 |
| real-world | hybrid | greedy | 266647 | 174681 | 0.65510 | 9.98 | 32.41 | 9.1 | 9.1 |
| real-world | hybrid | beam | 266647 | 174492 | 0.65439 | 9.06 | 23.54 | 9.1 | 9.1 |
| real-world | hybrid | evolution | 266647 | 174681 | 0.65510 | 6.75 | 31.84 | 9.1 | 9.1 |
| silesia | hybrid | greedy | 211938580 | 129009626 | 0.60871 | 15.95 | 92.20 | 9.5 | 9.4 |
| silesia | hybrid | beam | 211938580 | 128718026 | 0.60734 | 15.00 | 94.98 | 9.9 | 9.1 |
| silesia | hybrid | evolution | 211938580 | 128934409 | 0.60836 | 9.13 | 90.34 | 12.1 | 9.1 |
| synthetic | hybrid | greedy | 6143921 | 2839629 | 0.46219 | 17.23 | 81.36 | 9.1 | 9.1 |
| synthetic | hybrid | beam | 6143921 | 2838877 | 0.46206 | 17.08 | 83.00 | 9.1 | 9.1 |
| synthetic | hybrid | evolution | 6143921 | 2839518 | 0.46217 | 12.82 | 80.27 | 9.4 | 9.1 |
