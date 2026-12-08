# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| dickens | 34.23% | 31.4/205.7 | 11.7/8.4 MiB | — | Yes | Yes |
| mozilla | 35.46% | 37.2/248.4 | 13.3/6.4 MiB | zstd 6-1MiB-serial at 34.93%, 77.8/560.3 MiB/s | No | No |
| mr | 32.26% | 32.2/218.7 | 11.8/8.4 MiB | xz 2-16MiB at 30.47%, 10.9/82.8 MiB/s | Yes | Yes |
| nci | 8.74% | 86.0/466.9 | 8.9/8.2 MiB | klauspost default-1MiB at 8.71%, 328.8/803.3 MiB/s | No | No |
| ooffice | 49.49% | 28.0/165.2 | 11.6/8.4 MiB | zstd 6-1MiB at 49.44%, 61.4/457.7 MiB/s | No | No |
| osdb | 34.18% | 37.7/268.7 | 10.2/8.4 MiB | zstd 6-1MiB-serial at 34.13%, 77.6/676.6 MiB/s | No | No |
| reymont | 27.42% | 38.7/234.9 | 11.2/8.4 MiB | klauspost better-1MiB at 27.22%, 92.5/501.4 MiB/s | No | No |
| samba | 22.55% | 50.2/323.2 | 12.6/8.2 MiB | klauspost better-1MiB at 22.54%, 128.5/704.8 MiB/s | No | No |
| sao | 73.79% | 21.6/186.9 | 11.7/8.4 MiB | brotli 6-128KiB at 72.04%, 18.4/182.9 MiB/s | Yes | Yes |
| webster | 27.16% | 36.1/231.2 | 11.8/7.6 MiB | zstd 6-1MiB at 27.16%, 62.9/649.8 MiB/s | No | Yes |
| x-ray | 50.70% | 21.8/189.4 | 12.8/8.4 MiB | — | Yes | Yes |
| xml | 11.50% | 59.8/236.1 | 11.1/8.4 MiB | klauspost better-1MiB at 10.80%, 159.9/616.2 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 29.49% | 38.9/255.8 | 13.3/8.4 | Yes | Yes |
| zstd | 6-1MiB-serial | 29.96% | 73.7/619.1 | 8.4/8.4 | Yes | Yes |
| zstd | 8-1MiB-serial | 29.57% | 54.7/647.1 | 8.4/8.4 | No | Yes |
| zstd | 3-1MiB | 31.17% | 155.2/603.9 | 24.1/8.4 | Yes | Yes |
| zstd | 6-1MiB | 29.92% | 73.5/644.8 | 24.6/8.4 | Yes | Yes |
| zstd | 8-1MiB | 29.52% | 55.0/648.2 | 24.6/8.4 | Yes | Yes |
| klauspost | fastest-1MiB | 34.85% | 206.7/480.3 | 8.4/8.4 | Yes | Yes |
| klauspost | default-1MiB | 32.06% | 145.7/425.8 | 8.4/8.4 | No | Yes |
| klauspost | better-1MiB | 31.01% | 91.0/558.6 | 10.9/8.4 | Yes | Yes |
| lz4 | 3 | 38.42% | 86.4/739.4 | 14.2/30.6 | Yes | Yes |
| gzip | 6 | 32.19% | 25.1/153.9 | 8.4/8.4 | No | No |
| brotli | 6-128KiB | 29.37% | 36.9/285.4 | 8.4/8.4 | Yes | Yes |
| xz | 2-16MiB | 26.95% | 11.9/97.0 | 9.4/8.4 | Yes | Yes |
| zstd | 6-512KiB-serial | 30.66% | 73.3/574.8 | 8.4/8.4 | No | No |
| zstd | 8-512KiB-serial | 30.32% | 57.2/611.4 | 8.4/8.4 | No | No |
