# PADATv1 wire format

The eight-byte member header starts with ASCII `PADAT` and the version
byte `01`, followed by a feature byte and a reserved zero byte. Feature
bit 0 permits previous-frame references. All other feature bits must be
zero. Integers use little-endian order, except that distances use unsigned
LEB128 and Huffman bits are most-significant-bit first. A member has zero
or more frames and one mandatory trailer. The decoder requires EOF after
the trailer.

## Frames and trailer

| Field | Encoding | Rule |
|---|---|---|
| Decoded size | u32 | 1 through 1,048,576. Zero starts the trailer instead. |
| Stored size | u32 | Equal to decoded size for type 0. Positive and strictly smaller for types 1–5. Zero for type 6. |
| Type | u8 | One of the values below. |
| CRC | u32 | CRC-32C of the decoded bytes in this frame. |
| Payload | Stored size bytes | Exactly one representation of this frame. |

After the zero size marker, the trailer stores a u64 total decoded length
and 32 raw bytes of SHA-256 over all decoded frames in order. The zero
marker, total, and digest take 44 bytes. The complete fixed framing cost
including the member header is 52 bytes. Each nonempty frame adds 13 bytes.

| Type | Representation |
|---:|---|
| 0 | Raw bytes. |
| 1 | Three lanes in command, literal, distance order. See below. |
| 2 | One repeated byte. |
| 3 | One width byte (4 or 8), followed by the starting word and step of that width. Emit little-endian words with modular addition. The decoded size is a positive multiple of the width. |
| 4 | A repeating template of 2 through 32 bytes. Repeat and truncate to the decoded length. |
| 5 | One width byte (2, 4, or 8), one delta mask, then one lane per byte position. Lanes are interleaved into output by position. The mask has no bits above the declared width. For delta lanes, cumulatively add bytes modulo 256, starting at zero. For plane `i`, the lane has exactly `ceil((decoded size − i) / width)` bytes. |
| 6 | Reuse the previous frame's decoded bytes. Requires feature bit 0. The previous frame must exist and have the same decoded length and CRC-32C. The payload is empty. |

A type 6 frame may follow another type 6 frame. It contributes its full
decoded length to the output limit, member total, and SHA-256. A decoder
that requires both reserved bytes to be zero rejects members with the
feature enabled.

## Dictionary commands

Each command byte has a literal-length nibble in bits 7–4 and a
match-length nibble in bits 3–0. Expand a nibble of 15 by adding
bytes from the command lane until an extension byte is less than 255.
A size of exactly 15 uses one zero extension byte.

First consume the literal length and copy that many bytes from the literal
lane. If output is complete, the literal count must be positive and the
match nibble zero. Otherwise read one distance from the distance lane, expand
the match-length nibble, and add four. Copy that many bytes from the previous
output at the decoded distance, allowing overlap. Distance zero repeats
the immediately preceding distance. A repeat before the first explicit
distance and a distance greater than the existing output are invalid.
Distance is minimal unsigned LEB128, at most three bytes. All lanes must
be exhausted when the exact decoded size is reached. Matches stay inside
their frame.

## Lanes

Each lane has a u32 descriptor. The two high bits select representation.
The low 30 bits give the stored payload length. A lane's stored and
expanded sizes are bounded by the frame's declared decoded size. Predictions
apply the tighter per-lane bound from their layout.

| High bits | Body |
|---|---|
| `00` | Raw lane, possibly empty. |
| `01` | u32 decoded size greater than 5 and one symbol byte. Repeat that symbol. |
| `10` | u32 decoded size, 128 bytes of code lengths, and canonical Huffman bits. The body saves bytes versus the expanded lane. |
| `11` | Reserved. |

The Huffman code lengths are four-bit unsigned values in symbol order.
The lower nibble comes first. Zero means absent. Lengths from 1 through
12 are valid. Assign canonical codes by increasing length, then increasing
byte value. The tree must fill the code space unless it contains exactly
one symbol with code zero and length one. Consume exactly the declared
number of symbols. The final byte can contain fewer than eight zero
padding bits. Extra bytes and nonzero padding are invalid.
