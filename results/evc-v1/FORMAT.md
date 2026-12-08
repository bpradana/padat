# EVC version 1

An EVC member contains one header, zero or more block frames, and one trailer. Byte values are unsigned. Fixed-width integers use little-endian order. The notation `u(n)` denotes a canonical unsigned LEB128 integer of at most 64 bits. The high bit indicates another byte. Redundant encodings and values larger than the field limits are invalid.

## Header and trailer

| Field | Encoding | Value |
|---|---|---|
| Magic | 4 bytes | Hex `45 56 43 00` |
| Version | 1 byte | `01` |
| Feature flags | 1 byte | `00`, with all bits reserved |
| Trailer marker | `u(0)` after the last block | Zero |
| Original size | `u(total)` in the trailer | Sum of decoded block sizes |
| Stream integrity | 32 bytes in the trailer | SHA-256 of original bytes, in digest byte order |

A trailer supports encoding streams of unknown total size. End of input must follow the digest. Concatenations and trailing bytes are invalid. Empty input has no frames and takes 40 bytes.

## Block frame

| Field | Encoding |
|---|---|
| Original block size | `u(N)`, where `1 ≤ N ≤ 1048576` |
| Tag | One byte |
| Physical payload size | `u(S)`, where `1 ≤ S ≤ N` |
| CRC-32C | Four bytes, Castagnoli CRC of decoded block |
| Payload | Exactly `S` bytes |

Tag bit 0 selects original-byte payload (0) or generative program (1). Bits 1 and 2 select the entropy codec in the table below. Bits 3 through 7 are reserved and must be zero. For stored original bytes the payload length equals `N`.

For entropy-coded frames, the payload starts with `u(L)`, the length after entropy decoding. Raw frames with entropy require `L = N`. Program frames with entropy require `1 ≤ L ≤ 2N + 64`. All remaining payload bytes belong to the entropy stream. The entropy decoder must produce exactly `L` bytes and consume its stream.

| Bits 1–2 | Encoding |
|---:|---|
| 0 | Unwrapped payload. There is no logical-length prefix. |
| 1 | Raw DEFLATE stream. The encoder uses Huffman-only mode of Go's flate package, which may choose a stored DEFLATE block. |
| 2 | Byte-renormalized order-zero rANS with a static frequency table. |
| 3 | Order-zero arithmetic coder with the same static frequency table. |

### Static entropy model

The table begins with `u(C)` followed by `C` entries. Each entry has a literal symbol byte and `u(freq)`. Symbols are strictly increasing, frequencies are positive, and frequencies sum to 4096. Cumulative start frequencies follow byte order. A missing symbol has frequency zero.

For rANS, the model is followed by an initial little-endian 32-bit state in the half-open interval [2²³, 2³¹), then renormalization bytes. For each symbol, take the low 12 bits of the state and find the symbol whose interval contains that slot. With start `a` and frequency `f`, replace the state with `f*(state >> 12) + slot - a`. While the state is below 2²³, append the next input byte to it as the low eight bits after shifting left. After decoding the declared length, all input must have been read and the state must equal 2²³.

For arithmetic coding, the model is followed by `u(T)`, the meaningful bit count, then ceil(T/8) bytes. Bits are read from most to least significant and padding is zero. The coder starts with inclusive interval [0, 2³²−1]. For a symbol with cumulative model interval [a,b), let `length = high−low+1`. The next endpoints are `low + floor(length*a/4096)` and `low + floor(length*b/4096)−1`. While both endpoints are in the lower half, emit a zero. While both are in the upper half, emit a one and subtract 2³¹ from both. For an interval in the middle half, defer a bit and subtract 2³⁰ from both. After each case double the low endpoint and double the high endpoint plus one. Emitting a bit releases each deferred bit as its complement. Termination defers one extra bit and emits zero if low is below 2³⁰, otherwise one. The decoder zero-extends the bitstream as needed to maintain its 32-bit code value. It verifies canonical termination, total bit count, and padding by re-encoding with the transmitted table.

## Generative program

A program begins with `u(P)` for the parent count, at most 256, followed by `P` records. A record is `u(length)` plus that many literal bytes. Parent lengths are positive and their total is at most 1 MiB. IDs are zero-based positions in this table. Parents are immutable and available before the first instruction. The instruction stream follows immediately and ends after emitting exactly `N` bytes. Trailing bytes are invalid. All operands denoted as numbers use unsigned LEB128 except those explicitly described as bytes.

| Opcode | Name | Operands and effect |
|---:|---|---|
| 0 | LITERAL | Length, then that many bytes to append. |
| 1 | REPEAT | Length, then one byte to repeat. |
| 2 | COPY | Length and positive distance. Read from output at current position minus distance for each copied byte. Overlap is supported. |
| 3 | CONCAT | Count, then that many parent IDs. Append each whole parent in order. Count is at most 256. |
| 4 | SLICE | Parent ID, start offset, length. Append the specified contiguous range. |
| 5 | DELTA | Length, then that many difference bytes. Start at zero, cumulatively add each difference modulo 256, and emit each result. |
| 6 | XOR | Parent ID, length, then one key byte. Append the first length parent bytes with the key XOR applied. |
| 7 | STRIDE | Length and one lane-count byte (2 through 16, at most length), followed by the starting byte for each lane and the step byte for each lane. Visit lanes cyclically, emit the lane value, and add its step modulo 256. |
| 8 | SEQUENCE | Length, first byte, step byte. Emit the first byte and successive additions of step modulo 256. |
| 9 | TILE | Length, positive template width, then width literal bytes. Cycle the template and truncate to the requested length. |
| 10 | PATCH | TILE operands, then correction count. Each correction is an offset gap and one replacement byte. Starting from previous index −1, next index is previous index + 1 + gap. Corrections change the newly emitted region only. |
| 11 | DICTIONARY | Parent ID and positive repetition count. Append whole copies of the parent. |
| 12 | BITPACK | Length, base byte, and width byte (1 through 7), then ceil(length × width/8) bytes. Unpack contiguous least-significant-bit first values and add base to each. Values above 255 and nonzero high padding bits are invalid. |

Each instruction must emit at least one byte and stay within remaining block length. Only complete prior bytes and literal parents can be referenced. The representation has no recursive calls and no cyclic dependencies.

## Inspection accounting

Physical accounting sums EVC frame and member metadata, raw payloads, plain program payloads, entropy wrapper overhead, and entropy payloads. Entropy overhead includes the logical-length prefix and, where visible, the static model and coder state or bit-count field. DEFLATE's internal headers remain in its entropy payload. Program accounting is logical and may describe data inside a compressed payload. It splits the parent table including its count and record lengths, delta or patch residual bytes, and all remaining instruction bytes. These logical counts overlap physical payload categories and should be read separately.
