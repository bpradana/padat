# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | balanced | 211938580 | 63329003 | 0.29881 | 18.19 | 110.23 | 19.1 | 9.9 |
| ungrouped | padat-trial | word-key5-hash19 | 211938580 | 62746953 | 0.29606 | 21.02 | 162.91 | 21.3 | 9.9 |
| ungrouped | padat-trial | word-key5-hash19-depth5 | 211938580 | 63324893 | 0.29879 | 23.77 | 153.29 | 21.8 | 9.9 |
| ungrouped | padat-trial | word-key5-hash19-depth12 | 211938580 | 62336078 | 0.29412 | 18.28 | 156.73 | 21.6 | 9.9 |
| ungrouped | padat-trial | word-key5-hash19-window768 | 211938580 | 62430510 | 0.29457 | 20.06 | 166.55 | 22.6 | 9.9 |

## Matched compression-time ceilings

Best measured conventional level per group within the aggregate Padat balanced encoding time.

| Group | Padat seconds | Padat bytes | Best eligible codec | Codec seconds | Codec bytes |
|---|---:|---:|---|---:|---:|
| ungrouped | 11.1089 | 63329003 | padat-trial word-key5-hash19-depth12 | 11.0557 | 62336078 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-trial | word-key5-hash19 | 62746953 | 9.6153 | 1.2407 |
| ungrouped | padat-trial | word-key5-hash19-depth5 | 63324893 | 8.5043 | 1.3185 |
| ungrouped | padat-trial | word-key5-hash19-depth12 | 62336078 | 11.0557 | 1.2896 |
| ungrouped | padat-trial | word-key5-hash19-window768 | 62430510 | 10.0763 | 1.2136 |
