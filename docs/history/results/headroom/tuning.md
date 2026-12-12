# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | balanced | 32760234 | 12933575 | 0.39479 | 9.91 | 113.50 | 18.9 | 9.7 |
| ungrouped | padat-trial | window-256KiB | 32760234 | 12936916 | 0.39490 | 18.73 | 121.40 | 15.1 | 9.7 |
| ungrouped | padat-trial | window-768KiB | 32760234 | 12920699 | 0.39440 | 13.83 | 115.70 | 19.9 | 9.7 |
| ungrouped | padat-trial | window-1MiB | 32760234 | 12909123 | 0.39405 | 13.21 | 107.30 | 28.4 | 9.7 |
| ungrouped | padat-trial | greedy | 32760234 | 13000470 | 0.39684 | 19.24 | 113.49 | 19.1 | 9.7 |
| ungrouped | padat-trial | optimal | 32760234 | 12767501 | 0.38973 | 4.64 | 120.91 | 24.1 | 9.7 |
| ungrouped | padat-trial | context | 32760234 | 12933575 | 0.39479 | 16.23 | 122.03 | 19.2 | 9.7 |
| ungrouped | padat-trial | huffman | 32760234 | 13261394 | 0.40480 | 15.25 | 102.83 | 20.6 | 9.7 |
| ungrouped | padat-trial | adaptive-depth | 32760234 | 12913077 | 0.39417 | 17.40 | 117.40 | 19.9 | 9.7 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 3.1523 | 12933575 | padat-trial window-1MiB | 2.3659 | 12909123 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-trial | window-256KiB | 12936916 | 1.6678 | 0.2574 |
| ungrouped | padat-trial | window-1MiB | 12909123 | 2.3659 | 0.2912 |
| ungrouped | padat-trial | greedy | 13000470 | 1.6236 | 0.2753 |
| ungrouped | padat-trial | optimal | 12767501 | 6.7324 | 0.2584 |
| ungrouped | padat-trial | context | 12933575 | 1.9255 | 0.2560 |
| ungrouped | padat-trial | adaptive-depth | 12913077 | 1.7952 | 0.2661 |
