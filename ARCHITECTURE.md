# Architecture

Padat separates encoder policy from the on-disk format. The encoder uses bounded search to choose a representation per block. The decoder reconstructs blocks from their tags and payloads and verifies the member before reporting success. [Go API](API.md) · [Container format](FORMAT.md)

```mermaid
flowchart LR
  CLI[Padat CLI] --> API[Streaming Go API]
  API --> Seg[Segment and retain input history]
  Seg --> Pool[Bounded block workers]
  Pool --> Probe[Sample entropy and structure]
  Probe --> Choices[Dictionary, predictor, block sort, pattern, raw]
  Choices --> Select[Smallest complete frame]
  Select --> Order[Write in original order]
  Order --> File[(PADT version 1)]
  File --> Read[Validate frames and resource limits]
  Read --> Decode[Decode lanes and reconstruct]
  Decode --> Check[Verify CRC and update history]
  Check --> Output[Stream bytes and verify SHA-256 trailer]
```

## Encoding pipeline

```mermaid
flowchart TD
  Bytes[Read input] --> Blocks[Sample-defined block size]
  Blocks --> Snap[Snapshot preceding window]
  Snap --> Math[Recognize exact numeric and periodic generators]
  Snap --> LZ[Hash chains and match parsing]
  Snap --> Predict[Predict and encode byte planes]
  Snap --> BWT[Sort rotations, move to front, encode runs]
  Snap --> Raw[Raw bytes]
  Math --> Score[Measure serialized frame]
  LZ --> Lanes[Encode commands, literals, offsets and offset bits]
  Lanes --> Score
  Predict --> Score
  BWT --> Score
  Raw --> Score
  Score --> Write[CRC-32C and ordered frames]
  Write --> Trailer[Original length and SHA-256]
```

## Buffer ownership and parallelism

The reader retains a rolling tail and attaches an immutable copy of the relevant prior bytes when dispatching each block. The balanced reader indexes five-byte keys once in input order and stores backward links in a bounded ring. Each block worker reads immutable links in its own range. The block slot owns the candidate and transform scratch until the writer finishes with its output. Other profiles can use block-local indexes. Workers see the same history regardless of scheduling or which representation wins for a preceding block. The writer emits blocks in input order. The search deadline is per block and checked at safe polling points.

## Allocation and validation

The encoder plans memory from the configured block and window sizes, parser, transform cost, and worker count, and reduces concurrency to fit its estimate. The decoder allocates from checked frame sizes and retains at most 1 MiB of verified history. The decoder reuses payload, entropy-lane, and output buffers. A history ring keeps the working set bounded by the frame and window limits.

The decoder selects reconstruction from the header and frame tags. It validates resource limits before reading each frame payload. It writes each block after its CRC-32C check, and it verifies the length, SHA-256 digest, and end of input before returning success. Legacy EVC uses the same checked framing and older program instructions, with no cross-block history. The benchmark harness runs codecs as child processes and checks their full outputs before recording a result.
