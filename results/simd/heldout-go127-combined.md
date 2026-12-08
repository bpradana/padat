# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 17.57 | 79.33 | 12.1 | 9.2 |
| canterbury | padat-baseline | balanced | 2810784 | 622379 | 0.22143 | 20.22 | 85.47 | 12.1 | 9.2 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 18.41 | 190.45 | 11.7 | 9.2 |
| independent | padat-baseline | balanced | 11056876 | 2673710 | 0.24181 | 36.26 | 197.45 | 11.7 | 9.2 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 11.50 | 38.54 | 9.3 | 9.2 |
| real-world | padat-baseline | balanced | 266647 | 104581 | 0.39221 | 11.22 | 36.48 | 9.3 | 9.2 |
| synthetic | padat | balanced | 6143921 | 1821256 | 0.29643 | 30.97 | 93.64 | 11.8 | 9.2 |
| synthetic | padat-baseline | balanced | 6143921 | 1821256 | 0.29643 | 32.90 | 96.76 | 11.8 | 9.2 |
| telemetry | padat-baseline | balanced | 5768205 | 1009858 | 0.17507 | 40.81 | 223.57 | 12.3 | 8.9 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 25.68 | 206.75 | 12.3 | 8.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1526 | 622379 | padat-baseline balanced | 0.1325 | 622379 |
| independent | 0.5727 | 2673710 | padat-baseline balanced | 0.2908 | 2673710 |
| real-world | 0.0221 | 104581 | — | — | — |
| synthetic | 0.1892 | 1821256 | padat-baseline balanced | 0.1781 | 1821256 |
| telemetry | 0.2142 | 1009858 | padat-baseline balanced | 0.1348 | 1009858 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat-baseline | balanced | 622379 | 0.1325 | 0.0314 |
| independent | padat-baseline | balanced | 2673710 | 0.2908 | 0.0534 |
| real-world | padat | balanced | 104581 | 0.0221 | 0.0066 |
| synthetic | padat-baseline | balanced | 1821256 | 0.1781 | 0.0606 |
| telemetry | padat-baseline | balanced | 1009858 | 0.1348 | 0.0246 |
