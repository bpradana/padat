# Experiment log

Entries are chronological and retain the format, configuration, and measurements used at the time. The [benchmark index](BENCHMARKS.md) identifies the latest comparable run.

## Baseline

The previous encoder spent much of its work choosing among fixed-grid generative edges. EVC v1 balanced stored 60.84% of Silesia; bzip2 level 9 stored 25.72% in the historical matrix. The checked-in baseline includes the original source and a three-sample, single-CPU rerun of the entropy-matched greedy, beam, and evolutionary variants across the original 47 files. [EVC v1 records](results/evc-v1/README.md)

## 1. Dictionary matching and split models

**Hypothesis.** Dense byte-aligned LZ matching with bounded hash chains, a sliding window, and classes for distances can replace most expensive generative searches. Separate stream models should capture different distributions for lengths, letters, and offsets.

The first Padat dictionary implementation stored 43.99% in balanced mode and 41.66% in extreme mode on the three Silesia development files. The latter took about twice as long per byte as high mode and made a small additional improvement. The redesigned presets keep greedy and lazy parsing on the cheaper paths, and use dynamic programming in extreme or by explicit selection. [Initial PADT v1 prototype](results/lz-initial.md)

In the later repeated ablation on the same files, unwrapped dictionary lanes stored 62.31% and the LZ+rANS variant stored 44.10%. Disabling history cost 102,726 bytes against the 9,374,691-byte adaptive baseline. Disabling recent distances cost 5,010 bytes and keeps the same format support. Dynamic programming in the otherwise balanced configuration saved 74,613 bytes, with 5.46 MiB/s versus 12.84 MiB/s for the measured balanced path. The context-model trial produced identical stored bytes on these files and the four generated development inputs. It remains opt-in. [Repeated ablation](results/padt-v1/ablation.md)

## 2. Profile-guided work reduction

**Hypothesis.** Cutting match-index work and transient allocations will improve throughput without changing the decoder or removing the useful representations.

In the initial balanced profile on Silesia `xml`, dictionary lookup accounted for 65.2% of sampled CPU and packing broad byte ranges accounted for 49.9% of allocated bytes. The revised encoder keeps byte packing for narrow alphabets, reuses lane buffers, and samples the oldest history while densely indexing the recent tail.

The pinned 5,345,280-byte encode benchmark used three samples per implementation. Median throughput increased from 43.62 to 62.07 MB/s. Median allocated bytes per operation decreased from 43,263,299 to 13,434,668, and allocation calls from 2,589 to 684. Median optimized decode throughput on this file was 262.56 MB/s. Stride four is a faster option on the three development files, while the default stride two stored 11,718 fewer bytes in that test. [Initial profile](results/padt-v1/profile-initial.txt) · [Revised profile](results/padt-v1/profile-optimized.txt)

## 3. Block sorting and prediction

**Hypothesis.** Sort rotations where repetition and conditional source structure make the transform cheaper than dictionary lanes. For numerical data, try byte planes and per-plane residuals before paying for a more general model.

The initial sorting trial on the three development files reduced extreme from 41.66% to 37.56%, with lower throughput. In the repeated trial after adding prediction, sorting reduced extreme from 39.85% to 37.56%. The block sorter alone achieved 38.16% with 4.17 MiB/s, versus 1.24 MiB/s for all extreme trials. This justified a small sample gate for high and a larger trial for extreme. Disabling prediction increased balanced from 41.54% to 44.10%. The explicit planes-only strategy stored 57.52%, which supports competing predictors within the adaptive encoder. [Initial transform ablation](results/dictionary-development.md) · [Repeated ablation](results/padt-v1/ablation.md) · [Numerical ablation](results/padt-v1/numerical.md)

## 4. ZPAQ reference

**Hypothesis.** A high-ratio context compressor offers a reference for the remaining room between Padat's current simple models and more expensive probability modeling.

On the two independent text files, Padat extreme stored 25.22%. ZPAQ methods 3 and 5 stored 22.41% and 19.37%. Method 5 decoded at 0.28 MiB/s and Padat extreme at 18.40 MiB/s on that subset. The measured settings occupy different parts of the frontier. CMIX and NNCP were omitted from this experiment because their larger toolchain, memory, and runtime requirements would restrict the comparable repeated workload. [Research matrix](results/padt-v1/research.md)

## 5. Bit-plane screen

A 32 KiB symbol-cost screen compared byte planes with optional differences against bit shuffling followed by independent plane models. Each estimate includes zero-order entropy, a budget of two bytes per observed symbol, and seven bytes per lane. These are modeled costs, not measured archive sizes. Byte planes had the lower estimate on every screened sample, including the medical image at 22.36% versus 28.43% and WAV at 70.09% versus 96.50%. Bit planes multiply model overhead and add transposition work, so the current format keeps the cheaper byte-plane representation.

```sh
python3 scripts/probe-planes.py datasets
```

On the three numerical development fixtures, the measured balanced archive totals were 118,837 bytes with prediction and 152,779 without it. Extreme stored 120,478 bytes. Different block sizes and candidate budgets can make presets nonmonotonic on a particular workload. [Numerical results](results/padt-v1/numerical.md)

## 6. Held-out competition

The full Silesia balanced result fell to 30.95% stored from the 60.84% historical baseline. Extreme reached 26.94% and remained behind faster alternatives on the aggregate frontier. The independently sourced group reached 26.48% in balanced and 21.07% in extreme, with both settings dominated in the size and timing frontier. The best Padat-specific frontier gains are on the arithmetic, interleaved, and low-alphabet data. These results support keeping the adaptive dictionary engine and exact generators, with a lower priority on further increases to the extreme search budget. [Final results](BENCHMARKS.md)

## 7. Balanced-mode optimization

The next round separately profiled encoding and decoding on the frozen PADT v1 release. A rolling hash index, compact tokens, four-state rANS, checked decoder buffer reuse, and sampled prediction improved balanced-mode performance. Repeated Silesia measurements reached 29.88% stored, 32.96 MiB/s encoding, 199.51 MiB/s decoding, and 19.1 MiB peak encode RSS. Size, encoding, and decoding targets remain open at the corpus level. The checked-in study includes the wider reference sweep, per-file frontiers, and rejected short-match, offset-entropy, and smaller-table experiments. [Balanced study](BALANCED.md)

## 8. Balanced mode memory-headroom study

Independent profiling motivated wider hash tables, five-byte match keys, word-renormalized rANS, and checked decoder fast paths. The study compares the effects of each alongside dictionary size, context coding, optimal parsing, adaptive segmentation, and wider Zstandard baselines that include memory-constrained settings. [Headroom study](HEADROOM.md)
