#!/usr/bin/env python3
"""Build the reserved density corpus from Go source and deterministic fixtures."""

import argparse
import json
from pathlib import Path
from random import Random
import shutil
import struct


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("go_root", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()

    sources = {
        "source": ("text/template/exec.go", "debug/elf/file.go",
                   "cmd/compile/internal/ssa/rewriteARM64.go"),
        "binary": ("debug/elf/testdata/gcc-riscv64-linux-exec",
                   "image/testdata/video-005.gray.png"),
    }
    for group, paths in sources.items():
        target = args.output / group
        target.mkdir(parents=True, exist_ok=True)
        for path in paths:
            source = args.go_root / "src" / path
            shutil.copyfile(source, target / source.name)

    rng = Random(0x4B18FECB)
    target = args.output / "scientific"
    target.mkdir(parents=True, exist_ok=True)
    with (target / "sensor-plane.u16").open("wb") as out:
        for y in range(768):
            for x in range(512):
                base = (x // 8 + (y ** 2 // 97) + ((x * y) // 29)) % 900
                out.write(struct.pack("<H", 512 + base + rng.randrange(0, 5)))
    with (target / "measurements.f32").open("wb") as out:
        for i in range(131072):
            if i % 1021 == 0:
                # Preserve distinct NaNs, infinities, and signed zero.
                pattern = (0x7FC00042, 0xFF800000, 0x80000000, 0x7F800000)[i % 4]
                out.write(struct.pack("<I", pattern))
            else:
                out.write(struct.pack("<f", (i % 4096) / 8 + rng.randrange(-7, 8) / 256))

    target = args.output / "structured"
    target.mkdir(parents=True, exist_ok=True)
    with (target / "dispatch.ndjson").open("w", encoding="utf-8", newline="\n") as out:
        for i in range(8192):
            state = ("active", "held", "retry", "complete")[rng.randrange(4)]
            row = dict(event=i, worker=i % 96, range=[i * 8, i * 8 + 7],
                       status=state, tag=f"zone-{i % 7}", wait_ms=rng.randrange(500))
            out.write(json.dumps(row, separators=(",", ":")) + "\n")


if __name__ == "__main__":
    main()
