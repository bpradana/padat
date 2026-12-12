# Security and resource behavior

PADATv1 treats each input member as untrusted. The decoder validates magic,
version, feature flags, reserved bytes, frame sizes, lane shapes, distance and output bounds,
canonical model and bit padding, frame CRC-32C, member length, SHA-256, and EOF.
Unknown representations are rejected. The codec crate forbids unsafe Rust.
Architecture-specific acceleration provided by checksum dependencies is
reached through their safe interfaces.

The 1 MiB format frame limit applies before payload allocation. Each decoder worker
holds a payload, a decoded frame, and at most eight lane buffers. The reader
checks cumulative declared output before allocating each frame in a batch. Every decoded
lane has a frame-based bound, with tighter per-plane bounds for predictions.
The encoder holds a bounded batch of frames and bounded per-frame workspaces.
Repeat-enabled members use one extra history frame. The decoder requires a
verified preceding frame of the same length and CRC for each reference. It
counts and hashes every byte emitted by references, including repeated chains.
Allocator capacity and OS RSS depend on the platform. The total output limit
defaults to 64 GiB and is adjustable in the public API and CLI.

CRC-32C and SHA-256 detect accidental corruption. Authentication requires a
signature, MAC, or authenticated transport. A named output is published only
after verification and uses a temporary file on the destination filesystem.
Standard output can expose CRC-verified frames before the member trailer is
known. A process terminated by the OS may leave an uncommitted temporary file.

[Formal bounds and assumptions](INVARIANTS.md) · [Regression coverage](REGRESSIONS.md)
