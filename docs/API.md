# Streaming API

`compress` and `decompress` accept Rust `Read` and `Write` adapters. Options
hold resource limits and a shareable cancellation flag. The stats returned
from successful calls include decoded, physical archive, and framing bytes.

```rust
use padat::{Config, DecodeOptions, compress, decompress};

let raw = b"one independent lossless member";
let mut archive = Vec::new();
let stored = compress(&raw[..], &mut archive, &Config::default())?;
let mut output = Vec::new();
let verified = decompress(&archive[..], &mut output, &DecodeOptions::default())?;
assert_eq!(&output, raw);
assert_eq!(stored, verified);
# Ok::<(), padat::Error>(())
```

Set `Config::deduplicate` to allow exact references to the preceding frame.
The decoder handles the advertised feature automatically. It retains at
most one additional decoded frame and applies `max_output` to references.

Pass a reader that eventually reports EOF. The decoder uses EOF to reject
trailing bytes and concatenated members. For a live transport, delimit each
member with a transport-level byte count and pass a reader for that range.
A raw indefinite stream with an open socket cannot finish member verification.

The caller owns flushing and writer publication. If a member fails verification,
some earlier frames may already have been written. Use a temporary file or
another transactional sink before exposing the restored bytes. The CLI
implements that publication policy for named files.
