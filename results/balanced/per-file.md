# Per-file balanced-mode comparisons

Native rows use 3 repetitions. Reference rows use 1. Timings include process startup.

The same-size reference column selects the fastest encoding reference whose archive is at most as large as Padat's. A frontier point has no competitor at least as good in all three dimensions and better in one.

| File | Padat stored | Padat encode/decode MiB/s | Peak encode RSS | Fastest same-size reference | 3D frontier | With RSS |
|---|---:|---:|---:|---|---|---|
| silesia/dickens | 36.21% | 29.1/157.9 | 15.3 MiB | zstd 3 at 35.96%, 121.7/467.1 MiB/s | No | No |
| silesia/mozilla | 35.41% | 26.7/186.4 | 18.9 MiB | zstd 6 at 33.64%, 63.9/422.2 MiB/s | No | Yes |
| silesia/mr | 32.23% | 42.1/179.6 | 19.1 MiB | bzip2 1 at 25.83%, 20.0/39.9 MiB/s | Yes | Yes |
| silesia/nci | 8.75% | 74.6/354.1 | 13.4 MiB | zstd 3 at 8.45%, 227.7/597.0 MiB/s | No | Yes |
| silesia/ooffice | 48.85% | 17.0/119.8 | 17.6 MiB | zstd 6 at 47.65%, 54.3/424.6 MiB/s | No | No |
| silesia/osdb | 34.68% | 31.3/200.7 | 14.1 MiB | zstd 6 at 33.69%, 70.1/629.9 MiB/s | No | No |
| silesia/reymont | 28.91% | 34.4/169.8 | 14.1 MiB | zstd 6 at 26.77%, 56.4/506.7 MiB/s | No | No |
| silesia/samba | 23.11% | 40.8/254.6 | 18.3 MiB | zstd 3 at 22.95%, 172.3/699.2 MiB/s | No | No |
| silesia/sao | 74.30% | 11.2/149.5 | 18.6 MiB | zstd 6 at 72.70%, 49.9/435.0 MiB/s | No | No |
| silesia/webster | 27.97% | 34.9/179.7 | 16.9 MiB | zstd 6 at 26.11%, 53.6/512.5 MiB/s | No | Yes |
| silesia/x-ray | 50.90% | 56.8/175.1 | 15.8 MiB | bzip2 3 at 48.96%, 15.7/32.4 MiB/s | Yes | Yes |
| silesia/xml | 12.00% | 63.7/273.8 | 13.1 MiB | zstd 3 at 11.90%, 257.1/629.1 MiB/s | No | No |
