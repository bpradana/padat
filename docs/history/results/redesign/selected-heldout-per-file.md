# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 3. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in every dimension and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |
|---|---:|---:|---:|---|---|---|
| canterbury/alice29.txt | 35.25% | 14.0/58.1 | 9.2/8.7 MiB | zstd 6-512KiB-serial at 35.18%, 32.3/71.9 MiB/s | No | No |
| canterbury/asyoulik.txt | 38.71% | 11.8/45.3 | 8.7/8.7 MiB | zstd 6-1MiB-serial at 38.34%, 29.4/59.3 MiB/s | No | No |
| canterbury/cp.html | 34.72% | 5.1/12.8 | 8.7/8.7 MiB | gzip 6 at 32.48%, 13.6/17.4 MiB/s | No | No |
| canterbury/fields.c | 31.86% | 2.7/6.2 | 8.7/8.7 MiB | gzip 6 at 28.11%, 8.1/8.5 MiB/s | No | No |
| canterbury/grammar.lsp | 38.99% | 1.0/2.1 | 8.7/8.7 MiB | klauspost fastest-1MiB at 37.03%, 2.8/3.1 MiB/s | No | No |
| canterbury/kennedy.xls | 11.29% | 34.7/168.5 | 10.7/8.7 MiB | zstd 3-1MiB at 10.82%, 166.2/279.8 MiB/s | No | No |
| canterbury/lcet10.txt | 31.68% | 20.9/111.2 | 11.1/8.7 MiB | zstd 6-1MiB-serial at 31.49%, 45.5/162.7 MiB/s | No | No |
| canterbury/plrabn12.txt | 38.13% | 19.0/108.5 | 11.3/8.7 MiB | zstd 8-1MiB at 37.86%, 33.6/165.7 MiB/s | No | No |
| canterbury/ptt5 | 10.90% | 30.4/173.6 | 8.7/8.7 MiB | klauspost fastest-1MiB at 10.83%, 142.8/225.5 MiB/s | No | No |
| canterbury/sum | 35.79% | 6.4/18.4 | 8.7/8.7 MiB | klauspost default-1MiB at 34.91%, 17.0/27.8 MiB/s | No | No |
| canterbury/xargs.1 | 47.08% | 1.1/2.3 | 8.7/8.7 MiB | gzip 6 at 41.35%, 3.4/3.8 MiB/s | No | No |
| independent/rfc9110.txt | 26.20% | 25.5/118.2 | 10.4/8.7 MiB | zstd 6-1MiB-serial at 25.91%, 53.6/180.8 MiB/s | No | No |
| independent/sqlite-shell.c | 24.16% | 33.2/161.7 | 10.9/8.4 MiB | zstd 6-1MiB-serial at 23.77%, 64.7/286.7 MiB/s | No | No |
| independent/sqlite3.c | 23.79% | 41.9/254.2 | 11.1/5.6 MiB | zstd 6-1MiB-serial at 23.63%, 67.4/616.9 MiB/s | No | Yes |
| independent/time-machine.txt | 37.08% | 14.8/73.0 | 10.1/8.7 MiB | zstd 6-1MiB-serial at 36.82%, 36.5/93.8 MiB/s | No | No |
| real-world/go-fmt-print.go | 29.90% | 6.4/14.9 | 8.7/8.7 MiB | gzip 6 at 28.08%, 15.2/23.0 MiB/s | No | No |
| real-world/go-http-server.go | 31.14% | 13.5/52.8 | 8.7/8.7 MiB | zstd 6-512KiB-serial at 30.76%, 31.7/65.2 MiB/s | No | No |
| real-world/gzip-linux-amd64 | 52.61% | 10.6/42.2 | 8.7/8.7 MiB | zstd 3-1MiB at 52.35%, 36.0/50.8 MiB/s | No | No |
| synthetic/applications.log | 15.63% | 28.4/111.1 | 8.9/8.7 MiB | zstd 3-1MiB at 15.43%, 99.7/140.6 MiB/s | No | No |
| synthetic/archive.zip | 100.03% | 7.4/25.8 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.03%, 31.8/32.3 MiB/s | No | No |
| synthetic/audio.wav | 48.59% | 16.2/73.9 | 8.7/8.7 MiB | xz 2-16MiB at 47.39%, 12.5/41.5 MiB/s | Yes | Yes |
| synthetic/crypto-random.bin | 100.02% | 70.4/139.3 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 199.9/289.4 MiB/s | No | No |
| synthetic/data.json | 14.85% | 26.1/100.0 | 8.9/8.7 MiB | klauspost fastest-1MiB at 14.08%, 99.3/186.3 MiB/s | No | No |
| synthetic/dump.sql | 14.09% | 25.5/93.0 | 8.7/8.7 MiB | klauspost fastest-1MiB at 13.85%, 85.5/134.3 MiB/s | No | No |
| synthetic/encrypted.bin | 100.02% | 58.2/160.6 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 196.3/256.8 MiB/s | No | No |
| synthetic/image.jpg | 55.78% | 1.8/4.3 | 8.7/8.7 MiB | gzip 6 at 51.04%, 5.5/5.9 MiB/s | No | No |
| synthetic/image.png | 40.55% | 0.4/0.9 | 8.7/8.7 MiB | gzip 6 at 35.94%, 1.4/1.5 MiB/s | No | No |
| synthetic/low-alphabet.bin | 29.18% | 17.8/102.8 | 11.1/8.7 MiB | — | Yes | Yes |
| synthetic/mixed.bin | 11.19% | 36.2/140.1 | 8.7/8.7 MiB | klauspost fastest-1MiB at 9.90%, 136.0/246.4 MiB/s | No | No |
| synthetic/pixels.rgba | 6.37% | 27.1/122.2 | 9.7/8.7 MiB | xz 2-16MiB at 6.00%, 37.4/122.7 MiB/s | No | No |
| synthetic/pseudorandom.bin | 100.02% | 64.2/162.6 | 8.7/8.7 MiB | klauspost fastest-1MiB at 100.01%, 208.7/282.0 MiB/s | No | No |
| synthetic/repeated.bin | 0.02% | 147.5/150.5 | 8.7/8.7 MiB | klauspost default-1MiB at 0.01%, 278.3/216.0 MiB/s | No | No |
| synthetic/sequence.bin | 0.02% | 152.3/161.3 | 8.7/8.7 MiB | — | Yes | Yes |
| synthetic/sparse.bin | 0.08% | 62.5/153.4 | 8.7/8.7 MiB | brotli 6-128KiB at 0.04%, 174.9/220.9 MiB/s | No | No |
| synthetic/strided.bin | 0.02% | 56.3/101.9 | 8.7/8.7 MiB | — | Yes | Yes |
| synthetic/structured.bin | 0.03% | 102.1/168.6 | 8.7/8.7 MiB | klauspost default-1MiB at 0.02%, 224.5/301.8 MiB/s | No | No |
| synthetic/table.csv | 32.80% | 11.8/44.8 | 8.7/8.7 MiB | zstd 8-512KiB-serial at 32.25%, 23.6/54.3 MiB/s | No | No |
| synthetic/text.txt | 2.06% | 57.7/136.9 | 8.7/8.7 MiB | gzip 6 at 1.49%, 118.4/161.8 MiB/s | No | No |
| synthetic/video.mp4 | 91.94% | 9.8/58.9 | 8.7/8.7 MiB | gzip 6 at 91.47%, 25.3/63.7 MiB/s | No | No |
| telemetry/float32.bin | 32.70% | 14.7/112.2 | 11.3/8.7 MiB | — | Yes | Yes |
| telemetry/series.csv | 28.96% | 29.4/150.3 | 11.6/8.4 MiB | zstd 6-512KiB-serial at 27.78%, 57.5/292.8 MiB/s | No | No |
| telemetry/telemetry.ndjson | 11.99% | 57.3/326.9 | 9.6/8.0 MiB | zstd 3-1MiB at 11.09%, 276.6/584.1 MiB/s | No | No |

## Corpus Pareto frontier

The 3D frontier uses stored bytes and encode and decode wall time. The 5D frontier adds peak encode and decode RSS. Times sum across files and memory is the largest per-file peak.

| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |
|---|---|---:|---:|---:|---|---|
| padat | balanced | 23.93% | 33.7/152.8 | 11.6/8.7 | No | No |
| klauspost | better-1MiB | 24.43% | 66.2/272.8 | 9.6/8.7 | Yes | Yes |
| lz4 | 3 | 32.13% | 86.6/281.5 | 10.7/12.5 | Yes | Yes |
| gzip | 6 | 25.87% | 26.2/140.2 | 8.7/8.7 | No | No |
| brotli | 6-128KiB | 23.01% | 40.8/223.3 | 8.7/8.7 | Yes | Yes |
| xz | 2-16MiB | 22.22% | 15.3/105.3 | 9.4/8.7 | Yes | Yes |
| zstd | 6-512KiB-serial | 24.02% | 67.4/219.2 | 8.7/8.7 | Yes | Yes |
| zstd | 8-512KiB-serial | 23.55% | 52.4/227.8 | 8.7/8.7 | Yes | Yes |
| zstd | 6-1MiB-serial | 23.75% | 67.1/224.8 | 8.7/8.7 | Yes | Yes |
| zstd | 8-1MiB-serial | 23.27% | 51.0/227.0 | 8.7/8.7 | Yes | Yes |
| zstd | 3-1MiB | 25.18% | 116.3/224.6 | 14.2/8.7 | Yes | Yes |
| zstd | 6-1MiB | 23.75% | 63.8/230.3 | 13.5/8.7 | Yes | Yes |
| zstd | 8-1MiB | 23.27% | 51.7/228.6 | 13.5/8.7 | Yes | Yes |
| klauspost | fastest-1MiB | 27.25% | 132.3/245.4 | 8.7/8.7 | Yes | Yes |
| klauspost | default-1MiB | 25.46% | 97.7/250.1 | 8.7/8.7 | Yes | Yes |
