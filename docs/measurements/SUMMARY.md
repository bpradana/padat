# Paired benchmark results

## Silesia

| Configuration | Stored bytes | Stored % | Encode MiB/s | Decode MiB/s | Encode / decode peak RSS |
|---|---:|---:|---:|---:|---:|
| Go balanced, 1 worker | 61,610,729 | 29.07% | 35.72 | 177.09 | 15.12 / 6.80 MiB |
| Rust balanced, 1 worker | 85,691,439 | 40.43% | 81.56 | 160.33 | 5.36 / 3.58 MiB |
| Rust high, 1 worker | 78,486,973 | 37.03% | 56.95 | 157.72 | 5.87 / 3.70 MiB |
| Rust balanced, 4 workers | 85,691,439 | 40.43% | 120.60 | 235.29 | 12.96 / 7.57 MiB |

## Held-out

| Configuration | Stored bytes | Stored % | Encode MiB/s | Decode MiB/s | Encode / decode peak RSS |
|---|---:|---:|---:|---:|---:|
| Go balanced, 1 worker | 6,129,554 | 23.53% | 32.05 | 134.44 | 12.12 / 5.30 MiB |
| Rust balanced, 1 worker | 8,738,516 | 33.55% | 65.76 | 111.62 | 4.71 / 3.05 MiB |
| Rust high, 1 worker | 8,073,034 | 30.99% | 51.19 | 118.98 | 5.02 / 2.95 MiB |
| Rust balanced, 4 workers | 8,738,516 | 33.55% | 64.03 | 107.50 | 10.20 / 5.83 MiB |

## Exact word-sequence fixtures

| Configuration | Stored bytes | Stored % | Encode MiB/s | Decode MiB/s | Encode / decode peak RSS |
|---|---:|---:|---:|---:|---:|
| Go balanced, 1 worker | 3,542 | 0.02% | 546.16 | 587.97 | 4.87 / 7.93 MiB |
| Rust balanced, 1 worker | 936 | 0.01% | 805.23 | 569.36 | 2.57 / 2.57 MiB |
| Rust high, 1 worker | 936 | 0.01% | 830.01 | 605.22 | 2.57 / 2.57 MiB |
| Rust balanced, 4 workers | 936 | 0.01% | 701.73 | 550.47 | 3.97 / 4.02 MiB |

Each row uses five trials per file. Digest and external byte checks passed every trial. Rust balanced produced byte-identical archives with one and four workers for all 56 files. The measured corpus gains do not reach 100×. [Raw trials](paired.jsonl)
