# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| silesia | padat | balanced | 59250193 | 15896692 | 0.26830 | 24.88 | 229.98 | 21.3 | 9.5 |
| silesia | padat-trial | sampled-predictor | 59250193 | 15850908 | 0.26753 | 39.49 | 237.53 | 19.1 | 9.5 |
| synthetic | padat | balanced | 1085756 | 512230 | 0.47177 | 34.40 | 107.02 | 9.8 | 9.5 |
| synthetic | padat-trial | sampled-predictor | 1085756 | 512230 | 0.47177 | 42.91 | 102.57 | 9.7 | 9.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| silesia | 2.2713 | 15896692 | padat-trial sampled-predictor | 1.4308 | 15850908 |
| synthetic | 0.0301 | 512230 | padat-trial sampled-predictor | 0.0241 | 512230 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| silesia | padat-trial | sampled-predictor | 15850908 | 1.4308 | 0.2379 |
| synthetic | padat | balanced | 512230 | 0.0301 | 0.0097 |
| synthetic | padat-trial | sampled-predictor | 512230 | 0.0241 | 0.0101 |
