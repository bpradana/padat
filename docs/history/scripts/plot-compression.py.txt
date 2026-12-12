#!/usr/bin/env python3
"""Plot measured size, throughput, and RSS for comparable codec settings."""

import argparse
import json
from collections import defaultdict
from dataclasses import dataclass
from pathlib import Path

import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt


@dataclass
class Setting:
    label: str
    stored: float
    encode: float
    decode: float
    encode_rss: float
    decode_rss: float

    def objectives(self):
        return self.stored, -self.encode, -self.decode, self.encode_rss, self.decode_rss


def load_settings(path):
    inputs = {}
    by_setting = defaultdict(list)
    for row in json.loads(path.read_text())["Rows"]:
        identity = row["OriginalBytes"], row["SHA256"]
        name = row["Dataset"]
        if name in inputs and inputs[name] != identity:
            raise ValueError(f"inconsistent input fingerprint for {name}")
        inputs[name] = identity
        by_setting[row["Algorithm"], row["Level"]].append(row)
    total = sum(size for size, _ in inputs.values())
    if not total:
        raise ValueError("benchmark has no nonempty input")
    mib = total / 2**20
    settings = []
    for (algorithm, level), rows in sorted(by_setting.items()):
        if {row["Dataset"] for row in rows} != inputs.keys() or len(rows) != len(inputs):
            raise ValueError(f"incomplete input set for {algorithm} {level}")
        settings.append(Setting(
            f"{algorithm} {level}",
            100 * sum(row["CompressedBytes"] for row in rows) / total,
            mib / sum(row["EncodeSeconds"] for row in rows),
            mib / sum(row["DecodeSeconds"] for row in rows),
            max(row["EncodePeakRSS"] for row in rows) / 2**20,
            max(row["DecodePeakRSS"] for row in rows) / 2**20,
        ))
    return settings


def dominates(left, right):
    return (
        all(x <= y for x, y in zip(left, right))
        and any(x < y for x, y in zip(left, right))
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    settings = load_settings(args.report)
    fig, axes = plt.subplots(1, 3, figsize=(14, 5), layout="constrained")
    fig.suptitle("Compression across size, throughput, and memory")
    labels = [
        ("Stored size (%)", "Encode throughput (MiB/s)"),
        ("Stored size (%)", "Decode throughput (MiB/s)"),
        ("Peak encode RSS (MiB)", "Peak decode RSS (MiB)"),
    ]
    markers = ["o", "s", "^", "P", "D", "X", "*", "v", "<", ">", "h", "p"]
    for i, setting in enumerate(settings):
        frontier = not any(dominates(other.objectives(), setting.objectives()) for other in settings)
        alpha = 1 if frontier else .35
        marker = markers[i % len(markers)]
        color = f"C{i % 10}"
        points = [
            (setting.stored, setting.encode),
            (setting.stored, setting.decode),
            (setting.encode_rss, setting.decode_rss),
        ]
        for ax, (x, y) in zip(axes, points):
            ax.scatter(x, y, label=setting.label, marker=marker, color=color, alpha=alpha, s=65)
    for ax, (xlabel, ylabel) in zip(axes, labels):
        ax.set(xlabel=xlabel, ylabel=ylabel)
        ax.grid(alpha=.25)
    axes[1].legend(loc="upper center", bbox_to_anchor=(.5, -.17), ncol=3, fontsize=8,
                   title="Faded markers are dominated across the five metrics")
    fig.savefig(args.output, dpi=170)


if __name__ == "__main__":
    main()
