# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | balanced | 32760234 | 12933575 | 0.39479 | 15.27 | 110.02 | 19.1 | 9.4 |
| ungrouped | padat-trial | word-ans | 32760234 | 12932995 | 0.39478 | 15.26 | 126.93 | 18.9 | 9.4 |
| ungrouped | padat-trial | key-5 | 32760234 | 12682926 | 0.38714 | 13.83 | 122.42 | 18.4 | 9.4 |
| ungrouped | padat-trial | key-6 | 32760234 | 12872130 | 0.39292 | 11.83 | 110.60 | 18.4 | 9.4 |
| ungrouped | padat-trial | recent | 32760234 | 12917599 | 0.39431 | 12.60 | 113.01 | 18.9 | 9.4 |
| ungrouped | padat-trial | depth-5 | 32760234 | 13053932 | 0.39847 | 17.13 | 117.41 | 19.2 | 9.4 |
| ungrouped | padat-trial | word-depth-5 | 32760234 | 13053341 | 0.39845 | 17.44 | 118.66 | 19.1 | 9.4 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 2.0458 | 12933575 | padat-trial word-depth-5 | 1.7914 | 13053341 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat | balanced | 12933575 | 2.0458 | 0.2840 |
| ungrouped | padat-trial | word-ans | 12932995 | 2.0471 | 0.2461 |
| ungrouped | padat-trial | key-5 | 12682926 | 2.2584 | 0.2552 |
| ungrouped | padat-trial | word-depth-5 | 13053341 | 1.7914 | 0.2633 |
