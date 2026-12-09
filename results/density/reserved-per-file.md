# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| binary/gcc-riscv64-linux-exec | 29.38% | 1.4/2.5 | 9.0/9.0 MiB | gzip 6 at 25.13%, 4.4/4.7 MiB/s | No | No |
| binary/video-005.gray.png | 100.05% | 2.2/4.9 | 9.0/9.0 MiB | gzip 6 at 99.93%, 8.8/9.2 MiB/s | No | No |
| scientific/measurements.f32 | 29.74% | 8.6/92.0 | 12.9/9.0 MiB | xz 2-16MiB at 27.96%, 9.9/45.7 MiB/s | Yes | Yes |
| scientific/sensor-plane.u16 | 27.01% | 14.6/94.5 | 12.6/5.7 MiB | — | Yes | Yes |
| source/exec.go | 30.58% | 2.4/6.8 | 9.0/9.0 MiB | zstd 6-512KiB-serial at 29.35%, 12.8/15.3 MiB/s | No | No |
| source/file.go | 23.01% | 6.7/18.4 | 9.0/9.0 MiB | gzip 6 at 21.82%, 18.6/30.2 MiB/s | No | No |
| source/rewriteARM64.go | 7.00% | 42.4/156.9 | 8.9/8.9 MiB | zstd 6-1MiB-serial at 5.93%, 88.4/223.3 MiB/s | No | No |
| structured/dispatch.ndjson | 14.87% | 31.9/150.2 | 10.7/8.1 MiB | zstd 6-1MiB-serial at 13.94%, 68.4/194.2 MiB/s | No | Yes |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 19.95% | 15.2/77.8 | 12.9/9.0 | Yes | Yes |
| zstd | 6-1MiB | 29.75% | 45.4/128.4 | 9.0/9.0 | Yes | Yes |
| zstd | 8-1MiB | 29.45% | 38.8/116.7 | 9.0/9.0 | Yes | Yes |
| klauspost | fastest-1MiB | 35.32% | 73.7/126.3 | 9.0/9.0 | Yes | Yes |
| klauspost | default-1MiB | 34.27% | 51.5/118.4 | 9.0/9.0 | No | No |
| klauspost | better-1MiB | 33.15% | 30.9/118.8 | 9.6/9.0 | No | No |
| lz4 | 3 | 40.74% | 55.3/157.9 | 9.0/9.0 | Yes | Yes |
| gzip | 6 | 28.72% | 19.7/87.6 | 9.0/9.0 | No | No |
| brotli | 6-128KiB | 24.23% | 23.7/114.8 | 9.0/9.0 | Yes | Yes |
| xz | 2-16MiB | 21.12% | 11.4/58.9 | 9.0/9.0 | No | Yes |
| zstd | 6-512KiB-serial | 30.64% | 45.7/107.7 | 9.0/9.0 | No | No |
| zstd | 8-512KiB-serial | 30.38% | 39.9/116.3 | 9.0/9.0 | No | No |
| zstd | 6-1MiB-serial | 29.76% | 47.3/122.6 | 9.0/9.0 | Yes | Yes |
| zstd | 8-1MiB-serial | 29.49% | 40.3/113.5 | 9.0/9.0 | Yes | Yes |
| zstd | 3-1MiB | 30.86% | 68.8/120.1 | 9.0/9.0 | Yes | Yes |
