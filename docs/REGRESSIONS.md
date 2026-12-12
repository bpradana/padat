# Regression coverage

The regression inventory comes from the regression suite from the last Go checkout,
the historical reports, and the earlier published revisions available in the recovered Git
history. This maps behavior into the new design. The available history does
not establish a complete list of bugs ever fixed.

| Visible historical regression or contract | Rust property or decision |
|---|---|
| Invalid packed commands and short copies at history boundaries | Random malformed frames, a three-byte distance regression, and an overlap copier checked against a byte-at-a-time reference |
| Window wraps, position epochs, raw-to-LZ history, and history after generator blocks | Independent frame property. The new format has no cross-frame ring or persistent match index. |
| Word rANS refills, model descriptors, and noncanonical entropy endings | Canonical Huffman model round trips and strict padding. The rANS-specific wire states were removed. |
| RLE lane limits and decoder allocation bounds | Output-limit test reads no payload after a rejected size. Lane bounds and strict frame size checks cover expanded runs. |
| Numerical tail handling and modular wraps | Plane inversion property with all widths and variable masks, integer progression property, and the independent decoder's raw comparison |
| CLI output on late checksum failure | Existing destination survives a corrupted trailer. Stdio checks compare bytes and confirm clean machine-readable inspection output. |
| Truncation, CRC and member digest, length accounting, unsupported version, trailing bytes | Prefix rejection, corruption and residue properties, empty archive golden bytes, and encode/decode stats equality |
| Parallel order, short I/O, cancellation, and unrelated reader/writer errors | Worker count byte determinism, interrupted short reads and writes, cancellation before I/O, and error propagation |
| Corpus enumeration including generated reports | The CLI comparison excludes its own output and refuses an empty dataset. |
| SIMD-induced Go runtime regression | The Rust rewrite does not contain the Go runtime, legacy SIMD experiment, or vector rANS prototype. The new codec uses portable Rust and the checksum packages' native dispatch. |
| Suffix ordering, clustered rank layout, and evolutionary programs | Those algorithms are outside the new wire language. Their specific tests remain in the historical source snapshot. |

A counterexample during development showed that frequency samples can look
uniform even when the rest of the block compresses well. The balanced parser
still searches such blocks. Fast mode deliberately permits the sampled
shortcut. The corresponding property fixes the balanced behavior.

[Old test sources](history/go-control-source.tar.gz) · [Proofs and counterexamples](INVARIANTS.md)
