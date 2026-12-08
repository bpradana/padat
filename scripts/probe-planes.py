#!/usr/bin/env python3
"""Compare modeled entropy and table cost for byte and bit planes."""

from argparse import ArgumentParser
from collections import Counter
from math import log2
from pathlib import Path


def estimate(lane):
    counts = Counter(lane)
    entropy_bytes = sum(count * log2(len(lane) / count) / 8 for count in counts.values())
    return entropy_bytes + 2 * len(counts) + 7


def delta(lane):
    differences = bytes((after - before) % 256 for before, after in zip(lane, lane[1:]))
    return lane[:1] + differences


def bitplanes(data, width):
    words = len(data) // width
    for lane in range(width):
        for bit in range(8):
            plane = bytearray()
            for start in range(0, words - 7, 8):
                result = 0
                for offset in range(8):
                    symbol = data[(start + offset) * width + lane]
                    result |= ((symbol >> bit) & 1) << offset
                plane.append(result)
            yield plane


def modeled_costs(data):
    byte_costs, bit_costs = [], []
    for width in (2, 4, 8):
        lanes = [data[i::width] for i in range(width)]
        byte_costs.append(sum(min(estimate(lane), estimate(delta(lane))) for lane in lanes))
        bit_costs.append(sum(estimate(plane) for plane in bitplanes(data, width)))
    return min(byte_costs) / len(data), min(bit_costs) / len(data)


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path, nargs="?", default=Path("datasets"))
    root = parser.parse_args().root
    files = [
        ("medical", root / "silesia" / "mr"),
        ("star table", root / "silesia" / "sao"),
        ("raster", root / "development" / "pixels.rgba"),
        ("audio", root / "development" / "audio.wav"),
    ]
    for label, path in files:
        with path.open("rb") as source:
            source.seek(65536)
            data = source.read(32768)
        if len(data) != 32768:
            raise ValueError(f"insufficient data in {path}")
        byte_cost, bit_cost = modeled_costs(data)
        print(f"{label}: byte planes {byte_cost:.2%}, bit planes {bit_cost:.2%}")


if __name__ == "__main__":
    main()
