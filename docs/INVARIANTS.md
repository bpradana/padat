# Correctness model and invariants

The framing decoder validates untrusted counts before resizing buffers.
The codec crate forbids unsafe code. Its proof obligations are arithmetic
bounds, exact reconstruction, progress, independence, and publication.
The claims here apply to the stated model and the reviewed Rust source.
The SMT checks do not machine-verify the entire crate or its dependencies.

## Checked bounds

Run `z3 docs/proofs/bounds.smt2`. The recorded run is in
[results.txt](proofs/results.txt). Negation of each asserted bound is
unsatisfiable over the model, except for the deliberate counterexample.

| Invariant | Enforcement and argument |
|---|---|
| The output limit cannot underflow or wrap | Initially total is zero. A frame is admitted only when its size fits the remaining limit. Checked addition is the next induction step. Framing and archive counters use checked physical size accounting. |
| Allocations are bounded before payload reads | Decoded size is positive and bounded. Stored size is at most decoded size and is zero only for references. Each expanded lane has its own bound. No trailer field affects allocation. Logical buffers are bounded independently of total input size. |
| LZ never reads future output | Each command checks literal length against remaining output, then checks distance against bytes already written. The first copy starts at `at - distance` and reads at most `distance` bytes. The source prefix is therefore initialized. |
| Encoder candidates precede the current position | Hash slots start at zero, a sentinel. The encoder reads each old slot before overwriting it and inserts interior positions strictly below the next search position. A remembered distance came from an earlier valid match and remains at most the current position. Slot indexes use the top 16 hash bits. Word reads have four or eight input bytes available. |
| Overlapping LZ matches terminate and match bytewise semantics | Initially copy `min(distance, count)` bytes. If more remain, those bytes form one period. Each subsequent copy reads an initialized prefix and appends at most its length. Until the final truncated copy, doubling preserves an integer number of periods. Thus the source byte for every emitted position equals the bytewise-reference source. Each copy decreases remaining bytes. |
| Command decoding terminates | A nonterminal command consumes a tag and emits at least four match bytes. A terminal command consumes the remaining positive-sized literals. Extensions consume input with every iteration and are bounded by remaining output. Varints consume at most three bytes. |
| Huffman lookup indexes are bounded | A validated complete canonical tree assigns disjoint code intervals. Paired lookup uses a complete 12-bit prefix and accepts a second code only if both codes fit that prefix. The one-symbol exception leaves half the table empty. Table intervals stay inside `2^12` entries. At most 19 live bits feed each lookup. Each step consumes a positive count and makes one symbol. |
| Word and byte transforms are invertible on accepted input | Modular addition recovers exactly the predicted progression. Modular subtraction followed by addition recovers each byte, including wraparound. The predictor uses one residue class modulo width per lane. The lane length calculation covers exactly the valid indexes of that class. |
| Worker scheduling does not change the archive | Frame boundaries depend on block size and conforming reader bytes. Repeat detection compares adjacent input frames in reader order before workers run. Each non-reference frame is encoded independently. The bounded parallel iterator collects in input order, and the writer records frames in that order. Heap ties in Huffman construction use symbol index. |
| A reference reuses verified bytes | The history buffer is populated only by a CRC-verified frame. A reference preserves the buffer and must agree with its length and CRC. Inductively a chain of references emits the same verified bytes each time. Each reference is admitted under the cumulative output limit and contributes to the whole-member SHA-256. |
| Output is exactly one member | The decoder checks lane exhaustion, the decoded length, CRC, SHA-256, and EOF. Each successful library write corresponds to a frame already checked by CRC. The CLI writes named output through a temporary file and publishes it only after complete verification. |

### Counterexample to whole-member atomicity over streams

A correct frame followed by a corrupt SHA-256 trailer has a valid CRC
and an invalid member digest. The solver shows that both conditions can
hold. The library can already have emitted that verified frame when the
trailer error is returned. Atomic named output is a CLI publication
property. A stream consumer should act on the final result if it needs
whole-member acceptance.

Safe Rust and checked slice boundaries are part of the argument. Internal
fixed-size conversions follow an exact-sized read or a successful range
check. External contracts include correct `Read` and `Write` implementations,
the allocator, checksum libraries, ordered parallel collection, and filesystem
publication semantics. Hash collision resistance and OS crash durability
are outside the model.
