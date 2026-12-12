# SIMD upstream raw-sample summaries

Corpus rows aggregate per-file median elapsed times. Files with fewer than five trials in either direction are excluded from that row. See the research report for expected corpus sizes.

## Fixed Webster archive

| Toolchain | Build | Runtime setting | Trials | Median wall, s | Range, s | MiB/s | Median RSS, MiB |
|---|---|---|---:|---:|---:|---:|---:|
| dec10 | bucket | avx2-off | 10 | 0.151 | 0.147–0.271 | 261.56 | 5.40 |
| dec10 | bucket | default | 10 | 0.152 | 0.149–0.182 | 260.13 | 5.34 |
| dec10 | combined | avx2-off | 10 | 0.157 | 0.150–0.279 | 251.08 | 5.47 |
| dec10 | combined | default | 10 | 0.177 | 0.173–0.276 | 223.74 | 5.34 |
| dec10 | flag | avx2-off | 10 | 0.156 | 0.149–0.272 | 253.97 | 5.34 |
| dec10 | flag | default | 10 | 0.154 | 0.149–0.308 | 257.18 | 5.34 |
| dec10 | rans | avx2-off | 10 | 0.154 | 0.150–0.280 | 256.72 | 5.41 |
| dec10 | rans | default | 10 | 0.175 | 0.173–0.183 | 225.33 | 5.47 |

