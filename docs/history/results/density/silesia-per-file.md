# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| dickens | 34.16% | 23.4/168.4 | 12.9/9.1 MiB | — | Yes | Yes |
| mozilla | 34.70% | 30.5/148.9 | 16.4/7.4 MiB | zstd 8-1MiB at 34.44%, 51.4/539.1 MiB/s | No | No |
| mr | 32.18% | 25.3/176.9 | 12.6/9.1 MiB | xz 2-16MiB at 30.47%, 8.7/57.6 MiB/s | Yes | Yes |
| nci | 8.51% | 68.7/392.0 | 9.7/9.0 MiB | klauspost better-1MiB at 7.86%, 173.4/731.4 MiB/s | No | No |
| ooffice | 48.11% | 21.3/140.0 | 13.0/9.2 MiB | brotli 6-128KiB at 47.33%, 19.1/149.9 MiB/s | Yes | Yes |
| osdb | 33.59% | 29.0/175.3 | 11.4/9.1 MiB | brotli 6-128KiB at 32.80%, 26.3/251.4 MiB/s | Yes | Yes |
| reymont | 27.13% | 28.6/195.7 | 12.2/9.2 MiB | zstd 8-512KiB-serial at 26.94%, 34.0/513.4 MiB/s | No | No |
| samba | 22.08% | 33.2/199.4 | 15.0/9.1 MiB | zstd 6-1MiB-serial at 22.01%, 78.5/720.1 MiB/s | No | No |
| sao | 72.57% | 17.2/107.7 | 13.0/9.1 MiB | brotli 6-128KiB at 72.04%, 15.2/162.9 MiB/s | Yes | Yes |
| webster | 27.03% | 28.5/171.7 | 12.6/8.1 MiB | zstd 8-1MiB at 26.59%, 38.7/571.3 MiB/s | No | Yes |
| x-ray | 50.70% | 17.0/165.4 | 14.1/9.1 MiB | — | Yes | Yes |
| xml | 11.41% | 55.5/283.1 | 12.0/9.2 MiB | klauspost better-1MiB at 10.80%, 120.7/508.3 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 29.07% | 30.3/181.3 | 16.4/9.2 | Yes | Yes |
| zstd | 6-1MiB-serial | 29.96% | 63.7/553.7 | 9.2/9.2 | Yes | Yes |
| zstd | 8-1MiB-serial | 29.57% | 47.2/558.1 | 9.2/9.2 | Yes | Yes |
| zstd | 3-1MiB | 31.17% | 126.7/505.7 | 25.5/9.2 | Yes | Yes |
| zstd | 6-1MiB | 29.92% | 60.7/518.5 | 24.2/9.2 | Yes | Yes |
| zstd | 8-1MiB | 29.52% | 45.4/540.0 | 24.6/9.2 | Yes | Yes |
| klauspost | fastest-1MiB | 34.85% | 173.2/356.9 | 9.2/9.2 | Yes | Yes |
| klauspost | default-1MiB | 32.06% | 116.7/286.3 | 9.2/9.2 | No | Yes |
| klauspost | better-1MiB | 31.01% | 76.4/421.3 | 11.0/9.2 | Yes | Yes |
| lz4 | 3 | 38.42% | 75.7/477.7 | 14.3/30.6 | No | Yes |
| gzip | 6 | 32.19% | 21.5/132.1 | 9.2/9.2 | No | No |
| brotli | 6-128KiB | 29.37% | 30.0/222.0 | 9.2/9.2 | Yes | Yes |
| xz | 2-16MiB | 26.95% | 9.6/79.6 | 9.4/9.2 | Yes | Yes |
| zstd | 6-512KiB-serial | 30.66% | 65.3/442.3 | 9.2/9.2 | Yes | Yes |
| zstd | 8-512KiB-serial | 30.32% | 49.2/550.6 | 9.2/9.2 | No | No |
