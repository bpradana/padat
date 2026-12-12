# Benchmark results

2 run(s) per file and setting with up to 1 concurrent file jobs. Times include process startup and file I/O. Ratios are compressed bytes divided by original bytes. Every output passed byte comparison and SHA-256 verification.

Native container format is PADT v1.

| Group | Codec | Setting | Original | Stored | Ratio | Encode MiB/s | Decode MiB/s | Peak encode MiB | Peak decode MiB |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| ungrouped | padat | default-segments | 32760234 | 12668302 | 0.38670 | 24.68 | 162.48 | 21.7 | 9.2 |
| ungrouped | padat-trial | 128KiB | 32760234 | 12720132 | 0.38828 | 23.04 | 130.72 | 20.2 | 9.2 |
| ungrouped | padat-trial | 384KiB | 32760234 | 12656615 | 0.38634 | 25.07 | 170.47 | 23.1 | 9.2 |
| ungrouped | padat-trial | fixed | 32760234 | 12668302 | 0.38670 | 23.97 | 164.72 | 21.9 | 9.2 |
| ungrouped | padat-trial | adaptive-depth | 32760234 | 12713021 | 0.38806 | 25.72 | 162.21 | 22.0 | 9.2 |

## Size, encode time and decode time frontier

A setting is on the frontier if no other measured setting in the group is at least as good in every dimension and better in one.

| Group | Codec | Setting | Stored bytes | Encode s | Decode s |
|---|---|---|---:|---:|---:|
| ungrouped | padat-trial | 384KiB | 12656615 | 1.2460 | 0.1833 |
| ungrouped | padat-trial | adaptive-depth | 12713021 | 1.2147 | 0.1926 |
