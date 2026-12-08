# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | evc | fast | 152089 | 87842 | 0.57757 | 6.94 | 39.58 | 6.9 | 3.6 |
| ungrouped | evc | balanced | 152089 | 87842 | 0.57757 | 4.61 | 40.79 | 8.1 | 4.5 |
| ungrouped | evc | high | 152089 | 87842 | 0.57757 | 2.06 | 45.57 | 10.2 | 5.2 |
| ungrouped | evc | extreme | 152089 | 87842 | 0.57757 | 0.47 | 44.29 | 10.2 | 6.0 |
| ungrouped | gzip | 1 | 152089 | 65132 | 0.42825 | 37.30 | 57.90 | 6.7 | 6.7 |
| ungrouped | gzip | 9 | 152089 | 54179 | 0.35623 | 9.57 | 56.87 | 7.1 | 7.1 |
| ungrouped | zstd | 1 | 152089 | 61073 | 0.40156 | 41.42 | 46.13 | 7.2 | 7.2 |
| ungrouped | zstd | 9 | 152089 | 52297 | 0.34386 | 13.83 | 64.35 | 11.9 | 7.2 |
| ungrouped | brotli | 1 | 152089 | 60292 | 0.39643 | 56.18 | 71.86 | 7.2 | 7.2 |
| ungrouped | brotli | 9 | 152089 | 51054 | 0.33569 | 6.33 | 72.94 | 31.0 | 7.2 |
| ungrouped | lz4 | 1 | 152089 | 88718 | 0.58333 | 76.22 | 67.44 | 7.2 | 7.2 |
| ungrouped | lz4 | 9 | 152089 | 63692 | 0.41878 | 17.46 | 83.60 | 7.2 | 7.2 |
| ungrouped | xz | 0 | 152089 | 59376 | 0.39040 | 12.80 | 37.29 | 7.2 | 7.2 |
| ungrouped | xz | 6 | 152089 | 48492 | 0.31884 | 2.53 | 43.57 | 17.1 | 7.2 |
| ungrouped | bzip2 | 1 | 152089 | 45995 | 0.30242 | 11.27 | 25.58 | 7.4 | 7.4 |
| ungrouped | bzip2 | 9 | 152089 | 43202 | 0.28406 | 9.24 | 22.48 | 7.9 | 7.9 |
| ungrouped | ablation | A | 152089 | 152164 | 1.00049 | 58.57 | 66.53 | 8.2 | 8.2 |
| ungrouped | ablation | B | 152089 | 87842 | 0.57757 | 43.27 | 43.45 | 8.2 | 8.2 |
| ungrouped | ablation | C | 152089 | 133174 | 0.87563 | 30.82 | 50.84 | 8.2 | 8.2 |
| ungrouped | ablation | D | 152089 | 133174 | 0.87563 | 13.25 | 59.37 | 8.2 | 8.2 |
| ungrouped | ablation | E | 152089 | 133174 | 0.87563 | 6.49 | 54.36 | 8.2 | 8.2 |
| ungrouped | ablation | F | 152089 | 87842 | 0.57757 | 6.01 | 49.06 | 8.4 | 8.4 |
| ungrouped | ablation | beam | 152089 | 133174 | 0.87563 | 13.42 | 70.04 | 8.4 | 8.4 |
| ungrouped | entropy | huffman | 152089 | 87842 | 0.57757 | 60.60 | 45.45 | 8.4 | 8.4 |
| ungrouped | entropy | arithmetic | 152089 | 87316 | 0.57411 | 13.79 | 8.34 | 8.4 | 8.4 |
| ungrouped | entropy | ans | 152089 | 87316 | 0.57411 | 35.41 | 42.41 | 8.4 | 8.4 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate EVC balanced encoding time.

| Group | EVC seconds | EVC bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 0.0315 | 87842 | bzip2 9 | 0.0157 | 43202 |
