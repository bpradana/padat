#!/usr/bin/env python3
"""Generate deterministic held-out fixtures for the optimization benchmark."""

import argparse
import json
import math
import random
import struct
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    args.directory.mkdir(parents=True, exist_ok=True)
    random_data = random.Random(735914)
    with (
        (args.directory / "telemetry.ndjson").open("w", encoding="utf-8") as records,
        (args.directory / "series.csv").open("w", encoding="utf-8") as series,
        (args.directory / "float32.bin").open("wb") as floats,
    ):
        series.write("epoch_ms,station,temp_c,rate\n")
        for index in range(50000):
            station = index % 31
            millis = 1735689600000 + 100 * index
            temp = 22 + 6 * math.sin(index / 1200) + random_data.random() / 25
            rate = 42 + station + (index // 37) % 40
            floats.write(struct.pack("<ff", temp, rate / 13))
            series.write(f"{millis},{station},{temp:.4f},{rate}\n")
            records.write(json.dumps({
                "ts": millis, "station": station, "reading": round(temp, 4),
                "rate": rate, "status": "online" if index % 997 else "retry",
            }, separators=(",", ":")) + "\n")


if __name__ == "__main__":
    main()
