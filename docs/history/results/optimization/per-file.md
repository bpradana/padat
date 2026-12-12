# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| dickens | 34.48% | 25.1/182.3 | 15.8/10.2 MiB | zstd 8-1MiB at 34.38%, 35.6/518.1 MiB/s | No | No |
| mozilla | 35.95% | 32.5/227.3 | 16.9/7.8 MiB | zstd 3-1MiB at 35.72%, 145.4/536.1 MiB/s | No | No |
| mr | 32.02% | 41.6/209.9 | 15.7/10.2 MiB | xz 2-16MiB at 30.47%, 9.8/75.8 MiB/s | Yes | Yes |
| nci | 8.45% | 77.6/411.5 | 12.2/9.4 MiB | klauspost better-1MiB at 7.86%, 208.3/362.5 MiB/s | No | No |
| ooffice | 49.53% | 22.6/160.2 | 15.5/10.2 MiB | zstd 6-1MiB at 49.44%, 54.4/394.7 MiB/s | No | No |
| osdb | 34.24% | 31.0/191.0 | 13.3/10.2 MiB | zstd 6-512KiB-serial at 34.14%, 70.0/521.2 MiB/s | No | No |
| reymont | 27.82% | 36.1/196.3 | 15.3/10.2 MiB | klauspost better-1MiB at 27.22%, 81.4/466.3 MiB/s | No | No |
| samba | 22.88% | 45.3/231.8 | 16.8/9.5 MiB | klauspost better-1MiB at 22.54%, 115.4/668.8 MiB/s | No | No |
| sao | 73.70% | 17.0/175.4 | 15.8/10.2 MiB | brotli 6-128KiB at 72.04%, 16.8/168.5 MiB/s | Yes | Yes |
| webster | 27.09% | 37.4/189.5 | 14.9/9.4 MiB | zstd 8-1MiB at 26.59%, 43.9/618.2 MiB/s | No | No |
| x-ray | 50.89% | 47.5/235.9 | 12.0/10.2 MiB | — | Yes | Yes |
| xml | 11.53% | 66.4/322.9 | 14.3/10.2 MiB | klauspost better-1MiB at 10.80%, 142.7/684.0 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 29.61% | 37.1/225.2 | 16.9/10.2 | No | No |
| zstd | 8-1MiB | 29.52% | 51.7/606.6 | 24.6/10.2 | Yes | Yes |
| klauspost | fastest-1MiB | 34.85% | 189.9/420.3 | 10.2/10.2 | Yes | Yes |
| klauspost | default-1MiB | 32.06% | 135.3/343.1 | 10.2/10.2 | Yes | Yes |
| klauspost | better-1MiB | 31.01% | 85.9/462.8 | 10.9/10.2 | Yes | Yes |
| lz4 | 3 | 38.42% | 80.0/556.5 | 14.3/30.6 | Yes | Yes |
| gzip | 6 | 32.19% | 23.4/145.2 | 10.2/10.2 | No | No |
| brotli | 6-128KiB | 29.37% | 32.6/280.3 | 10.2/10.2 | Yes | Yes |
| xz | 2-16MiB | 26.95% | 10.8/88.9 | 10.2/10.2 | Yes | Yes |
| zstd | 3-1MiB | 31.17% | 135.3/479.4 | 24.0/10.2 | Yes | Yes |
| zstd | 6-1MiB | 29.92% | 64.7/577.6 | 23.5/10.2 | Yes | Yes |
| zstd | 8-1MiB-serial | 29.57% | 50.3/604.8 | 9.7/9.7 | No | Yes |
| zstd | 6-512KiB-serial | 30.66% | 68.8/546.3 | 9.7/9.7 | Yes | Yes |
| zstd | 8-512KiB-serial | 30.32% | 48.9/588.2 | 9.7/9.7 | No | No |
| zstd | 6-1MiB-serial | 29.96% | 67.0/594.4 | 9.7/9.7 | Yes | Yes |
