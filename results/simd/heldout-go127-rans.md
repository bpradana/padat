# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 17.20 | 74.03 | 12.1 | 9.1 |
| canterbury | padat-baseline | balanced | 2810784 | 622379 | 0.22143 | 19.76 | 78.16 | 12.1 | 9.1 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 19.24 | 184.04 | 11.7 | 9.1 |
| independent | padat-baseline | balanced | 11056876 | 2673710 | 0.24181 | 37.06 | 200.24 | 11.7 | 9.1 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 11.33 | 27.18 | 9.3 | 9.1 |
| real-world | padat-baseline | balanced | 266647 | 104581 | 0.39221 | 10.05 | 34.84 | 9.3 | 9.1 |
| synthetic | padat | balanced | 6143921 | 1821256 | 0.29643 | 27.62 | 92.37 | 12.1 | 9.1 |
| synthetic | padat-baseline | balanced | 6143921 | 1821256 | 0.29643 | 32.01 | 98.33 | 11.8 | 9.1 |
| telemetry | padat-baseline | balanced | 5768205 | 1009858 | 0.17507 | 39.50 | 117.08 | 12.4 | 8.8 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 23.84 | 191.22 | 12.3 | 8.8 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1559 | 622379 | padat-baseline balanced | 0.1356 | 622379 |
| independent | 0.5479 | 2673710 | padat-baseline balanced | 0.2846 | 2673710 |
| real-world | 0.0225 | 104581 | — | — | — |
| synthetic | 0.2122 | 1821256 | padat-baseline balanced | 0.1831 | 1821256 |
| telemetry | 0.2308 | 1009858 | padat-baseline balanced | 0.1393 | 1009858 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat-baseline | balanced | 622379 | 0.1356 | 0.0343 |
| independent | padat-baseline | balanced | 2673710 | 0.2846 | 0.0527 |
| real-world | padat | balanced | 104581 | 0.0225 | 0.0094 |
| real-world | padat-baseline | balanced | 104581 | 0.0253 | 0.0073 |
| synthetic | padat-baseline | balanced | 1821256 | 0.1831 | 0.0596 |
| telemetry | padat-baseline | balanced | 1009858 | 0.1393 | 0.0470 |
| telemetry | padat | balanced | 1009858 | 0.2308 | 0.0288 |
