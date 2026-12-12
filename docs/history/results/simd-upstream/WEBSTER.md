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

