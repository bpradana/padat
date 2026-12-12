# SIMD upstream raw-sample summaries

Corpus rows aggregate per-file median elapsed times. Files with fewer than five trials in either direction are excluded from that row. See the research report for expected corpus sizes.

## Fixed Webster archive

| Toolchain | Build | Runtime setting | Trials | Median wall, s | Range, s | MiB/s | Median RSS, MiB |
|---|---|---|---:|---:|---:|---:|---:|
| dec10 | default | default | 10 | 0.152 | 0.148–0.164 | 260.44 | 5.40 |
| dec10 | default | xsavec-off | 10 | 0.152 | 0.149–0.206 | 259.79 | 5.40 |
| dec10 | flag | default | 10 | 0.152 | 0.150–0.285 | 260.83 | 5.46 |
| dec10 | flag | xsavec-off | 10 | 0.151 | 0.149–0.157 | 261.97 | 5.46 |
| pre-fallback | default | default | 10 | 0.155 | 0.150–0.265 | 255.80 | 5.40 |
| pre-fallback | default | xsavec-off | 10 | 2.682 | 1.828–2.786 | 14.74 | 5.40 |
| pre-fallback | flag | default | 10 | 0.156 | 0.151–0.197 | 254.20 | 5.40 |
| pre-fallback | flag | xsavec-off | 10 | 2.485 | 1.777–3.035 | 15.91 | 5.40 |

