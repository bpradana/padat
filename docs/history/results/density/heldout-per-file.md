# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| canterbury/alice29.txt | 34.99% | 10.1/49.7 | 10.1/9.2 MiB | zstd 8-1MiB at 34.52%, 22.6/65.6 MiB/s | No | No |
| canterbury/asyoulik.txt | 38.27% | 8.4/33.2 | 9.5/9.2 MiB | zstd 8-512KiB-serial at 38.22%, 24.7/56.3 MiB/s | No | No |
| canterbury/cp.html | 34.64% | 4.4/10.4 | 9.2/9.2 MiB | gzip 6 at 32.48%, 12.5/15.6 MiB/s | No | No |
| canterbury/fields.c | 31.78% | 2.2/4.7 | 9.2/9.2 MiB | gzip 6 at 28.11%, 5.1/7.1 MiB/s | No | No |
| canterbury/grammar.lsp | 38.99% | 0.7/1.7 | 9.2/9.2 MiB | gzip 6 at 33.16%, 2.4/2.9 MiB/s | No | No |
| canterbury/kennedy.xls | 11.00% | 28.0/150.9 | 11.6/9.0 MiB | zstd 3-1MiB at 10.82%, 151.6/243.2 MiB/s | No | No |
| canterbury/lcet10.txt | 31.38% | 15.4/83.5 | 12.0/9.0 MiB | zstd 8-1MiB at 30.98%, 28.5/130.3 MiB/s | No | No |
| canterbury/plrabn12.txt | 37.84% | 14.6/84.9 | 12.2/9.0 MiB | — | Yes | Yes |
| canterbury/ptt5 | 10.81% | 25.8/126.3 | 9.2/9.0 MiB | zstd 3-1MiB at 10.61%, 106.7/169.0 MiB/s | No | No |
| canterbury/sum | 34.41% | 3.7/13.1 | 9.2/9.2 MiB | zstd 6-1MiB-serial at 33.77%, 14.0/19.7 MiB/s | No | No |
| canterbury/xargs.1 | 46.89% | 0.8/2.0 | 9.2/9.2 MiB | gzip 6 at 41.35%, 3.0/3.1 MiB/s | No | No |
| independent/rfc9110.txt | 25.99% | 21.3/91.6 | 11.2/9.0 MiB | zstd 6-1MiB at 25.91%, 43.3/141.8 MiB/s | No | No |
| independent/sqlite-shell.c | 23.99% | 22.7/161.3 | 11.7/9.0 MiB | zstd 6-1MiB-serial at 23.77%, 56.3/253.4 MiB/s | No | No |
| independent/sqlite3.c | 23.67% | 30.5/192.1 | 11.9/6.2 MiB | zstd 6-1MiB-serial at 23.63%, 58.6/324.1 MiB/s | No | Yes |
| independent/time-machine.txt | 36.70% | 11.5/46.3 | 10.9/9.2 MiB | zstd 8-1MiB at 36.42%, 26.7/85.7 MiB/s | No | No |
| real-world/go-fmt-print.go | 29.86% | 5.2/11.5 | 9.2/9.2 MiB | gzip 6 at 28.08%, 11.7/18.2 MiB/s | No | No |
| real-world/go-http-server.go | 30.95% | 11.2/44.0 | 9.2/9.2 MiB | zstd 6-1MiB-serial at 30.65%, 28.5/52.2 MiB/s | No | No |
| real-world/gzip-linux-amd64 | 51.13% | 7.9/34.4 | 9.2/9.2 MiB | zstd 6-1MiB-serial at 51.12%, 26.1/45.1 MiB/s | No | No |
| synthetic/applications.log | 15.34% | 20.1/78.8 | 9.6/9.1 MiB | klauspost fastest-1MiB at 14.90%, 90.8/128.3 MiB/s | No | No |
| synthetic/archive.zip | 100.03% | 6.6/24.5 | 9.2/9.2 MiB | klauspost fastest-1MiB at 100.03%, 33.1/35.4 MiB/s | No | No |
| synthetic/audio.wav | 47.97% | 12.9/55.9 | 9.2/9.2 MiB | xz 2-16MiB at 47.39%, 10.4/35.2 MiB/s | Yes | Yes |
| synthetic/crypto-random.bin | 100.02% | 51.7/110.6 | 9.0/9.0 MiB | klauspost fastest-1MiB at 100.01%, 164.5/229.5 MiB/s | No | No |
| synthetic/data.json | 14.44% | 23.3/97.2 | 9.6/9.1 MiB | klauspost fastest-1MiB at 14.08%, 86.4/144.9 MiB/s | No | No |
| synthetic/dump.sql | 13.80% | 21.1/74.4 | 9.2/9.2 MiB | zstd 6-1MiB-serial at 13.05%, 53.9/99.7 MiB/s | No | No |
| synthetic/encrypted.bin | 100.02% | 54.1/126.3 | 9.0/9.0 MiB | klauspost fastest-1MiB at 100.01%, 184.4/236.9 MiB/s | No | No |
| synthetic/image.jpg | 55.70% | 1.4/3.5 | 9.2/9.2 MiB | gzip 6 at 51.04%, 4.6/6.2 MiB/s | No | No |
| synthetic/image.png | 40.80% | 0.3/0.7 | 9.2/9.2 MiB | gzip 6 at 35.94%, 1.0/1.1 MiB/s | No | No |
| synthetic/low-alphabet.bin | 29.18% | 14.5/80.4 | 11.7/9.0 MiB | — | Yes | Yes |
| synthetic/mixed.bin | 10.92% | 27.6/97.7 | 9.1/9.0 MiB | klauspost fastest-1MiB at 9.90%, 113.6/181.9 MiB/s | No | No |
| synthetic/pixels.rgba | 6.37% | 22.3/101.9 | 10.6/9.0 MiB | xz 2-16MiB at 6.00%, 29.6/96.3 MiB/s | Yes | Yes |
| synthetic/pseudorandom.bin | 100.02% | 50.6/142.8 | 9.0/9.0 MiB | klauspost fastest-1MiB at 100.01%, 174.7/230.9 MiB/s | No | No |
| synthetic/repeated.bin | 0.02% | 125.1/98.8 | 9.0/9.0 MiB | klauspost default-1MiB at 0.01%, 230.7/204.7 MiB/s | No | No |
| synthetic/sequence.bin | 0.02% | 112.2/130.7 | 9.0/9.0 MiB | — | Yes | Yes |
| synthetic/sparse.bin | 0.08% | 62.7/148.7 | 9.1/9.1 MiB | brotli 6-128KiB at 0.04%, 153.2/197.8 MiB/s | No | No |
| synthetic/strided.bin | 0.02% | 46.5/90.9 | 9.1/9.1 MiB | — | Yes | Yes |
| synthetic/structured.bin | 0.03% | 85.0/131.9 | 9.1/9.1 MiB | brotli 6-128KiB at 0.01%, 185.3/212.5 MiB/s | No | No |
| synthetic/table.csv | 32.03% | 8.8/22.9 | 9.2/9.2 MiB | xz 2-16MiB at 31.52%, 9.1/33.7 MiB/s | No | No |
| synthetic/text.txt | 2.06% | 58.7/98.7 | 9.1/9.1 MiB | gzip 6 at 1.49%, 96.7/126.9 MiB/s | No | No |
| synthetic/video.mp4 | 91.92% | 8.2/49.5 | 10.4/9.2 MiB | gzip 6 at 91.47%, 23.2/58.2 MiB/s | No | No |
| telemetry/float32.bin | 32.70% | 12.1/99.7 | 12.0/9.0 MiB | — | Yes | Yes |
| telemetry/series.csv | 25.76% | 22.9/138.3 | 12.5/9.0 MiB | zstd 8-512KiB-serial at 25.71%, 30.2/252.8 MiB/s | No | No |
| telemetry/telemetry.ndjson | 11.30% | 47.5/267.1 | 10.2/8.6 MiB | zstd 3-1MiB at 11.09%, 249.0/526.9 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 23.53% | 26.0/121.4 | 12.5/9.2 | No | No |
| klauspost | better-1MiB | 24.43% | 54.7/221.6 | 9.6/9.2 | Yes | Yes |
| lz4 | 3 | 32.13% | 72.2/220.0 | 10.9/12.5 | Yes | Yes |
| gzip | 6 | 25.87% | 22.8/107.7 | 9.2/9.2 | No | No |
| brotli | 6-128KiB | 23.01% | 34.3/185.2 | 9.2/9.2 | Yes | Yes |
| xz | 2-16MiB | 22.22% | 12.3/78.1 | 9.4/9.2 | Yes | Yes |
| zstd | 6-512KiB-serial | 24.02% | 57.6/171.6 | 9.2/9.2 | Yes | Yes |
| zstd | 8-512KiB-serial | 23.55% | 44.4/173.3 | 9.2/9.2 | Yes | Yes |
| zstd | 6-1MiB-serial | 23.75% | 56.8/175.1 | 9.2/9.2 | Yes | Yes |
| zstd | 8-1MiB-serial | 23.27% | 43.3/186.5 | 9.2/9.2 | Yes | Yes |
| zstd | 3-1MiB | 25.18% | 92.3/190.1 | 14.0/9.2 | Yes | Yes |
| zstd | 6-1MiB | 23.75% | 54.0/196.7 | 13.5/9.2 | Yes | Yes |
| zstd | 8-1MiB | 23.27% | 42.8/185.9 | 13.4/9.2 | No | No |
| klauspost | fastest-1MiB | 27.25% | 108.5/202.5 | 9.2/9.2 | Yes | Yes |
| klauspost | default-1MiB | 25.46% | 81.5/206.8 | 9.2/9.2 | Yes | Yes |
