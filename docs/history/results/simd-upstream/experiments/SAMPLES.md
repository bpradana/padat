# SIMD upstream raw-sample summaries

Corpus rows aggregate per-file median elapsed times. Files with fewer than five trials in either direction are excluded from that row. See the research report for expected corpus sizes.

## heldout

| Toolchain | Build | Files with ≥5 trials | Stored ratio | Encode MiB/s | Decode MiB/s | Max median RSS enc/dec, MiB |
|---|---|---:|---:|---:|---:|---:|
| dec10 | bucket | 42/42 | 23.93% | 37.39 | 148.88 | 11.84/5.34 |
| dec10 | bucket-fingerprint-only | 42/42 | 23.93% | 37.43 | 148.44 | 11.84/5.34 |
| dec10 | flag | 42/42 | 23.93% | 37.09 | 146.88 | 11.84/5.34 |
| dec10 | rans | 42/42 | 23.93% | 37.34 | 131.70 | 11.72/5.34 |
| dec10 | rans-register-pack | 42/42 | 23.93% | 37.32 | 138.82 | 11.72/5.34 |

## In-memory tests

| Toolchain | Build | Benchmark | Trials | Median ns/op | Range ns/op |
|---|---|---|---:|---:|---:|
| dec10 | bucket | Bucket/Reject | 10 | 10.2 | 10.1–14.6 |
| dec10 | bucket | Bucket/Verify | 10 | 28.0 | 27.7–33.5 |
| dec10 | bucket | WordANS | 10 | 536939.0 | 532179.0–636036.0 |
| dec10 | bucket-fingerprint-only | Bucket/Reject | 10 | 10.1 | 10.0–10.3 |
| dec10 | bucket-fingerprint-only | Bucket/Verify | 10 | 26.8 | 26.6–27.1 |
| dec10 | bucket-fingerprint-only | WordANS | 10 | 544800.5 | 535195.0–655700.0 |
| dec10 | flag | Bucket/Reject | 10 | 9.5 | 9.4–10.2 |
| dec10 | flag | Bucket/Verify | 10 | 25.4 | 25.1–25.7 |
| dec10 | flag | WordANS | 10 | 539742.5 | 530150.0–547985.0 |
| dec10 | rans | Bucket/Reject | 10 | 9.4 | 9.4–9.7 |
| dec10 | rans | Bucket/Verify | 10 | 25.3 | 25.1–26.3 |
| dec10 | rans | WordANS | 10 | 1191381.0 | 1173944.0–1556044.0 |
| dec10 | rans-register-pack | Bucket/Reject | 10 | 9.6 | 9.4–11.1 |
| dec10 | rans-register-pack | Bucket/Verify | 10 | 25.5 | 25.3–26.8 |
| dec10 | rans-register-pack | WordANS | 10 | 885830.5 | 876533.0–948117.0 |

