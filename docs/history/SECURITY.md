# Security and resource bounds

## Handling untrusted input

The decoder treats the stream as untrusted data. It validates magic, version, flags, frame lengths, canonical integer encodings, lane lengths, entropy tables, dictionary distances, transform operands, checksums, and the exact end of input. It checks lengths before allocating. DecodeOptions can cap the total output and block sizes. Defaults are 64 GiB total and 1 MiB per block.

Dictionary tokens can reference only earlier verified history and earlier bytes in the current frame. Distances are at most 1 MiB. A repeat code requires a populated distance slot. Each dictionary match advances output by at least three bytes. All literal, command, distance, and bit lanes must be consumed. Distance-bit reads check the input boundary and require fewer than eight zero padding bits at termination. Four-state rANS checks all initial ranges and terminal states and rejects missing or trailing renormalization data. The transform decoder bounds rank lists, run streams, row indices, and prediction lane lengths to functions of the declared raw block size. The suffix inverse must consume the whole member block before it closes its sentinel cycle. Literal and rank groups share a total logical-length cap, and literal bundles cannot nest. Entropy decoding checks the exact declared logical length and termination. Static models validate symbol order or bitmap population and the normalized frequency sum. Run-length lanes require exactly one stored symbol and stay within the same decoded lane limits. Generative programs are checked against opcode, parent, and output bounds.

History is updated only after CRC-32C verification and comprises at most 1 MiB. The checksum trailer detects stream corruption and truncation. The CRC and digest detect accidental changes. Anyone who can replace the archive can recompute both. Use an authenticated transport or independent signature when origin authentication is required.

## Output publication

Streaming writers may receive earlier verified output before a later trailer fails. Named CLI outputs are staged and published after complete verification. Cancellation is cooperative and depends on the underlying reader and writer returning. Encoder memory budgeting estimates codec workspaces and limits worker admission. Process RSS also reflects runtime, caller buffers, and concurrent calls.

## Verification and reporting

PADT round trips, corrupt input, limits, concurrency, and deterministic scheduling are covered by tests. Independent fuzz targets exercise framing, program execution, dictionary lanes, word-renormalized entropy lanes, and reversible transforms.

Report suspected vulnerabilities privately to the repository maintainers. Use GitHub's **Report a vulnerability** if private reporting is available. Include the affected build, relevant configuration, expected and observed behavior, and a minimal reproducer if it can be shared safely. Keep private input archives and credentials out of the report.
