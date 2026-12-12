# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| canterbury/alice29.txt | 35.25% | 14.1/59.1 | 9.3/8.7 MiB | zstd 6-512KiB-serial at 35.18%, 32.4/72.4 MiB/s | No | No |
| canterbury/asyoulik.txt | 38.71% | 11.5/48.2 | 8.8/8.7 MiB | zstd 6-512KiB-serial at 38.49%, 29.8/58.1 MiB/s | No | No |
| canterbury/cp.html | 34.72% | 4.8/12.7 | 8.7/8.7 MiB | gzip 6 at 32.48%, 13.1/18.2 MiB/s | No | No |
| canterbury/fields.c | 31.86% | 2.2/5.3 | 8.7/8.7 MiB | gzip 6 at 28.11%, 7.3/8.1 MiB/s | No | No |
| canterbury/grammar.lsp | 38.99% | 1.0/2.0 | 8.7/8.7 MiB | klauspost fastest-1MiB at 37.03%, 2.5/3.4 MiB/s | No | No |
| canterbury/kennedy.xls | 11.29% | 35.7/199.8 | 10.8/8.7 MiB | zstd 3-1MiB at 10.82%, 168.9/283.8 MiB/s | No | No |
| canterbury/lcet10.txt | 31.68% | 20.9/101.4 | 11.1/8.7 MiB | zstd 6-1MiB-serial at 31.49%, 47.8/159.8 MiB/s | No | No |
| canterbury/plrabn12.txt | 38.13% | 19.1/100.1 | 11.4/8.7 MiB | zstd 8-1MiB-serial at 37.86%, 33.5/164.4 MiB/s | No | No |
| canterbury/ptt5 | 10.90% | 31.4/144.8 | 8.7/8.7 MiB | zstd 3-1MiB at 10.61%, 144.2/200.2 MiB/s | No | No |
| canterbury/sum | 35.79% | 6.3/16.4 | 8.7/8.7 MiB | klauspost default-1MiB at 34.91%, 16.6/23.7 MiB/s | No | No |
| canterbury/xargs.1 | 47.08% | 1.0/2.4 | 8.7/8.7 MiB | gzip 6 at 41.35%, 3.4/3.8 MiB/s | No | No |
| independent/rfc9110.txt | 26.20% | 26.1/120.4 | 10.5/8.7 MiB | zstd 6-1MiB at 25.91%, 52.6/178.6 MiB/s | No | No |
| independent/sqlite-shell.c | 24.16% | 33.6/158.2 | 11.0/8.3 MiB | zstd 6-1MiB-serial at 23.77%, 40.9/190.3 MiB/s | No | No |
| independent/sqlite3.c | 23.79% | 41.1/253.3 | 11.0/5.6 MiB | zstd 6-1MiB at 23.65%, 66.8/625.1 MiB/s | No | Yes |
| independent/time-machine.txt | 37.08% | 14.8/67.0 | 10.1/8.7 MiB | zstd 6-1MiB-serial at 36.82%, 35.3/89.8 MiB/s | No | No |
| real-world/go-fmt-print.go | 29.90% | 6.0/15.7 | 8.7/8.7 MiB | gzip 6 at 28.08%, 14.9/24.0 MiB/s | No | No |
| real-world/go-http-server.go | 31.14% | 13.0/43.7 | 8.7/8.7 MiB | zstd 6-1MiB-serial at 30.65%, 31.3/63.6 MiB/s | No | No |
| real-world/gzip-linux-amd64 | 52.61% | 11.5/39.9 | 8.7/8.7 MiB | zstd 3-1MiB at 52.35%, 35.6/49.9 MiB/s | No | No |
| synthetic/applications.log | 15.63% | 26.8/106.7 | 9.0/8.7 MiB | klauspost fastest-1MiB at 14.90%, 126.4/164.1 MiB/s | No | No |
| synthetic/archive.zip | 100.03% | 7.6/26.3 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.03%, 32.2/29.7 MiB/s | No | No |
| synthetic/audio.wav | 48.59% | 17.8/74.1 | 8.7/8.7 MiB | xz 2-16MiB at 47.39%, 12.7/40.5 MiB/s | Yes | Yes |
| synthetic/crypto-random.bin | 100.02% | 15.1/161.3 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 212.8/230.0 MiB/s | No | No |
| synthetic/data.json | 14.85% | 27.8/111.4 | 8.9/8.7 MiB | klauspost fastest-1MiB at 14.08%, 103.2/186.7 MiB/s | No | No |
| synthetic/dump.sql | 14.09% | 26.7/90.8 | 8.7/8.7 MiB | klauspost fastest-1MiB at 13.85%, 86.1/150.0 MiB/s | No | No |
| synthetic/encrypted.bin | 100.02% | 14.8/170.5 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 193.4/271.8 MiB/s | No | No |
| synthetic/image.jpg | 55.78% | 1.6/3.9 | 8.7/8.7 MiB | gzip 6 at 51.04%, 5.3/6.2 MiB/s | No | No |
| synthetic/image.png | 40.55% | 0.4/0.7 | 8.7/8.7 MiB | gzip 6 at 35.94%, 1.4/1.3 MiB/s | No | No |
| synthetic/low-alphabet.bin | 29.18% | 18.2/103.9 | 11.1/8.7 MiB | — | Yes | Yes |
| synthetic/mixed.bin | 11.19% | 36.4/129.4 | 8.7/8.7 MiB | klauspost fastest-1MiB at 9.90%, 132.9/236.2 MiB/s | No | No |
| synthetic/pixels.rgba | 6.37% | 26.6/130.8 | 9.8/8.7 MiB | xz 2-16MiB at 6.00%, 37.4/120.4 MiB/s | Yes | Yes |
| synthetic/pseudorandom.bin | 100.02% | 15.3/166.9 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 181.4/233.7 MiB/s | No | No |
| synthetic/repeated.bin | 0.02% | 146.8/155.7 | 8.7/8.7 MiB | klauspost default-1MiB at 0.01%, 247.0/256.2 MiB/s | No | No |
| synthetic/sequence.bin | 0.02% | 129.6/163.9 | 8.7/8.7 MiB | — | Yes | Yes |
| synthetic/sparse.bin | 0.08% | 64.0/145.6 | 8.7/8.7 MiB | brotli 6-128KiB at 0.04%, 179.0/217.7 MiB/s | No | No |
| synthetic/strided.bin | 0.02% | 58.3/112.3 | 8.7/8.7 MiB | — | Yes | Yes |
| synthetic/structured.bin | 0.03% | 88.7/155.8 | 8.7/8.7 MiB | klauspost default-1MiB at 0.02%, 213.9/235.3 MiB/s | No | No |
| synthetic/table.csv | 32.80% | 12.1/43.9 | 8.7/8.7 MiB | zstd 8-512KiB-serial at 32.25%, 24.4/49.9 MiB/s | No | No |
| synthetic/text.txt | 2.06% | 60.3/128.7 | 8.7/8.7 MiB | gzip 6 at 1.49%, 119.4/155.2 MiB/s | No | No |
| synthetic/video.mp4 | 91.94% | 10.3/59.9 | 8.7/8.7 MiB | gzip 6 at 91.47%, 24.9/66.0 MiB/s | No | No |
| telemetry/float32.bin | 32.70% | 14.6/101.4 | 11.8/8.7 MiB | — | Yes | Yes |
| telemetry/series.csv | 28.96% | 19.9/102.1 | 11.6/8.3 MiB | zstd 6-1MiB-serial at 28.40%, 57.7/285.0 MiB/s | No | No |
| telemetry/telemetry.ndjson | 11.99% | 65.3/291.1 | 9.6/7.9 MiB | zstd 3-1MiB at 11.09%, 285.2/615.5 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 23.93% | 30.6/146.1 | 11.8/8.7 | No | No |
| klauspost | better-1MiB | 24.43% | 66.5/261.5 | 9.6/8.7 | Yes | Yes |
| lz4 | 3 | 32.13% | 86.9/270.6 | 10.9/12.5 | Yes | Yes |
| gzip | 6 | 25.87% | 25.6/126.8 | 8.7/8.7 | No | No |
| brotli | 6-128KiB | 23.01% | 38.6/215.6 | 8.7/8.7 | Yes | Yes |
| xz | 2-16MiB | 22.22% | 14.7/102.3 | 9.4/8.7 | Yes | Yes |
| zstd | 6-512KiB-serial | 24.02% | 65.4/207.8 | 8.7/8.7 | Yes | Yes |
| zstd | 8-512KiB-serial | 23.55% | 50.6/219.4 | 8.7/8.7 | Yes | Yes |
| zstd | 6-1MiB-serial | 23.75% | 62.6/217.9 | 8.7/8.7 | Yes | Yes |
| zstd | 8-1MiB-serial | 23.27% | 50.5/223.4 | 8.7/8.7 | Yes | Yes |
| zstd | 3-1MiB | 25.18% | 114.1/218.2 | 14.2/8.7 | Yes | Yes |
| zstd | 6-1MiB | 23.75% | 65.0/218.7 | 13.5/8.7 | Yes | Yes |
| zstd | 8-1MiB | 23.27% | 47.4/215.7 | 13.4/8.7 | No | No |
| klauspost | fastest-1MiB | 27.25% | 125.7/234.0 | 8.7/8.7 | Yes | Yes |
| klauspost | default-1MiB | 25.46% | 91.7/237.0 | 8.7/8.7 | Yes | Yes |
