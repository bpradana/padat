# Architecture

```mermaid
flowchart LR
    in[Streaming input] --> split[Frame reader]
    split --> classify[Exact run, tile, or word model]
    classify --> match[Bounded dictionary search]
    match --> lanes[Command, literal, and distance lanes]
    lanes --> compare[Choose the smallest tested payload]
    classify --> compare
    match --> plane[Prediction candidate in high modes]
    plane --> compare
    compare --> ordered[Ordered writer and CRC]
    ordered --> hash[Member size and SHA-256 trailer]
```

Exact generators are considered before the index. The dictionary parser uses
fixed-size hash buckets. Fast mode uses one short candidate and a sampled
noise screen. Balanced uses two short candidates and lane entropy coding.
Both modes use eight-byte buckets. High-effort modes use sixteen-byte
buckets and an additional long-key index.
High and Extreme try a longer-key index and an explicit recent distance,
price matches by a rough distance cost, and consider byte-plane prediction.
Extreme indexes more positions inside matches. Each lane chooses raw, a
single-symbol run, or bounded canonical Huffman coding by serialized byte
count. Incompressible frames use raw storage.

The match index, output buffers, and candidate workspace are local to the
current frame or worker. Batch size and thread count are capped at 32.
Parallel encoding emits bytes in input order. Optional repeat detection
compares adjacent frames before encoding and records verified references
in output order. The decoder validates frame shapes and reserves the
declared total before allocation. It reconstructs independent frames in
parallel when requested, then checks references and writes verified output
in member order. It checks the whole-member digest at the trailer.

Independent frames support ordered multicore encoding and a straightforward
memory bound. Dictionary matches and entropy models stay within one frame.
The optional repeat feature captures exact adjacent frames with at most
one additional frame of retained state.

| Location | Responsibility |
|---|---|
| `src/lib.rs` | Streaming I/O, framing, checksums, limits, cancellation |
| `src/block.rs` | Match search, compact commands, lane framing, generators |
| `src/entropy.rs` | Canonical Huffman tables and bitstreams |
| `src/predict.rs` | Sampled plane selection and reversible byte transforms |
| `src/main.rs` | CLI, transactional file output and byte analysis |
| `src/benchmark.rs` | Per-file CLI benchmarks and verified round trips |
| `tests/` | Public API, malformed input, streaming, determinism, CLI |
