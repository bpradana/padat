# Benchmark results

3 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat-baseline | balanced | 32760234 | 12933575 | 0.39479 | 14.87 | 113.38 | 19.1 | 9.5 |
| ungrouped | padat | balanced | 32760234 | 12933575 | 0.39479 | 14.80 | 121.31 | 19.9 | 9.5 |
| ungrouped | padat-trial | hash-18 | 32760234 | 12925309 | 0.39454 | 15.49 | 118.45 | 19.5 | 9.5 |
| ungrouped | padat-trial | hash-19 | 32760234 | 12921523 | 0.39443 | 16.33 | 121.69 | 22.1 | 9.5 |
| ungrouped | padat-trial | hash-20 | 32760234 | 12919254 | 0.39436 | 16.34 | 115.29 | 25.6 | 9.5 |
| ungrouped | padat-trial | hash-19-deeper | 32760234 | 12825946 | 0.39151 | 13.80 | 122.59 | 22.5 | 9.5 |
| ungrouped | padat-trial | hash-19-window-768KiB | 32760234 | 12907919 | 0.39401 | 14.91 | 113.38 | 22.2 | 9.5 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 2.1108 | 12933575 | padat-trial hash-19-window-768KiB | 2.0961 | 12907919 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-trial | hash-19 | 12921523 | 1.9128 | 0.2567 |
| ungrouped | padat-trial | hash-20 | 12919254 | 1.9120 | 0.2710 |
| ungrouped | padat-trial | hash-19-deeper | 12825946 | 2.2632 | 0.2549 |
| ungrouped | padat-trial | hash-19-window-768KiB | 12907919 | 2.0961 | 0.2756 |
