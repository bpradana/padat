# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| benchNRGBA-gradient.png | 100.09% | 14.3/30.4 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.02%, 38.9/49.1 MiB/s | No | No |
| benchRGB-interlace.png | 100.02% | 7.5/27.7 | 8.7/8.7 MiB | brotli 6-128KiB at 100.01%, 23.6/33.8 MiB/s | No | No |
| entity.go | 14.75% | 17.7/49.4 | 8.2/8.2 MiB | klauspost fastest-1MiB at 14.66%, 50.7/83.6 MiB/s | No | No |
| gcc-amd64-linux-exec | 36.60% | 2.0/4.6 | 8.7/8.7 MiB | klauspost fastest-1MiB at 32.49%, 6.2/6.6 MiB/s | No | No |
| rewriteAMD64.go | 6.42% | 55.2/215.2 | 8.2/4.7 MiB | zstd 3-1MiB at 6.29%, 188.7/256.5 MiB/s | No | Yes |
| zip_sums.csv | 58.75% | 13.6/92.0 | 9.9/7.6 MiB | zstd 6-1MiB-serial at 58.62%, 47.3/127.7 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 28.75% | 21.8/86.7 | 9.9/8.7 | No | No |
| zstd | 8-512KiB-serial | 27.62% | 51.0/104.1 | 8.7/8.7 | Yes | Yes |
| zstd | 6-1MiB-serial | 27.81% | 54.8/102.7 | 8.7/8.7 | Yes | Yes |
| zstd | 8-1MiB-serial | 27.56% | 49.5/100.0 | 8.7/8.7 | Yes | Yes |
| zstd | 3-1MiB | 28.76% | 71.3/102.5 | 8.7/8.7 | Yes | Yes |
| zstd | 6-1MiB | 27.81% | 53.4/100.2 | 8.7/8.7 | No | No |
| zstd | 8-1MiB | 27.56% | 47.9/102.6 | 8.7/8.7 | Yes | Yes |
| klauspost | fastest-1MiB | 29.27% | 86.6/138.8 | 8.7/8.7 | Yes | Yes |
| klauspost | default-1MiB | 28.86% | 59.5/140.9 | 8.7/8.7 | Yes | Yes |
| klauspost | better-1MiB | 28.18% | 36.8/148.0 | 8.7/8.7 | Yes | Yes |
| lz4 | 3 | 34.57% | 64.5/125.6 | 8.7/8.7 | No | No |
| gzip | 6 | 29.11% | 37.9/94.9 | 8.7/8.7 | No | No |
| brotli | 6-128KiB | 27.61% | 36.5/115.4 | 8.7/8.7 | Yes | Yes |
| xz | 2-16MiB | 27.64% | 15.7/65.7 | 8.7/8.7 | No | No |
| zstd | 6-512KiB-serial | 27.87% | 54.8/100.1 | 8.7/8.7 | Yes | Yes |
