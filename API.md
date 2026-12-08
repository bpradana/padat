# Go API

Use Go 1.25 or later. The checkout declares the module path `padat`. Applications in a separate development module can use a local replacement while working with a checked-out copy.

```sh
go mod edit -require=padat@v0.0.0 -replace=padat=/absolute/path/to/padat
```

## Encode and decode

```go
package example

import (
	"context"
	"io"

	"padat"
)

func Encode(ctx context.Context, dst io.Writer, src io.Reader) error {
	return padat.Compress(ctx, dst, src, padat.Config{
		Mode:    "balanced",
		Workers: 1,
	})
}

func Decode(ctx context.Context, dst io.Writer, archive io.Reader) error {
	return padat.Decompress(ctx, dst, archive, padat.DecodeOptions{
		MaxOutput: 1 << 30,
		MaxBlock:  1 << 20,
	})
}
```

Readers and writers are owned by the caller. The encoder and decoder do not close them. Both APIs accept non-seekable streams. The encoder produces PADT version 2 and the decoder requires that version. Cancellation is cooperative and requires the underlying reader and writer to return. Zero-valued configuration fields select defaults.

`CompressWithStats` returns encode counters for the same operation. `Inspect` reconstructs and verifies an archive without saving the decoded stream, and returns byte accounting and codec statistics. `Analyze` walks raw input and summarizes byte frequencies.

## Handling errors

Match codec errors with `errors.Is`. The encoder or decoder may add context to a sentinel error.

| Error | Meaning |
|---|---|
| `padat.ErrConfig` | Invalid configuration or workspace budget |
| `padat.ErrFormat` | Malformed, unsupported, or truncated member |
| `padat.ErrIntegrity` | A member or frame failed its integrity check |
| `padat.ErrLimit` | A declared block or total output exceeds a bound |

Reader and writer failures and context errors can also be returned. An error may leave partial output in the caller's writer. Stage output in a temporary file or transaction when downstream code needs all-or-nothing publication. The [security guide](SECURITY.md) describes the verification boundary.

## Resource planning

`DecodeOptions.MaxOutput` and `MaxBlock` bound restored bytes. Their defaults are 64 GiB and 1 MiB. The decoder verifies each frame's CRC-32C before exposing that frame and verifies the stream digest at the end. `Config.MemoryBudget` constrains planned encoder workspaces, the shared match index, and worker admission. For process-level quotas, account separately for the Go runtime, filesystem buffers, and concurrent calls.

An unset search deadline uses deterministic work limits. A nonzero `SearchTime` can change which candidates finish before the deadline. Include the exact configuration and build revision when comparing archives for reproducibility.
