# CLI reference

```sh
padat compress input.bin --mode balanced --workers 4 --block-size 524288 -o input.pdt
padat decompress input.pdt --workers 4 --max-output 1073741824 --max-block-size 1048576 -o restored.bin
padat compress snapshots.bin --deduplicate --block-size 524288 -o snapshots.pdt
padat inspect input.pdt
padat verify input.pdt
padat analyze input.bin
padat benchmark datasets --repeat 5 -o results.json
```

A missing `-o` selects standard output. A single dash refers to
standard input or output. The benchmark scans regular files, skips
hidden entries and symlinks in directories, and reports per-file trials as
JSON. It streams through temporary files. The default limits are a 1 MiB
frame, a 64 GiB decoded member, and one encoder worker. Compression accepts
frame sizes from 1 byte through 1 MiB and worker counts 1 through 32.

The encoder produces identical output across worker counts. The
`--deduplicate` option stores consecutive identical frames as references,
using the selected block size for alignment. It requires a decoder that
supports the repeat feature. Inspection includes `repeated_frames` when
the archive contains references.
The Rust CLI introduces a new format and configuration surface. The archived
Go command line includes separate research switches and dataset automation
from the earlier experiments.
