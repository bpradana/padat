# Compression density research

PADT v3 uses offset-aware parsing and clustered literal coding in balanced mode. The quality modes compare a new suffix-based block transform with dictionary frames. The priced parser learns lane costs from an initial parse and refines the search. Frame CRC-32C and whole-member SHA-256 are mandatory.

## Control and method

The frozen PADT v2 source is revision [143cb02](https://github.com/bpradana/padat/commit/143cb02594e11488a3ed6475aa765543e554fbd7). The control and candidate use Go 1.27.4, a scalar AMD64 build, and a single worker. The control replay reproduced all 62,509,424 compressed Silesia bytes. Use the controls paired with each trial for throughput and RSS comparisons. [Frozen source](results/density/control-source.tar.gz) · [Replay measurements](results/density/control.json)

The final CLI matrix uses three repetitions per file and build on one pinned CPU. Codec order rotates across files. Timing includes file I/O and startup. Peak RSS is the maximum process peak. Each trial compares restored bytes with the input and independently verifies SHA-256. [Current benchmark records](BENCHMARKS.md)

## Oracle and opportunity

The oracle used the first 1 MiB from each of the twelve Silesia files, so every file has equal weight. Denser four-byte chains queried up to 64 links within a 1 MiB history window. The priced search retained the longest and nearest matches in four distance bands and explicitly checked recent distances. It used bounded match edges and kept one best state per byte position, with a maximum match edge of 512 bytes. Every column represents a verified archive. The mixed oracle uses both LZ and the original cyclic block transform. [Oracle measurements](results/density/oracle.json) · [Frozen harness](results/density/oracle-harness.tar.gz)

| Oracle on 12 MiB | Serialized bytes | Stored |
|---|---:|---:|
| Balanced PADT v2 | 4,696,282 | 37.32% |
| Dense greedy candidates | 4,585,822 | 36.44% |
| Priced path | 4,436,867 | 35.26% |
| Repriced path | 4,427,487 | 35.19% |
| Block sorting competes with balanced | 4,416,426 | 35.10% |
| Smallest complete frame across all choices | 4,314,913 | **34.29%** |

Expanded discovery recovered 110,460 bytes. The first priced pass recovered another 148,955 bytes against dense greedy. Repricing recovered 9,380 more. Choosing the best complete frame saved 381,369 bytes or 8.12% against the control. These are attainable results for the tested excerpts and candidate sets. The search leaves room for more candidates, more retained parse states, and other models.

A separate discovery ablation used 128 KiB excerpts and an 8 KiB history. The full-window traversal checked every indexed position with the selected four-byte prefix within that window. It still retained a bounded set of edges and one priced path state. Compared with the 64-probe cap, exhaustive discovery saved 1,112 bytes for dense greedy and 530 for the first priced pass. After selecting the best transform or dictionary frame, it saved only another 10 bytes on this sample. [64-probe results](results/density/oracle-window-64.json) · [Full-window results](results/density/oracle-window-8192.json)

The table covers the sampled dictionary frames. The symbol costs are measured per block before model overhead. Distance classes are conditioned on literal count clamped to 15. Literals are conditioned on the preceding reconstructed high nibble.

| Lane | Stored payload bytes | Model bytes within payload | Lane envelope bytes | Order-zero bits | Conditional bits |
|---|---:|---:|---:|---:|---:|
| Packed commands and extensions | 514,418 | 8,640 | 252 | 4,036,039 | 4,036,039 |
| Literals | 1,767,990 | 7,311 | 244 | 14,067,607 | 13,391,218 |
| Distance classes | 319,716 | 2,276 | 237 | 2,535,217 | 2,483,326 |
| Raw distance bits | 1,103,646 | 0 | 158 | 8,829,168 | 8,829,168 |

The idealized literal saving was about 84.5 thousand bytes. Conditioning the distance-class alphabet offered only about 6.5 thousand bytes before model overhead. Raw distance bits were a larger expense, motivating relative and phrase-position references. Frame and lane envelopes explain little of the stored size. [Raw lane totals](results/density/oracle.json)

## Architecture experiments

The screening runs use paired controls and generally two samples per file. They compare complete frames, including metadata and integrity checks.

| Hypothesis | Silesia stored | Decision |
|---|---:|---|
| Price distant matches and recent distances during streaming lookup | 29.21% | Encoded at 27.36 versus 33.13 MiB/s. Simplified the scoring path. [Trial](results/density/price-silesia.md) |
| Use cheaper scores and a bounded lazy probe | 29.27% | Saved 477,567 bytes at 32.42 versus 33.78 MiB/s encoding. Kept in balanced. [Trial](results/density/lite-silesia.md) |
| Group literals using the preceding reconstructed byte | 29.30% | Saved 415,640 bytes at 29.80 versus 31.71 MiB/s encoding. Kept with serialized lane-size selection. [Trial](results/density/context-silesia.md) |
| Encode offsets relative to the previous distance | 29.48% | Saved 36,035 bytes, concentrated in one file, with slower encoding. Rejected. [Trial](results/density/distance-silesia.md) |
| Add a second phrase index keyed by the preceding four output bytes | 29.43% | Saved 135,519 bytes. Extra decoder maintenance and wire complexity bought little density. Rejected. [Trial](results/density/phrase-silesia.md) |
| Shuffle planes and try modular delta, XOR, or second-order delta before LZ | 29.35% | Nearly all of the 305,747-byte saving came from mr. Compute and RSS rose, and sao did not shrink. Kept the simpler numerical model. [Trial](results/density/predictlz-silesia.md) |
| Use induced suffix sorting broadly at 256 KiB | 28.31% | Stored 2.51 MB fewer bytes but encoded at 9.18 MiB/s and decoded at 59.21 MiB/s. Kept block sorting in the quality modes. [Trial](results/density/suffix-silesia.md) |
| Increase the block limit to 1 MiB and condition MTF ranks | **26.85%** | Cleared the density target experimentally, at 8.19/30.01 MiB/s and 71.8/30.3 MiB peak RSS. Kept outside balanced. [Trial](results/density/rank-silesia.md) |

At the same 1 MiB block limit, rank conditioning reduced storage from 58,402,222 to 56,895,747 bytes on full Silesia. The rank-conditioned build encoded at 8.38 versus 9.34 MiB/s and decoded at 30.70 versus 40.23 MiB/s in the single-repeat ablation. The added rank model accounted for 1,506,475 bytes of the reduction and incurred a substantial decoder cost. [Rank-model ablation](results/density/rank-ablation.md)

The prototype snapshots are patches against the frozen source. They preserve rejected experiments separately from the shipping codec. [Prototype patches](results/density/prototypes.tar.gz)

The chosen suffix transform uses induced sorting and reusable per-level arrays. The decoder consumes context-grouped ranks inside the move-to-front loop and reuses the last-column and occurrence-link buffers. The dictionary executor also selects each clustered literal from its group during restoration.

## Balanced results

PADT v3 saved **898,695 bytes** on full Silesia, taking 29.49% to **29.07%**. Against the same-session control, encoding fell 9.2% and decoding fell 2.3%. Peak encode RSS rose 2.5 MiB. Both ordinary RSS targets passed. Density and throughput targets remain open in balanced mode.

| Silesia setting | Stored | Encode MiB/s | Decode MiB/s | Peak encode / decode RSS |
|---|---:|---:|---:|---:|
| PADT v2 paired control | 29.49% | 33.39 | 185.62 | 13.9 / 9.2 MiB |
| **PADT v3 balanced** | **29.07%** | **30.32** | **181.30** | **16.4 / 9.2 MiB** |
| Zstandard 8, serial, 1 MiB window | 29.57% | 47.15 | 558.13 | 9.2 / 9.2 MiB |
| klauspost better, 1 MiB window | 31.01% | 76.43 | 421.33 | 11.0 / 9.2 MiB |
| Brotli 6, 128 KiB window | 29.37% | 29.98 | 222.02 | 9.2 / 9.2 MiB |
| XZ 2, 16 MiB workspace limit | 26.95% | 9.63 | 79.62 | 9.4 / 9.2 MiB |

Padat is on the measured five-dimensional Silesia frontier. It trades decoder throughput and memory for smaller archives than the listed Zstandard, klauspost, and Brotli settings. XZ is denser at lower throughput. [Full comparison](results/density/final-silesia.md) · [Per-file results](results/density/silesia-per-file.md) · [Pareto plot](results/density/silesia-pareto.png)

Across 42 held-out files, PADT v3 saved 102,230 bytes against the control and encoded at 26.02 versus 28.20 MiB/s. Telemetry storage fell from 17.51% to 16.26%. The reserved eight-file corpus saved 11,687 bytes. Its NDJSON fixture improved from 16.32% to 14.87% with nearly flat encoding throughput. Scientific fixtures retained their archive sizes. The reserved sensor image had the smallest measured archive, and the floating-point fixture held a density and decode trade-off against XZ. [Held-out results](results/density/final-heldout.md) · [Reserved results](results/density/final-reserved.md) · [Reserved per-file frontier](results/density/reserved-per-file.md)

On seven 512 KiB interior excerpts, balanced stored 31.99%, high stored 29.40%, and extreme stored 26.75%. Extreme measured 0.96 MiB/s encoding and 21.27 MiB/s decoding. [Quality-mode samples](results/density/quality-samples.md)

The full-corpus quality sweep uses one repetition per file, so its figures have less timing precision than the balanced matrix. High stored **28.67%** at 10.68/110.03 MiB/s and 56.6/11.4 MiB RSS. Extreme stored **25.50%** at 0.75/41.51 MiB/s and 189.9/16.2 MiB RSS. Extreme saved 8,471,866 bytes relative to the frozen balanced build and cleared the ordinary density target in its own mode. Its peak RSS also illustrates the difference between encoder workspace admission estimates and process high-water memory. [Full quality sweep](results/density/quality-full.md) · [Quality-mode Pareto plot](results/density/quality-pareto.png)

## Profiles and variability

Summed like-numbered file samples put v3 at 29.98–30.66 MiB/s encoding and 169.80–185.21 MiB/s decoding. The paired control ranged from 32.99–33.80 and 125.63–209.59 MiB/s. The headline uses the per-file medians. The control decode run is especially variable.

Independent in-memory profiles used a 32.8 MB sample made from dickens, mr, sao, and xml. The v3 encoder spent 76.1% of sampled CPU time in matching, including both lookup paths and insertion. In the decoder, dictionary execution was 78.4% inclusive. The new literal consumer used 20.1% of decoder samples, word rANS 19.3% inclusive, and SHA-NI 11.4%. Median allocation traffic rose from 11.54 MB to 14.55 MB per encode and from 2.74 MB to 3.66 MB per decode on this sample. [Control encode](results/density/control-EncodeCorpus.txt) · [Control decode](results/density/control-DecodeArchive.txt) · [PADT v3 encode](results/density/current-EncodeCorpus.txt) · [PADT v3 decode](results/density/current-DecodeArchive.txt)

An alternate literal consumer kept integer cursors for the four groups instead of reslicing them. Its median mixed-input decode was 145.8 ms against 147.4 ms for the selected loop, and one alternate repetition rose to 330.4 ms. The small median change and identical allocation counts did not justify the replacement. [Literal-consumer ablation](results/density/literal-cursor-ablation.txt)

Go unit and property tests, vet, race detection, and six fuzz targets passed. The suite also passed on the Go 1.25.5 module minimum. [Go 1.25.5 test](results/density/minimum-go-test.txt) Both balanced and high archives matched across Linux AMD64, ARM64, and 386. The latter two ran under emulation for correctness. The PADT v3 decoder rejected archives from the frozen PADT v2 build. [Verification log](results/density/verification.txt)

## Streaming and limits

The 2 GiB mixed stream restored exactly at one worker and took 10.01 seconds to encode and 4.62 seconds to decode including pipe I/O. The child RSS high-water field was 16.2 MiB in each direction. The first compressed header byte arrived after 4.54 ms and the first decoded byte after 4.65 ms. On the 128 MiB mixed fixture, median encoding at 1, 2, 4, and 8 requested workers was 222.2, 215.1, 195.3, and 203.6 MiB/s. Workspace admission can reduce the realized count. Match discovery remains ordered, and group-local matching and parallel decode remain open research. [Long stream](results/density/stream-2GiB.json) · [Scaling samples](results/density/worker-scaling.json)

A follow-up used the existing independent-frame encoder path to test parallel match discovery without a wire change. On the same 128 MiB fixture, median encoding rose from 207.5 MiB/s at one requested worker to 330.1, 359.6, and 408.9 MiB/s at two, four, and eight. Linked mode reached 237.9, 215.1, 217.2, and 210.8 MiB/s in the paired runs. Independent frames added 18,128 stored bytes, about 0.11% of the linked archive. Peak independent encode RSS reached 26.8 MiB with eight requested workers. This is a mixed-stream result, and independently linked groups remain open work. [Frame-history and worker ablation](results/density/frame-history-scaling.json)

The checksum and digest policy stays active throughout the benchmark. For a 256 KiB buffer, median CRC-32C and SHA-256 times were 11.2 and 161.1 µs. [Integrity microbenchmark](results/density/integrity.txt) The previously observed toolchain interaction between experimental SIMD and SHA-NI is a separate experiment. [Integrity and SIMD findings](results/simd/README.md)

The next high-value direction is applying the priced search to selected ambiguous regions. A local budget could recover some of the oracle gain without paying for every input byte. Block sorting's density gain also warrants a separate look at inverse locality and cheaper region selection.

## Reproduce

Use Go 1.27.4, a permitted Linux CPU, Python, Matplotlib, and the reference executables. The reserved corpus uses disjoint Go toolchain files and deterministic synthetic inputs that include floating-point special bit patterns.

```sh
scripts/prepare-datasets.sh datasets
scripts/generate-optimization-data.py datasets/telemetry
scripts/reproduce-density.sh datasets results/density-local 2
```

Set PADAT_DENSITY_PROTOTYPES=1 to rebuild the archived trials, PADAT_DENSITY_QUALITY_FULL=1 to run the slow full-corpus quality sweep, or PADAT_DENSITY_STREAMING=1 to run the stream and scaling probes.
