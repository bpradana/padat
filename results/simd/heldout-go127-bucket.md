# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 15.00 | 76.28 | 12.1 | 9.4 |
| canterbury | padat-baseline | balanced | 2810784 | 622379 | 0.22143 | 18.89 | 76.73 | 12.1 | 9.4 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 20.58 | 218.24 | 11.7 | 9.4 |
| independent | padat-baseline | balanced | 11056876 | 2673710 | 0.24181 | 36.53 | 203.70 | 11.7 | 9.4 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 11.12 | 33.71 | 9.4 | 9.4 |
| real-world | padat-baseline | balanced | 266647 | 104581 | 0.39221 | 10.65 | 34.59 | 9.4 | 9.4 |
| synthetic | padat | balanced | 6143921 | 1821256 | 0.29643 | 31.99 | 96.41 | 12.1 | 9.4 |
| synthetic | padat-baseline | balanced | 6143921 | 1821256 | 0.29643 | 32.38 | 95.82 | 12.1 | 9.4 |
| telemetry | padat-baseline | balanced | 5768205 | 1009858 | 0.17507 | 39.73 | 221.39 | 12.3 | 8.8 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 24.02 | 218.53 | 12.3 | 8.8 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1787 | 622379 | padat-baseline balanced | 0.1419 | 622379 |
| independent | 0.5125 | 2673710 | padat-baseline balanced | 0.2886 | 2673710 |
| real-world | 0.0229 | 104581 | — | — | — |
| synthetic | 0.1832 | 1821256 | padat-baseline balanced | 0.1809 | 1821256 |
| telemetry | 0.2290 | 1009858 | padat-baseline balanced | 0.1385 | 1009858 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat-baseline | balanced | 622379 | 0.1419 | 0.0349 |
| independent | padat | balanced | 2673710 | 0.5125 | 0.0483 |
| independent | padat-baseline | balanced | 2673710 | 0.2886 | 0.0518 |
| real-world | padat | balanced | 104581 | 0.0229 | 0.0075 |
| real-world | padat-baseline | balanced | 104581 | 0.0239 | 0.0074 |
| synthetic | padat | balanced | 1821256 | 0.1832 | 0.0608 |
| synthetic | padat-baseline | balanced | 1821256 | 0.1809 | 0.0611 |
| telemetry | padat-baseline | balanced | 1009858 | 0.1385 | 0.0248 |
