# Padat container version 3

One member contains a header, zero or more block frames, and a trailer. Byte values are unsigned. Fixed-width integers use little-endian order. The notation `u(v)` denotes minimal unsigned LEB128 of at most 64 bits. Redundant encodings and values outside the field limits are invalid.

## Member framing

| Field | Encoding | Value |
|---|---|---|
| Magic | Four bytes | ASCII `PADT`, hex `50 41 44 54` |
| Version | One byte | `03` |
| Feature flags | One byte | Bit 0 enables cross-block dictionary references. Bit 1 enables byte-renormalized four-state rANS lanes. Bit 2 enables word-renormalized four-state rANS lanes. Other bits are reserved and zero. |
| Block frames | Variable | See below |
| Trailer marker | `u(0)` | Zero |
| Original length | `u(total)` | Sum of restored block lengths |
| Stream integrity | 32 bytes | SHA-256 of the original bytes in digest order |

End of input immediately follows the digest. Concatenated members and trailing bytes are invalid. Empty input has no frames and occupies 40 bytes. Feature flags describe which encodings may appear in a member. A flag can be set even if the encoder never selects the associated representation.

| Frame field | Encoding |
|---|---|
| Original block size | `u(N)`, where `1 ≤ N ≤ 1048576` |
| Tag | One byte |
| Physical payload size | `u(S)`, where `1 ≤ S ≤ N` |
| Block checksum | Four-byte CRC-32C of restored bytes |
| Physical payload | Exactly `S` bytes |

| Tag | Payload |
|---:|---|
| 0–7 | Raw bytes or generative program, with optional entropy wrapper |
| 8 | Reserved |
| 9 | Block sorting frame |
| 10 | Predictive byte-plane frame |
| 11 | Compact-command dictionary frame |

For tags 0–7, bit 0 selects raw (0) or generative program (1). Bits 1 and 2 select entropy code 0, 1, 2, or 3. A plain raw payload has `S=N`. A wrapped payload begins with `u(L)`, followed by the entropy stream. The logical length equals `N` for raw and is positive and at most `2N+64` for programs.

## Lane envelope

Dictionary, sorting, and prediction frames have consecutive independent lanes. Each lane starts with one codec byte and a stored-length varint `u(S)`. A plain lane immediately contains `S` byte values. For other codecs, `u(L)` follows the stored length and precedes the `S` bytes. `L` is the positive logical size and must be greater than `S`. Every lane has a frame-specific decoded size cap. An empty lane uses plain code and zero stored length.

| Code | Lane coding |
|---:|---|
| 0 | Plain bytes |
| 1 | Raw DEFLATE stream. The encoder uses Huffman-only DEFLATE. |
| 2 | Static order-zero rANS |
| 3 | Static order-zero arithmetic coding |
| 4 | Reserved |
| 5 | Byte-renormalized four-state rANS, permitted in coded dictionary and prediction lanes with feature bit 1 |
| 6 | Word-renormalized four-state rANS, permitted in coded dictionary and prediction lanes with feature bit 2 |
| 7 | Run-length lane. The physical payload is exactly one symbol byte. Emit the symbol `L` times. |
| 8 | Clustered literal bundle, permitted only as the dictionary literal lane |

Byte-renormalized four-state rANS (code 5) transmits the ordinary static model and then four little-endian 32-bit initial states in order. Symbol index `i` uses state `i mod 4`. Renormalization consumes a shared byte stream in forward symbol order. All four states obey the same initial range, transition, and terminal rules as ordinary rANS. The lane must end with all four states at 2²³ and the byte stream exhausted.

Word-renormalized rANS uses the same model and four little-endian initial states. Each initial state is in `[2¹⁵, 2³¹)`. The transition is unchanged. After each transition, if the state is below 2¹⁵, shift it left by 16 and add the next little-endian 16-bit word from the shared stream. At most one word is consumed per symbol. All four terminal states must equal 2¹⁵ and the stream must be exhausted. Odd-length refill streams are invalid.

A clustered literal bundle begins with one byte giving the number of groups, from 2 through 4. Four little-endian bytes hold sixteen two-bit group IDs. The high nibble of the preceding reconstructed byte indexes the map, with nibble zero used at the beginning of a block. Context zero is also used when the block has prior history. The context uses the last byte produced by a dictionary match when the previous command ended in a match.

The map is followed by one ordinary lane envelope for each group in ascending group order. Group codecs are 0–3 and 5–7 and must satisfy the member feature flags. The sum of the logical group sizes equals the outer lane size. The outer stored length includes the map, the group-count byte, and all child envelopes. Each literal consumes the next byte from its assigned group. All groups and the bundle must be exhausted. Code 8 cannot be nested.

## Dictionary payload

There are four lanes in order. Their logical caps are `N+16`, `N`, `floor(N/3)`, and `ceil(floor(N/3)*20/8)`.

1. **Commands.** Each record starts with one token byte. The high nibble holds the literal count and the low nibble holds the match code, clamped to 15. For each nibble equal to 15, a uvarint extension follows the token. The literal-count extension precedes the match-code extension. Each extension is added to 15. Consume the literal bytes before processing the match. A positive match code copies `code + 2` bytes. A zero match code terminates the command lane and can carry final literals.
2. **Literals.** Each command's literal bytes are consumed in order.
3. **Distance classes.** One byte per match. Codes 0, 1, and 2 select the corresponding entry in a move-to-front distance list of the last three distinct distances. Slots start empty in each block. Codes 3 through 23 select a width `w=code−3`. Read `w` bits from lane 4 and form distance `2^w + bits`. After each match, move the selected distance to the front and truncate the list to three.
4. **Distance bits.** This lane is plain. Bits are contiguous, least significant first within each byte. Unused high bits of the last byte must be zero.

Distances are positive and at most 1 MiB. A match can overlap its destination and reads strictly earlier bytes at each step. When header flag bit 0 is set, up to the last 1 MiB of earlier verified blocks can supply bytes before the current block. With the flag clear, only earlier output in the current block is allowed. The result must contain exactly `N` bytes, and all four lanes must be consumed.

## Block sorting payload

The frame starts with `u(primary)`, with `1 ≤ primary ≤ N`. This identifies the position of a virtual sentinel in the last column. The sentinel sorts before every byte value. The encoded last column contains the remaining `N` symbols after omission of the sentinel.

A rank-model byte follows the row index. Model 0 is a single rank lane capped at `N` bytes. Model 1 starts with `u(R)`, the total number of ranks, followed by four lane envelopes. Their logical sizes sum to `R`, with `1 ≤ R ≤ N`. A rank consumes the next byte from its group, selected by the previous rank. The four groups correspond to zero, 1–3, 4–15, and 16–255 respectively. The previous rank starts at zero. The next lane after the rank representation is a zero-run lane capped at `N` bytes. All these lanes use codecs 0–3 or 7.

The rank stream uses move-to-front over the initial alphabet 0 through 255. A nonzero rank emits its symbol once and moves it to the front. A zero rank reads a positive `u(length)` from the run lane and repeats the front symbol for that length. Every rank and run value must be consumed, and the reconstructed last column must contain exactly `N` bytes.

For inversion, count each byte symbol in the last column. Row zero of the first column is reserved for the sentinel. Assign each byte symbol the first-column start row given by one plus the sum of counts of smaller symbols. Each last-column occurrence links to this start plus the number of earlier occurrences of the same symbol. Start at row zero and emit symbols into the output from right to left, following the link after each byte. For any row greater than `primary`, subtract one to locate its byte in the compact last column. Reaching `primary` before emitting `N` bytes is invalid, and inversion must end at `primary`.

## Predictive byte-plane payload

One byte gives width `W`, in {2, 4, 8}, and another byte is a per-lane delta bitmap. Bits at positions `W` and above are zero. Each lane uses codecs 0–3 and 5–7, subject to the member feature flags. Lane `j` has `floor((N+W−1−j)/W)` logical bytes and occupies output positions `j, j+W, …`. If bit `j` is set, sum the decoded lane bytes cumulatively modulo 256, starting at zero. Otherwise copy the values as received. These rules permit ragged final words without padding.

## Static entropy coding

These definitions apply to PADT payloads whose tags select static entropy coding.

### Static entropy model

A descriptor byte from 1 through 32 specifies the number of sparse entries. Each entry contains a symbol byte followed by `u(frequency)`. Sparse symbols strictly increase. Descriptor zero selects a dense alphabet followed by a 32-byte presence bitmap. Symbol `s` uses byte `s >> 3` and bit `s & 7`. A dense bitmap must contain at least 33 set bits. Each set bit has one `u(frequency)` in symbol order. Descriptor bytes 33 through 255 are invalid. Every transmitted frequency is positive, the frequencies must sum to 4096, and missing symbols have frequency zero.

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
| 13 | WORD_SEQUENCE | Positive byte length, one width byte (4 or 8), then a starting word and step word with that width in little-endian order. Length must be a multiple of width. Emit the starting word and successive additions of the step modulo 2 raised to the word's bit width. |

Each instruction must emit at least one byte and stay within remaining block length. Only complete prior bytes and literal parents can be referenced. The representation has no recursive calls and no cyclic dependencies.

## Inspection accounting

The physical accounting partitions the archive into member and lane framing, stored raw or program payloads, plain structured lane payloads, entropy model overhead, and compressed entropy payloads. DEFLATE's internal headers remain inside the entropy payload accounting. The program-specific parent, instruction, and residual counters describe logical bytes and overlap the physical counts. Dictionary counters record total matches, repeat codes, and matches that start in earlier blocks.

## Interoperability checks

Use `padat verify ARCHIVE` to validate a complete member. The Go test suite covers word and byte lanes, malformed inputs, and deterministic archives. The [density-study verification log](results/density/verification.txt) records cross-architecture checks. PADT v3 archives that contain opcode 13 require a decoder with WORD_SEQUENCE support. Earlier v3 archives remain readable. Development archives bearing a different version fail header validation.
