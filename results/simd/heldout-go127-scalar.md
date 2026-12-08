# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v2.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| canterbury | padat | balanced | 2810784 | 622379 | 0.22143 | 19.59 | 80.17 | 12.1 | 9.2 |
| canterbury | padat-baseline | balanced | 2810784 | 622379 | 0.22143 | 19.17 | 78.43 | 11.3 | 9.2 |
| independent | padat | balanced | 11056876 | 2673710 | 0.24181 | 33.25 | 204.47 | 11.7 | 9.2 |
| independent | padat-baseline | balanced | 11056876 | 2673710 | 0.24181 | 31.69 | 196.59 | 10.9 | 9.2 |
| real-world | padat | balanced | 266647 | 104581 | 0.39221 | 10.61 | 34.94 | 9.3 | 9.2 |
| real-world | padat-baseline | balanced | 266647 | 104581 | 0.39221 | 10.78 | 32.69 | 9.2 | 9.2 |
| synthetic | padat | balanced | 6143921 | 1821256 | 0.29643 | 32.48 | 98.03 | 11.9 | 9.2 |
| synthetic | padat-baseline | balanced | 6143921 | 1821223 | 0.29643 | 32.87 | 98.35 | 11.1 | 9.2 |
| telemetry | padat-baseline | balanced | 5768205 | 1009858 | 0.17507 | 38.53 | 208.10 | 11.6 | 8.8 |
| telemetry | padat | balanced | 5768205 | 1009858 | 0.17507 | 40.06 | 204.73 | 12.4 | 8.8 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| canterbury | 0.1368 | 622379 | — | — | — |
| independent | 0.3171 | 2673710 | — | — | — |
| real-world | 0.0240 | 104581 | padat-baseline balanced | 0.0236 | 104581 |
| synthetic | 0.1804 | 1821256 | padat-baseline balanced | 0.1783 | 1821223 |
| telemetry | 0.1373 | 1009858 | — | — | — |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| canterbury | padat | balanced | 622379 | 0.1368 | 0.0334 |
| independent | padat | balanced | 2673710 | 0.3171 | 0.0516 |
| real-world | padat | balanced | 104581 | 0.0240 | 0.0073 |
| real-world | padat-baseline | balanced | 104581 | 0.0236 | 0.0078 |
| synthetic | padat-baseline | balanced | 1821223 | 0.1783 | 0.0596 |
| telemetry | padat-baseline | balanced | 1009858 | 0.1428 | 0.0264 |
| telemetry | padat | balanced | 1009858 | 0.1373 | 0.0269 |
