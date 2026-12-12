# SIMD upstream raw-sample summaries

Corpus rows aggregate per-file median elapsed times. Files with fewer than five trials in either direction are excluded from that row. See the research report for expected corpus sizes.

## Fixed Webster archive

| Toolchain | Build | Runtime setting | Trials | Median wall, s | Range, s | MiB/s | Median RSS, MiB |
|---|---|---|---:|---:|---:|---:|---:|
| dec10 | flag | default | 10 | 0.166 | 0.154–0.316 | 238.63 | 5.46 |
| dec10 | flag | xsavec-off | 10 | 0.153 | 0.151–0.216 | 258.27 | 5.34 |
| pre-restore | flag | default | 10 | 0.161 | 0.152–0.276 | 245.15 | 5.40 |
| pre-restore | flag | xsavec-off | 10 | 2.575 | 2.022–2.816 | 15.35 | 5.40 |

