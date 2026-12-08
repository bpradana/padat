# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| dickens | 34.23% | 32.2/201.3 | 11.8/8.2 MiB | — | Yes | Yes |
| mozilla | 35.45% | 31.3/256.1 | 13.3/6.6 MiB | zstd 6-1MiB at 34.71%, 73.3/620.6 MiB/s | No | No |
| mr | 32.26% | 29.1/209.0 | 11.9/8.3 MiB | xz 2-16MiB at 30.47%, 8.9/69.2 MiB/s | Yes | Yes |
| nci | 8.74% | 92.5/375.2 | 9.0/8.2 MiB | klauspost default-1MiB at 8.71%, 324.4/505.7 MiB/s | No | No |
| ooffice | 49.49% | 23.8/174.7 | 11.6/8.3 MiB | zstd 6-1MiB at 49.44%, 57.1/449.5 MiB/s | No | No |
| osdb | 34.18% | 27.0/217.9 | 10.3/8.2 MiB | zstd 6-1MiB-serial at 34.13%, 74.4/595.6 MiB/s | No | No |
| reymont | 27.42% | 38.1/215.3 | 11.3/8.3 MiB | klauspost better-1MiB at 27.22%, 88.1/462.7 MiB/s | No | No |
| samba | 22.55% | 46.2/314.2 | 12.8/8.2 MiB | klauspost better-1MiB at 22.54%, 127.1/668.0 MiB/s | No | No |
| sao | 73.79% | 17.1/193.2 | 11.8/8.3 MiB | brotli 6-128KiB at 72.04%, 18.2/155.3 MiB/s | Yes | Yes |
| webster | 27.16% | 38.4/182.5 | 11.8/7.6 MiB | zstd 6-1MiB at 27.16%, 60.6/631.5 MiB/s | No | Yes |
| x-ray | 50.70% | 16.3/233.4 | 12.9/8.3 MiB | — | Yes | Yes |
| xml | 11.50% | 55.7/268.9 | 11.1/8.3 MiB | klauspost better-1MiB at 10.80%, 152.2/604.0 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 29.49% | 35.0/238.2 | 13.3/8.3 | No | No |
| zstd | 6-1MiB-serial | 29.96% | 69.4/625.5 | 8.3/8.3 | Yes | Yes |
| zstd | 8-1MiB-serial | 29.57% | 53.3/623.1 | 8.3/8.3 | No | Yes |
| zstd | 3-1MiB | 31.17% | 146.1/571.9 | 23.8/8.3 | Yes | Yes |
| zstd | 6-1MiB | 29.92% | 71.9/621.0 | 25.0/8.3 | Yes | Yes |
| zstd | 8-1MiB | 29.52% | 55.6/638.4 | 23.4/8.3 | Yes | Yes |
| klauspost | fastest-1MiB | 34.85% | 205.1/445.2 | 8.3/8.3 | Yes | Yes |
| klauspost | default-1MiB | 32.06% | 144.7/402.7 | 8.3/8.3 | No | Yes |
| klauspost | better-1MiB | 31.01% | 91.4/507.3 | 10.9/8.3 | Yes | Yes |
| lz4 | 3 | 38.42% | 84.7/690.2 | 14.3/30.6 | Yes | Yes |
| gzip | 6 | 32.19% | 24.8/151.7 | 8.3/8.3 | No | No |
| brotli | 6-128KiB | 29.37% | 35.3/288.6 | 8.3/8.3 | Yes | Yes |
| xz | 2-16MiB | 26.95% | 11.2/92.7 | 9.4/8.3 | Yes | Yes |
| zstd | 6-512KiB-serial | 30.66% | 72.5/468.4 | 8.3/8.3 | Yes | Yes |
| zstd | 8-512KiB-serial | 30.32% | 53.8/604.2 | 8.3/8.3 | No | No |
