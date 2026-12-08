# Algorithm

## Objective and adaptive selection

Padat evaluates the trade-off between stored bytes, time, and memory. A frame costs the original length varint, one tag byte, a stored length varint, four CRC bytes, and the physical payload. Candidate comparisons include model tables, all lane lengths and headers, parent tables, offsets, residuals, and other operands. A raw candidate is always available.

A bounded sample estimates symbol entropy, byte differences, conditional entropy by preceding high nibble, and short substring repetition. A local detector tests exact arithmetic and interleaved sequences, periodic templates, sparse corrections, and narrow byte ranges. Strong exact generators win immediately when the remaining gain is negligible. Fast mode can bypass an expensive search for an apparent high-entropy, structure-free block. At normal sizes, middle-entropy data retains the larger LZ block. Blocks with a near-uniform prefix can use half the configured size.

## Dictionary matching and parsing

Block-local matchers index four-byte windows by a multiplicative hash. Prior positions with the same hash share a backward chain. Every chosen match is checked by byte equality; hash collisions can only change which matches are explored. The search bounds chain depth and distance. Greedy matching favors a parsimonious nearest candidate when lengths differ slightly. Lazy parsing tests the following byte for a longer match. Balanced mode indexes five-byte keys once, uses a 19-bit table when the memory budget permits and the first indexed block has a sufficiently nonuniform prefix, and stores backward links with fingerprints in a bounded ring. The five-byte indexer uses a checked word load for the bulk of each block. It handles epoch changes and the final short reads outside that fast path. The block-local alternative strides through older history and preserves a dense recent tail. This approximates match coverage while reducing cross-block indexing work.

Dynamic programming assigns an estimated bit price to a literal edge and to a retained match edge. It records the cheapest predecessor at each byte, then reconstructs the minimum-cost path on that graph. It retains the longest and nearest match, and a bounded set of useful prefixes. Prices approximate entropy and the stateful offset coding. Extreme mode compares the final serialized optimal and lazy parses, so an estimated saving only wins if it reduces the actual frame.

Matches reference up to 1 MiB of preceding output, including output from previous raw, dictionary, or transform frames when history is enabled. The last three distinct distances form a move-to-front list. A distance outside that list is split into a logarithmic class and low bits. Compact dictionary tokens pack common literal lengths and match lengths together. Command, literal, and distance class streams have independent entropy models. Low distance bits stay raw. This separates literals with variable distributions, small lengths, reusable offsets, and high-entropy offset bits.

## Reversible transforms

- **Block sorting** sorts cyclic rotations by prefix doubling and stable counting passes over equivalence classes. The last column of the sorted rotation matrix is encoded by move-to-front ranks. Zero ranks use a separate run-length lane. The decoder inverts the rotation order using symbol counts and occurrence links. This path is often slower than LZ and competes by actual size in high and extreme modes.
- **Byte-plane prediction** deinterleaves widths of two, four, or eight bytes. Each lane can store the original bytes or first differences modulo 256. Sampled per-lane entropy picks a candidate width and predictor mask. Each lane has its own entropy model. This can reduce the effect of alternating high and low halves in numeric data.
- **Generative programs** use deterministic repeat, arithmetic, stride, tile, bitpack, and sparse patch operations. The old graph search and evolutionary population are explicit experimental strategies. Exact whole-block generators remain candidates in the new adaptive encoder.

Balanced mode can accept raw storage early for near-uniform blocks with weak sampled matching. It can also accept a validated numerical representation early when two sampled dictionary parses make a full search unlikely to improve the stored size. Balanced mode also compares estimated raw and delta symbol costs with the selected frame before building standalone entropy models. An error margin leaves close candidates eligible.

The entropy layer uses Huffman via the Go standard library's Huffman-only DEFLATE mode, in-house byte- and word-renormalized rANS, and an optional arithmetic coder. Four independent states use one static model and expose instruction-level parallelism. The balanced lane shares 16-bit refills among these states. Older lanes share byte refills. A contextual rANS experiment selects one of 16 static models by the high nibble of the preceding literal. It transmits a bitmap and models and uses one shared ANS state. Experiments compare each model with a plain lane and charge the complete model cost.

## Bounds and limitations

The greedy and lazy search examine a bounded number of hash links per position; exact match comparison is limited by the remaining block. The optimal parser uses linear graph storage and fixed match prefix limits. Its cost traversal finds the best path on the generated graph under estimated prices. The chosen archive is scored by actual serialized size. Sorting rotations uses linear workspace and at most ceil(log₂(block size)) passes. Decoding is linear in the checked output and the finite lane sizes.

The bounded lookback, sampled hash coverage, approximate parse prices, and fixed transform family can miss reductions obtained with longer context or more complex models. Larger windows and more candidate trials help some inputs and cost time and memory. The encoder measures a raw alternative on every block because no lossless mapping can shrink every string.

See [Format](FORMAT.md) for decoder semantics and [Benchmarks](BENCHMARKS.md) for the measured trade-offs among these strategies.
