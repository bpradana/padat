# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| dickens | 34.48% | 26.3/156.5 | 15.6/9.2 MiB | zstd 6 at 33.57%, 43.7/419.2 MiB/s | No | No |
| mozilla | 35.95% | 28.5/226.4 | 22.0/7.3 MiB | zstd 3 at 35.69%, 172.9/601.6 MiB/s | No | Yes |
| mr | 32.02% | 35.8/184.1 | 16.6/9.4 MiB | — | Yes | Yes |
| nci | 8.45% | 71.6/308.4 | 12.0/9.0 MiB | zstd 5 at 7.70%, 118.2/774.2 MiB/s | No | Yes |
| ooffice | 49.53% | 17.9/144.5 | 21.6/9.6 MiB | zstd 5 at 48.33%, 61.2/348.6 MiB/s | No | No |
| osdb | 34.24% | 31.5/212.0 | 13.1/9.2 MiB | zstd 5 at 34.02%, 70.2/468.8 MiB/s | No | Yes |
| reymont | 27.82% | 32.4/177.2 | 15.1/9.6 MiB | zstd 6-1MiB-window at 27.37%, 52.1/486.9 MiB/s | No | No |
| samba | 22.88% | 39.4/278.3 | 21.0/9.0 MiB | zstd 4 at 22.77%, 136.4/468.1 MiB/s | No | Yes |
| sao | 73.70% | 12.3/148.2 | 21.5/9.6 MiB | zstd 5 at 73.16%, 51.1/359.4 MiB/s | No | No |
| webster | 27.09% | 34.1/215.8 | 14.8/9.0 MiB | zstd 7 at 25.52%, 50.8/561.9 MiB/s | No | Yes |
| x-ray | 50.89% | 41.0/195.3 | 17.5/9.4 MiB | — | Yes | Yes |
| xml | 11.53% | 55.4/283.1 | 14.1/9.6 MiB | zstd 5 at 10.76%, 122.9/567.3 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 29.61% | 32.8/220.1 | 22.0/9.6 | No | Yes |
| zstd | 1 | 34.57% | 183.3/385.5 | 15.1/9.6 | Yes | Yes |
| zstd | 2 | 32.74% | 160.2/488.4 | 24.9/8.2 | Yes | Yes |
| zstd | 3 | 31.24% | 126.9/444.4 | 41.1/8.2 | Yes | Yes |
| zstd | 4 | 30.70% | 110.9/438.1 | 45.0/8.2 | Yes | Yes |
| zstd | 5 | 29.66% | 74.4/475.2 | 42.4/9.6 | Yes | Yes |
| zstd | 6 | 28.95% | 54.3/473.4 | 44.9/9.6 | Yes | Yes |
| zstd | 7 | 28.50% | 41.2/414.6 | 44.8/8.2 | Yes | Yes |
| zstd | 8 | 28.23% | 34.1/424.5 | 44.8/8.2 | Yes | Yes |
| zstd | 9 | 27.92% | 31.8/402.6 | 68.6/8.2 | Yes | Yes |
| zstd | 10 | 27.60% | 23.9/396.3 | 78.6/8.2 | Yes | Yes |
| zstd | 12 | 27.38% | 14.7/351.5 | 98.6/8.2 | Yes | Yes |
| zstd | 15 | 26.90% | 5.3/390.2 | 122.6/8.2 | Yes | Yes |
| zstd | 6-1MiB-window | 29.92% | 58.4/507.8 | 23.4/9.6 | Yes | Yes |
| zstd | 9-2MiB-window | 28.47% | 38.2/454.5 | 42.2/8.2 | Yes | Yes |
| zstd | 12-4MiB-window | 28.13% | 23.9/416.8 | 61.2/8.2 | Yes | Yes |
| zstd | 8-1MiB-window | 29.52% | 47.6/552.7 | 24.5/9.6 | No | No |
| zstd | 9-1MiB-window | 29.52% | 48.2/572.4 | 24.4/9.6 | Yes | Yes |
