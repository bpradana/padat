# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| synthetic | dictionary | balanced | 1085756 | 118837 | 0.10945 | 30.49 | 68.15 | 10.8 | 9.8 |
| synthetic | dictionary | dense-history | 1085756 | 118837 | 0.10945 | 30.14 | 64.15 | 10.9 | 9.8 |
| synthetic | dictionary | sparse-history | 1085756 | 118837 | 0.10945 | 27.10 | 72.13 | 10.8 | 9.8 |
| synthetic | dictionary | no-predictor | 1085756 | 152779 | 0.14071 | 34.37 | 89.34 | 10.5 | 9.8 |
| synthetic | dictionary | planes | 1085756 | 152813 | 0.14074 | 51.33 | 59.60 | 9.8 | 9.8 |
| synthetic | dictionary | no-history | 1085756 | 118837 | 0.10945 | 40.24 | 75.87 | 9.8 | 9.8 |
| synthetic | dictionary | no-repeat | 1085756 | 118841 | 0.10945 | 32.82 | 79.84 | 10.7 | 9.8 |
| synthetic | dictionary | plain-lanes | 1085756 | 229652 | 0.21151 | 43.84 | 115.33 | 10.3 | 9.8 |
| synthetic | dictionary | lz-ans | 1085756 | 153812 | 0.14166 | 41.43 | 93.92 | 10.4 | 9.8 |
| synthetic | dictionary | greedy | 1085756 | 118837 | 0.10945 | 35.74 | 79.29 | 10.8 | 9.8 |
| synthetic | dictionary | optimal | 1085756 | 119069 | 0.10966 | 6.72 | 75.72 | 13.8 | 9.8 |
| synthetic | dictionary | literal-context | 1085756 | 118837 | 0.10945 | 33.85 | 73.81 | 10.9 | 9.8 |
| synthetic | dictionary | extreme-no-bwt | 1085756 | 120478 | 0.11096 | 6.44 | 80.36 | 20.5 | 9.8 |
| synthetic | dictionary | extreme | 1085756 | 120478 | 0.11096 | 4.42 | 69.69 | 20.5 | 9.8 |
| synthetic | dictionary | bwt | 1085756 | 213236 | 0.19639 | 3.78 | 32.51 | 10.5 | 9.8 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| synthetic | dictionary | no-predictor | 152779 | 0.0301 | 0.0116 |
| synthetic | dictionary | planes | 152813 | 0.0202 | 0.0174 |
| synthetic | dictionary | no-history | 118837 | 0.0257 | 0.0136 |
| synthetic | dictionary | no-repeat | 118841 | 0.0315 | 0.0130 |
| synthetic | dictionary | plain-lanes | 229652 | 0.0236 | 0.0090 |
| synthetic | dictionary | lz-ans | 153812 | 0.0250 | 0.0110 |
| synthetic | dictionary | greedy | 118837 | 0.0290 | 0.0131 |
| synthetic | dictionary | extreme-no-bwt | 120478 | 0.1608 | 0.0129 |
