# SIMD upstream raw-sample summaries

Corpus rows aggregate per-file median elapsed times. Files with fewer than five trials in either direction are excluded from that row. See the research report for expected corpus sizes.

## Fixed Webster archive

| Toolchain | Build | Runtime setting | Trials | Median wall, s | Range, s | MiB/s | Median RSS, MiB |
|---|---|---|---:|---:|---:|---:|---:|
| dec10 | default | avx2-off | 10 | 0.158 | 0.150–0.206 | 249.56 | 5.40 |
| dec10 | default | default | 10 | 0.156 | 0.151–0.179 | 253.95 | 5.40 |
| dec10 | default | preempt-off | 10 | 0.156 | 0.149–0.205 | 253.81 | 5.40 |
| dec10 | default | sha-off | 10 | 0.225 | 0.221–0.236 | 176.08 | 5.40 |
| dec10 | default | sha-preempt-off | 10 | 0.232 | 0.222–0.278 | 170.29 | 5.40 |
| dec10 | default | xsavec-off | 10 | 0.156 | 0.152–0.174 | 252.69 | 5.40 |
| dec10 | flag | avx2-off | 10 | 0.155 | 0.149–0.246 | 255.05 | 5.46 |
| dec10 | flag | default | 10 | 0.164 | 0.153–0.203 | 241.41 | 5.46 |
| dec10 | flag | preempt-off | 10 | 0.157 | 0.151–0.186 | 251.26 | 5.34 |
| dec10 | flag | sha-off | 10 | 0.225 | 0.221–0.501 | 175.34 | 5.46 |
| dec10 | flag | sha-preempt-off | 10 | 0.223 | 0.221–0.249 | 177.55 | 5.34 |
| dec10 | flag | xsavec-off | 10 | 0.159 | 0.150–0.216 | 248.69 | 5.40 |
| dec10 | nosimdstable | avx2-off | 10 | 0.158 | 0.152–0.205 | 249.97 | 5.52 |
| dec10 | nosimdstable | default | 10 | 0.176 | 0.152–0.233 | 224.85 | 5.40 |
| dec10 | nosimdstable | preempt-off | 10 | 0.160 | 0.152–0.188 | 247.26 | 5.40 |
| dec10 | nosimdstable | sha-off | 10 | 0.229 | 0.222–0.472 | 172.88 | 5.52 |
| dec10 | nosimdstable | sha-preempt-off | 10 | 0.247 | 0.220–0.429 | 160.16 | 5.40 |
| dec10 | nosimdstable | xsavec-off | 10 | 0.174 | 0.153–0.229 | 227.72 | 5.52 |
| dec7 | default | avx2-off | 10 | 0.160 | 0.152–0.217 | 246.54 | 5.52 |
| dec7 | default | default | 10 | 0.155 | 0.152–0.159 | 254.62 | 5.52 |
| dec7 | default | preempt-off | 10 | 0.156 | 0.152–0.192 | 253.53 | 5.52 |
| dec7 | default | sha-off | 10 | 0.230 | 0.225–0.253 | 171.67 | 5.52 |
| dec7 | default | sha-preempt-off | 10 | 0.254 | 0.223–0.313 | 155.50 | 5.52 |
| dec7 | default | xsavec-off | 10 | 2.707 | 2.235–3.065 | 14.61 | 5.52 |
| dec7 | flag | avx2-off | 10 | 0.155 | 0.152–0.177 | 254.33 | 5.52 |
| dec7 | flag | default | 10 | 0.161 | 0.152–0.184 | 245.68 | 5.52 |
| dec7 | flag | preempt-off | 10 | 0.156 | 0.151–0.226 | 254.11 | 5.52 |
| dec7 | flag | sha-off | 10 | 0.237 | 0.222–0.257 | 167.03 | 5.52 |
| dec7 | flag | sha-preempt-off | 10 | 0.249 | 0.225–0.310 | 158.62 | 5.52 |
| dec7 | flag | xsavec-off | 10 | 2.719 | 2.284–2.856 | 14.54 | 5.52 |
| dec7 | nosimdstable | avx2-off | 10 | 0.154 | 0.151–0.233 | 256.48 | 5.52 |
| dec7 | nosimdstable | default | 10 | 0.158 | 0.151–0.228 | 250.54 | 5.52 |
| dec7 | nosimdstable | preempt-off | 10 | 0.154 | 0.152–0.157 | 256.67 | 5.52 |
| dec7 | nosimdstable | sha-off | 10 | 0.239 | 0.225–0.275 | 165.41 | 5.52 |
| dec7 | nosimdstable | sha-preempt-off | 10 | 0.232 | 0.222–0.281 | 170.22 | 5.52 |
| dec7 | nosimdstable | xsavec-off | 10 | 0.156 | 0.152–0.187 | 252.91 | 5.52 |
| go1274 | default | avx2-off | 10 | 0.172 | 0.164–0.209 | 229.21 | 5.51 |
| go1274 | default | default | 10 | 0.161 | 0.156–0.285 | 246.20 | 5.51 |
| go1274 | default | preempt-off | 10 | 0.162 | 0.157–0.192 | 244.60 | 5.51 |
| go1274 | default | sha-off | 10 | 0.236 | 0.227–0.371 | 167.88 | 5.51 |
| go1274 | default | sha-preempt-off | 10 | 0.246 | 0.227–0.293 | 160.98 | 5.51 |
| go1274 | flag | avx2-off | 10 | 2.697 | 1.998–3.026 | 14.66 | 5.51 |
| go1274 | flag | default | 10 | 2.702 | 2.352–2.903 | 14.64 | 5.51 |
| go1274 | flag | preempt-off | 10 | 0.187 | 0.164–0.241 | 211.68 | 5.51 |
| go1274 | flag | sha-off | 10 | 0.237 | 0.223–0.302 | 166.50 | 5.51 |
| go1274 | flag | sha-preempt-off | 10 | 0.234 | 0.224–0.286 | 168.84 | 5.51 |
| go1275 | default | avx2-off | 10 | 0.169 | 0.156–0.198 | 234.36 | 5.51 |
| go1275 | default | default | 10 | 0.164 | 0.159–0.187 | 240.90 | 5.51 |
| go1275 | default | preempt-off | 10 | 0.163 | 0.160–0.199 | 242.84 | 5.51 |
| go1275 | default | sha-off | 10 | 0.255 | 0.230–0.281 | 154.86 | 5.51 |
| go1275 | default | sha-preempt-off | 10 | 0.238 | 0.229–0.271 | 165.90 | 5.51 |
| go1275 | flag | avx2-off | 10 | 2.747 | 2.072–3.274 | 14.39 | 5.51 |
| go1275 | flag | default | 10 | 2.786 | 2.443–3.775 | 14.19 | 5.51 |
| go1275 | flag | preempt-off | 10 | 0.184 | 0.162–0.284 | 214.85 | 5.51 |
| go1275 | flag | sha-off | 10 | 0.238 | 0.224–0.366 | 166.21 | 5.51 |
| go1275 | flag | sha-preempt-off | 10 | 0.232 | 0.226–0.475 | 170.18 | 5.51 |
| nov | default | avx2-off | 10 | 0.157 | 0.152–0.171 | 252.14 | 5.33 |
| nov | default | default | 10 | 0.173 | 0.154–0.205 | 229.18 | 5.39 |
| nov | default | preempt-off | 10 | 0.159 | 0.154–0.214 | 248.33 | 5.33 |
| nov | default | sha-off | 10 | 0.231 | 0.222–0.312 | 171.29 | 5.46 |
| nov | default | sha-preempt-off | 10 | 0.232 | 0.222–0.256 | 170.30 | 5.33 |
| nov | default | xsavec-off | 10 | 0.159 | 0.153–0.214 | 248.43 | 5.39 |
| nov | flag | avx2-off | 10 | 0.162 | 0.152–0.228 | 244.67 | 5.46 |
| nov | flag | default | 10 | 0.160 | 0.154–0.176 | 247.08 | 5.39 |
| nov | flag | preempt-off | 10 | 0.157 | 0.150–0.208 | 251.87 | 5.33 |
| nov | flag | sha-off | 10 | 0.228 | 0.224–0.284 | 173.23 | 5.39 |
| nov | flag | sha-preempt-off | 10 | 0.238 | 0.222–0.267 | 166.13 | 5.33 |
| nov | flag | xsavec-off | 10 | 2.778 | 2.356–3.033 | 14.23 | 5.46 |
| nov | nosimdstable | avx2-off | 10 | 0.159 | 0.154–0.176 | 249.36 | 5.33 |
| nov | nosimdstable | default | 10 | 0.162 | 0.154–0.213 | 243.55 | 5.46 |
| nov | nosimdstable | preempt-off | 10 | 0.157 | 0.153–0.203 | 251.23 | 5.33 |
| nov | nosimdstable | sha-off | 10 | 0.239 | 0.227–0.318 | 165.50 | 5.46 |
| nov | nosimdstable | sha-preempt-off | 10 | 0.229 | 0.224–0.303 | 172.51 | 5.33 |
| nov | nosimdstable | xsavec-off | 10 | 0.157 | 0.152–0.185 | 251.55 | 5.33 |

## heldout

| Toolchain | Build | Files with ≥5 trials | Stored ratio | Encode MiB/s | Decode MiB/s | Max median RSS enc/dec, MiB |
|---|---|---:|---:|---:|---:|---:|
| dec10 | bucket | 42/42 | 23.93% | 33.78 | 136.35 | 11.84/5.34 |
| dec10 | combined | 42/42 | 23.93% | 34.32 | 122.34 | 11.72/5.34 |
| dec10 | default | 42/42 | 23.93% | 34.58 | 135.57 | 11.90/5.40 |
| dec10 | flag | 42/42 | 23.93% | 34.52 | 131.44 | 11.84/5.34 |
| dec10 | nosimdstable | 42/42 | 23.93% | 34.31 | 137.99 | 12.09/5.40 |
| dec10 | rans | 42/42 | 23.93% | 34.46 | 122.79 | 11.72/5.34 |
| dec7 | bucket | 42/42 | 23.93% | 34.47 | 136.66 | 11.83/5.39 |
| dec7 | combined | 42/42 | 23.93% | 34.09 | 123.31 | 11.83/5.52 |
| dec7 | default | 42/42 | 23.93% | 34.79 | 135.44 | 11.83/5.52 |
| dec7 | flag | 42/42 | 23.93% | 34.32 | 134.84 | 11.83/5.52 |
| dec7 | nosimdstable | 42/42 | 23.93% | 34.76 | 134.23 | 11.83/5.52 |
| dec7 | rans | 42/42 | 23.93% | 34.39 | 121.65 | 11.83/5.52 |
| go1274 | bucket | 42/42 | 23.93% | 21.44 | 134.23 | 12.07/5.51 |
| go1274 | combined | 42/42 | 23.93% | 20.94 | 122.48 | 11.95/5.51 |
| go1274 | default | 42/42 | 23.93% | 31.58 | 132.50 | 11.95/5.51 |
| go1274 | flag | 42/42 | 23.93% | 22.41 | 133.49 | 12.07/5.51 |
| go1274 | rans | 42/42 | 23.93% | 22.29 | 122.23 | 11.95/5.51 |
| go1275 | bucket | 42/42 | 23.93% | 21.68 | 129.67 | 12.07/5.51 |
| go1275 | combined | 42/42 | 23.93% | 20.38 | 103.40 | 11.95/5.51 |
| go1275 | default | 42/42 | 23.93% | 31.78 | 130.56 | 11.95/5.51 |
| go1275 | flag | 42/42 | 23.93% | 20.61 | 131.92 | 12.07/5.51 |
| go1275 | rans | 42/42 | 23.93% | 21.39 | 110.90 | 11.95/5.51 |
| nov | bucket | 42/42 | 23.93% | 34.26 | 134.10 | 11.71/5.33 |
| nov | combined | 42/42 | 23.93% | 34.43 | 120.34 | 11.71/5.34 |
| nov | default | 42/42 | 23.93% | 33.96 | 133.53 | 11.83/5.33 |
| nov | flag | 42/42 | 23.93% | 34.53 | 130.60 | 11.83/5.33 |
| nov | nosimdstable | 42/42 | 23.93% | 34.51 | 128.03 | 11.83/5.21 |
| nov | rans | 42/42 | 23.93% | 34.43 | 124.32 | 11.71/5.34 |

## silesia

| Toolchain | Build | Files with ≥5 trials | Stored ratio | Encode MiB/s | Decode MiB/s | Max median RSS enc/dec, MiB |
|---|---|---:|---:|---:|---:|---:|
| dec10 | bucket | 12/12 | 29.49% | 43.92 | 190.81 | 13.34/6.34 |
| dec10 | combined | 12/12 | 29.49% | 43.29 | 173.32 | 13.22/6.47 |
| dec10 | default | 12/12 | 29.49% | 44.25 | 219.79 | 13.40/6.27 |
| dec10 | flag | 12/12 | 29.49% | 43.94 | 205.01 | 13.46/6.21 |
| dec10 | nosimdstable | 12/12 | 29.49% | 43.38 | 214.24 | 13.63/6.40 |
| dec10 | rans | 12/12 | 29.49% | 43.68 | 180.88 | 13.22/6.34 |
| dec7 | bucket | 12/12 | 29.49% | 43.29 | 191.52 | 13.33/6.39 |
| dec7 | combined | 12/12 | 29.49% | 43.51 | 179.22 | 13.46/6.64 |
| dec7 | default | 12/12 | 29.49% | 43.28 | 197.36 | 13.45/6.39 |
| dec7 | flag | 12/12 | 29.49% | 43.26 | 199.37 | 13.45/6.52 |
| dec7 | nosimdstable | 12/12 | 29.49% | 43.13 | 188.16 | 13.58/6.39 |
| dec7 | rans | 12/12 | 29.49% | 43.40 | 166.37 | 13.46/6.52 |
| go1274 | bucket | 12/12 | 29.49% | 18.57 | 42.49 | 13.32/6.51 |
| go1274 | combined | 12/12 | 29.49% | 18.23 | 35.54 | 13.20/6.51 |
| go1274 | default | 12/12 | 29.49% | 38.61 | 190.27 | 13.45/6.51 |
| go1274 | flag | 12/12 | 29.49% | 21.49 | 38.77 | 13.32/6.51 |
| go1274 | rans | 12/12 | 29.49% | 21.39 | 33.68 | 13.32/6.51 |
| go1275 | bucket | 12/12 | 29.49% | 18.60 | 39.80 | 13.32/6.51 |
| go1275 | combined | 12/12 | 29.49% | 18.78 | 36.59 | 13.57/6.51 |
| go1275 | default | 12/12 | 29.49% | 38.41 | 208.96 | 13.45/6.51 |
| go1275 | flag | 12/12 | 29.49% | 20.82 | 40.66 | 13.57/6.51 |
| go1275 | rans | 12/12 | 29.49% | 21.26 | 34.70 | 13.45/6.51 |
| nov | bucket | 12/12 | 29.49% | 43.35 | 212.47 | 13.21/6.21 |
| nov | combined | 12/12 | 29.49% | 43.24 | 166.43 | 13.34/6.21 |
| nov | default | 12/12 | 29.49% | 43.02 | 208.47 | 13.46/6.33 |
| nov | flag | 12/12 | 29.49% | 42.32 | 199.34 | 13.33/6.33 |
| nov | nosimdstable | 12/12 | 29.49% | 43.76 | 215.12 | 13.33/6.33 |
| nov | rans | 12/12 | 29.49% | 42.86 | 166.91 | 13.21/6.34 |

## In-memory tests

| Toolchain | Build | Benchmark | Trials | Median ns/op | Range ns/op |
|---|---|---|---:|---:|---:|
| dec10 | bucket | Bucket/Reject | 10 | 10.7 | 10.5–14.1 |
| dec10 | bucket | Bucket/Verify | 10 | 28.7 | 28.2–40.9 |
| dec10 | combined | Bucket/Reject | 10 | 10.8 | 10.4–23.7 |
| dec10 | combined | Bucket/Verify | 10 | 29.0 | 28.5–29.7 |
| dec10 | combined | WordANS | 10 | 1245447.0 | 1221886.0–1284725.0 |
| dec10 | default | Bucket/Reject | 10 | 9.9 | 9.7–14.6 |
| dec10 | default | Bucket/Verify | 10 | 26.7 | 25.6–37.0 |
| dec10 | default | SHA/SHA256 | 10 | 41510314.0 | 40929742.0–58016625.0 |
| dec10 | default | SHA/ScalarFillThenSHA256 | 10 | 122101169.0 | 119420867.0–195879010.0 |
| dec10 | default | WordANS | 10 | 557015.0 | 543568.0–662266.0 |
| dec10 | flag | Bucket/Reject | 10 | 10.2 | 9.8–16.9 |
| dec10 | flag | Bucket/Verify | 10 | 31.7 | 26.1–41.5 |
| dec10 | flag | SHA/SHA256 | 10 | 43609063.5 | 41270279.0–55615106.0 |
| dec10 | flag | SHA/ScalarFillThenSHA256 | 10 | 122569833.0 | 120629738.0–169269539.0 |
| dec10 | flag | WordANS | 10 | 588019.5 | 548586.0–721396.0 |
| dec10 | nosimdstable | Bucket/Reject | 10 | 10.0 | 9.5–15.9 |
| dec10 | nosimdstable | Bucket/Verify | 10 | 27.0 | 26.4–54.4 |
| dec10 | nosimdstable | SHA/SHA256 | 10 | 42637317.0 | 41083146.0–50995288.0 |
| dec10 | nosimdstable | SHA/ScalarFillThenSHA256 | 10 | 125460481.0 | 121023068.0–147835021.0 |
| dec10 | nosimdstable | WordANS | 10 | 564823.0 | 551668.0–785785.0 |
| dec10 | rans | WordANS | 10 | 1225702.0 | 1208633.0–1277470.0 |
| dec7 | bucket | Bucket/Reject | 10 | 10.6 | 10.4–14.5 |
| dec7 | bucket | Bucket/Verify | 10 | 28.8 | 28.3–53.7 |
| dec7 | combined | Bucket/Reject | 10 | 10.8 | 10.3–12.7 |
| dec7 | combined | Bucket/Verify | 10 | 29.2 | 28.2–49.0 |
| dec7 | combined | WordANS | 10 | 1237670.0 | 1204371.0–1292584.0 |
| dec7 | default | Bucket/Reject | 10 | 9.9 | 9.6–10.6 |
| dec7 | default | Bucket/Verify | 10 | 26.6 | 25.8–31.8 |
| dec7 | default | SHA/SHA256 | 10 | 42471980.0 | 40731204.0–56349892.0 |
| dec7 | default | SHA/ScalarFillThenSHA256 | 10 | 122724261.0 | 119500784.0–145030632.0 |
| dec7 | default | WordANS | 10 | 560647.0 | 552700.0–624038.0 |
| dec7 | flag | Bucket/Reject | 10 | 9.7 | 9.5–10.8 |
| dec7 | flag | Bucket/Verify | 10 | 26.4 | 25.8–36.0 |
| dec7 | flag | SHA/SHA256 | 10 | 42020864.0 | 41050030.0–44796713.0 |
| dec7 | flag | SHA/ScalarFillThenSHA256 | 10 | 124801585.5 | 120999552.0–162750220.0 |
| dec7 | flag | WordANS | 10 | 563601.5 | 543874.0–728055.0 |
| dec7 | nosimdstable | Bucket/Reject | 10 | 9.8 | 9.7–12.1 |
| dec7 | nosimdstable | Bucket/Verify | 10 | 26.4 | 25.9–34.1 |
| dec7 | nosimdstable | SHA/SHA256 | 10 | 42290337.0 | 40811589.0–73893026.0 |
| dec7 | nosimdstable | SHA/ScalarFillThenSHA256 | 10 | 123602580.5 | 120385245.0–152688741.0 |
| dec7 | nosimdstable | WordANS | 10 | 558899.5 | 548353.0–691214.0 |
| dec7 | rans | WordANS | 10 | 1285872.0 | 1206220.0–1680929.0 |
| go1274 | bucket | Bucket/Reject | 10 | 133.8 | 114.6–146.8 |
| go1274 | bucket | Bucket/Verify | 10 | 116.9 | 100.7–133.2 |
| go1274 | combined | Bucket/Reject | 10 | 135.5 | 112.8–146.0 |
| go1274 | combined | Bucket/Verify | 10 | 124.0 | 101.2–147.3 |
| go1274 | combined | WordANS | 10 | 1239387.0 | 1221907.0–1415310.0 |
| go1274 | default | Bucket/Reject | 10 | 16.3 | 15.8–16.9 |
| go1274 | default | Bucket/Verify | 10 | 29.5 | 29.0–37.4 |
| go1274 | default | SHA/SHA256 | 10 | 42757460.5 | 41088946.0–55956226.0 |
| go1274 | default | SHA/ScalarFillThenSHA256 | 10 | 123594963.0 | 119526679.0–174221411.0 |
| go1274 | default | WordANS | 10 | 651893.0 | 628931.0–1003274.0 |
| go1274 | flag | Bucket/Reject | 10 | 16.3 | 15.8–26.5 |
| go1274 | flag | Bucket/Verify | 10 | 30.0 | 29.2–35.3 |
| go1274 | flag | SHA/SHA256 | 10 | 43013523.5 | 40578731.0–46978196.0 |
| go1274 | flag | SHA/ScalarFillThenSHA256 | 10 | 4718563645.5 | 4617070349.0–5121740339.0 |
| go1274 | flag | WordANS | 10 | 576149.5 | 563358.0–749652.0 |
| go1274 | rans | WordANS | 10 | 1276670.5 | 1229457.0–2238750.0 |
| go1275 | bucket | Bucket/Reject | 10 | 134.5 | 123.3–148.7 |
| go1275 | bucket | Bucket/Verify | 10 | 111.9 | 102.3–132.3 |
| go1275 | combined | Bucket/Reject | 10 | 132.7 | 105.3–150.4 |
| go1275 | combined | Bucket/Verify | 10 | 133.3 | 108.6–199.8 |
| go1275 | combined | WordANS | 10 | 1267011.5 | 1203976.0–2476460.0 |
| go1275 | default | Bucket/Reject | 10 | 16.2 | 15.9–21.5 |
| go1275 | default | Bucket/Verify | 10 | 29.2 | 28.7–55.8 |
| go1275 | default | SHA/SHA256 | 10 | 41721081.0 | 40660432.0–53969148.0 |
| go1275 | default | SHA/ScalarFillThenSHA256 | 10 | 122102549.0 | 120767911.0–141668912.0 |
| go1275 | default | WordANS | 10 | 662457.5 | 632500.0–805965.0 |
| go1275 | flag | Bucket/Reject | 10 | 16.0 | 15.6–17.0 |
| go1275 | flag | Bucket/Verify | 10 | 29.4 | 28.6–34.9 |
| go1275 | flag | SHA/SHA256 | 10 | 42431112.5 | 41298303.0–43848397.0 |
| go1275 | flag | SHA/ScalarFillThenSHA256 | 10 | 4665143851.5 | 4592745629.0–5205377958.0 |
| go1275 | flag | WordANS | 10 | 580799.0 | 560334.0–711051.0 |
| go1275 | rans | WordANS | 10 | 1246984.5 | 1236261.0–1403222.0 |
| nov | bucket | Bucket/Reject | 10 | 10.7 | 10.4–13.5 |
| nov | bucket | Bucket/Verify | 10 | 29.3 | 28.4–35.9 |
| nov | combined | Bucket/Reject | 10 | 10.6 | 10.3–15.4 |
| nov | combined | Bucket/Verify | 10 | 29.6 | 28.6–44.4 |
| nov | combined | WordANS | 10 | 1266678.5 | 1201506.0–1744241.0 |
| nov | default | Bucket/Reject | 10 | 9.7 | 9.6–10.1 |
| nov | default | Bucket/Verify | 10 | 26.1 | 25.7–32.1 |
| nov | default | SHA/SHA256 | 10 | 41447362.0 | 40766506.0–42027323.0 |
| nov | default | SHA/ScalarFillThenSHA256 | 10 | 123257164.5 | 118844177.0–139368088.0 |
| nov | default | WordANS | 10 | 559237.5 | 543606.0–589635.0 |
| nov | flag | Bucket/Reject | 10 | 10.0 | 9.5–11.5 |
| nov | flag | Bucket/Verify | 10 | 26.6 | 26.0–32.7 |
| nov | flag | SHA/SHA256 | 10 | 42147745.0 | 40962221.0–61345866.0 |
| nov | flag | SHA/ScalarFillThenSHA256 | 10 | 121963718.0 | 119497035.0–143306764.0 |
| nov | flag | WordANS | 10 | 609757.0 | 547335.0–700419.0 |
| nov | nosimdstable | Bucket/Reject | 10 | 9.9 | 9.4–12.3 |
| nov | nosimdstable | Bucket/Verify | 10 | 26.6 | 25.8–28.6 |
| nov | nosimdstable | SHA/SHA256 | 10 | 42661743.5 | 40299759.0–46828488.0 |
| nov | nosimdstable | SHA/ScalarFillThenSHA256 | 10 | 123065473.5 | 120548174.0–151259576.0 |
| nov | nosimdstable | WordANS | 10 | 557485.0 | 547961.0–697141.0 |
| nov | rans | WordANS | 10 | 1238530.0 | 1208015.0–1726542.0 |

