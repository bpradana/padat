# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| canterbury/alice29.txt | 35.50% | 10.5/53.1 | 10.6/10.6 MiB | zstd 8-1MiB at 34.52%, 24.3/67.3 MiB/s | No | No |
| canterbury/asyoulik.txt | 38.86% | 11.4/41.0 | 10.6/10.6 MiB | brotli 6-128KiB at 37.61%, 17.5/59.6 MiB/s | No | No |
| canterbury/cp.html | 35.30% | 5.6/11.1 | 10.6/10.6 MiB | gzip 6 at 32.48%, 12.0/14.3 MiB/s | No | No |
| canterbury/fields.c | 33.02% | 2.5/4.1 | 10.6/10.6 MiB | gzip 6 at 28.11%, 6.9/7.7 MiB/s | No | No |
| canterbury/grammar.lsp | 40.15% | 0.9/1.7 | 10.7/10.7 MiB | gzip 6 at 33.16%, 2.9/3.3 MiB/s | No | No |
| canterbury/kennedy.xls | 11.44% | 32.9/145.9 | 13.7/10.1 MiB | zstd 3-1MiB at 10.82%, 151.1/246.1 MiB/s | No | No |
| canterbury/lcet10.txt | 31.74% | 20.5/105.6 | 12.3/10.6 MiB | zstd 6-1MiB at 31.49%, 41.9/145.8 MiB/s | No | No |
| canterbury/plrabn12.txt | 38.22% | 20.9/102.9 | 13.5/10.6 MiB | zstd 8-1MiB at 37.86%, 31.4/162.2 MiB/s | No | No |
| canterbury/ptt5 | 13.67% | 29.5/115.0 | 10.4/10.4 MiB | klauspost fastest-1MiB at 10.83%, 132.1/198.1 MiB/s | No | No |
| canterbury/sum | 36.75% | 7.4/18.4 | 10.6/10.6 MiB | klauspost fastest-1MiB at 36.20%, 17.5/29.6 MiB/s | No | No |
| canterbury/xargs.1 | 47.93% | 1.2/2.5 | 10.7/10.7 MiB | klauspost fastest-1MiB at 45.52%, 2.8/2.7 MiB/s | No | No |
| independent/rfc9110.txt | 26.34% | 27.3/113.7 | 11.8/10.6 MiB | zstd 6-1MiB at 25.91%, 48.9/175.2 MiB/s | No | No |
| independent/sqlite-shell.c | 24.15% | 32.4/140.5 | 14.0/9.6 MiB | zstd 6-1MiB at 23.77%, 57.8/249.8 MiB/s | No | No |
| independent/sqlite3.c | 23.92% | 41.3/233.8 | 14.0/7.6 MiB | zstd 6-1MiB at 23.65%, 60.5/610.0 MiB/s | No | Yes |
| independent/time-machine.txt | 37.27% | 15.0/64.2 | 10.6/10.6 MiB | zstd 6-1MiB at 36.82%, 32.1/86.4 MiB/s | No | No |
| real-world/go-fmt-print.go | 30.44% | 6.2/12.3 | 10.6/10.6 MiB | gzip 6 at 28.08%, 14.2/24.2 MiB/s | No | No |
| real-world/go-http-server.go | 31.27% | 13.5/47.1 | 10.6/10.6 MiB | zstd 8-1MiB at 30.33%, 23.3/56.0 MiB/s | No | No |
| real-world/gzip-linux-amd64 | 52.91% | 10.8/39.0 | 10.6/10.6 MiB | zstd 3-1MiB at 52.35%, 27.5/45.0 MiB/s | No | No |
| synthetic/applications.log | 15.12% | 29.0/117.6 | 10.6/10.6 MiB | klauspost fastest-1MiB at 14.90%, 93.3/164.8 MiB/s | No | No |
| synthetic/archive.zip | 100.03% | 8.3/24.1 | 10.6/10.6 MiB | klauspost fastest-1MiB at 100.03%, 33.3/40.7 MiB/s | No | No |
| synthetic/audio.wav | 48.71% | 15.5/53.0 | 10.6/10.6 MiB | zstd 6-1MiB at 48.61%, 63.2/78.1 MiB/s | No | No |
| synthetic/crypto-random.bin | 100.02% | 51.7/155.8 | 10.6/10.6 MiB | klauspost fastest-1MiB at 100.01%, 175.9/248.6 MiB/s | No | No |
| synthetic/data.json | 14.54% | 24.8/108.2 | 10.6/10.6 MiB | klauspost fastest-1MiB at 14.08%, 116.9/120.1 MiB/s | No | No |
| synthetic/dump.sql | 13.90% | 23.9/95.3 | 10.6/10.6 MiB | klauspost fastest-1MiB at 13.85%, 69.9/107.4 MiB/s | No | No |
| synthetic/encrypted.bin | 100.02% | 54.7/154.8 | 10.6/10.6 MiB | klauspost fastest-1MiB at 100.01%, 178.5/238.3 MiB/s | No | No |
| synthetic/image.jpg | 55.77% | 1.6/3.5 | 10.6/10.6 MiB | gzip 6 at 51.04%, 5.4/5.1 MiB/s | No | No |
| synthetic/image.png | 40.62% | 0.5/0.8 | 10.7/10.7 MiB | gzip 6 at 35.94%, 1.4/1.3 MiB/s | No | No |
| synthetic/low-alphabet.bin | 29.18% | 14.7/99.1 | 14.7/10.6 MiB | — | Yes | Yes |
| synthetic/mixed.bin | 11.22% | 35.6/144.9 | 10.6/10.6 MiB | klauspost fastest-1MiB at 9.90%, 128.9/221.0 MiB/s | No | No |
| synthetic/pixels.rgba | 6.39% | 39.6/109.4 | 10.4/10.4 MiB | xz 2-16MiB at 6.00%, 31.7/109.5 MiB/s | Yes | Yes |
| synthetic/pseudorandom.bin | 100.02% | 56.6/157.7 | 10.6/10.6 MiB | klauspost fastest-1MiB at 100.01%, 175.4/220.0 MiB/s | No | No |
| synthetic/repeated.bin | 0.02% | 136.3/136.8 | 10.6/10.6 MiB | klauspost default-1MiB at 0.01%, 235.8/266.0 MiB/s | No | No |
| synthetic/sequence.bin | 0.02% | 129.3/128.0 | 10.6/10.6 MiB | — | Yes | Yes |
| synthetic/sparse.bin | 0.07% | 54.9/152.5 | 10.6/10.6 MiB | brotli 6-128KiB at 0.04%, 161.5/224.9 MiB/s | No | No |
| synthetic/strided.bin | 0.02% | 46.3/100.1 | 10.6/10.6 MiB | — | Yes | Yes |
| synthetic/structured.bin | 0.03% | 78.2/142.5 | 10.6/10.6 MiB | brotli 6-128KiB at 0.01%, 206.3/194.0 MiB/s | No | No |
| synthetic/table.csv | 32.85% | 9.8/39.6 | 10.6/10.6 MiB | zstd 8-1MiB at 32.27%, 20.1/48.1 MiB/s | No | No |
| synthetic/text.txt | 1.89% | 53.9/108.8 | 10.6/10.6 MiB | gzip 6 at 1.49%, 114.8/142.8 MiB/s | No | No |
| synthetic/video.mp4 | 92.13% | 11.2/55.2 | 10.6/10.6 MiB | zstd 8-1MiB at 92.10%, 32.7/67.2 MiB/s | No | No |
| telemetry/float32.bin | 32.78% | 30.2/77.4 | 10.6/10.6 MiB | — | Yes | Yes |
| telemetry/series.csv | 28.67% | 28.0/142.0 | 14.9/9.6 MiB | zstd 6-1MiB at 28.40%, 50.6/276.0 MiB/s | No | No |
| telemetry/telemetry.ndjson | 11.82% | 54.2/260.1 | 12.7/9.2 MiB | zstd 3-1MiB at 11.09%, 271.5/553.8 MiB/s | No | Yes |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 23.99% | 33.4/136.7 | 14.9/10.7 | No | No |
| zstd | 6-1MiB | 23.75% | 60.2/202.5 | 13.5/10.7 | Yes | Yes |
| zstd | 8-1MiB | 23.27% | 46.9/204.4 | 13.4/10.7 | Yes | Yes |
| klauspost | fastest-1MiB | 27.25% | 121.0/220.5 | 10.7/10.7 | Yes | Yes |
| klauspost | default-1MiB | 25.46% | 87.1/238.3 | 10.7/10.7 | Yes | Yes |
| klauspost | better-1MiB | 24.43% | 59.8/238.1 | 10.7/10.7 | Yes | Yes |
| lz4 | 3 | 32.13% | 77.0/245.1 | 10.7/12.5 | Yes | Yes |
| gzip | 6 | 25.87% | 24.4/123.1 | 10.7/10.7 | No | No |
| brotli | 6-128KiB | 23.01% | 37.3/210.7 | 10.7/10.7 | Yes | Yes |
| xz | 2-16MiB | 22.22% | 13.7/88.9 | 10.7/10.7 | Yes | Yes |
| zstd | 3-1MiB | 25.18% | 104.4/194.7 | 14.1/10.7 | Yes | Yes |
