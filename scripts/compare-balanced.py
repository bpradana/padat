#!/usr/bin/env python3
"""Join verified native and reference results by input name and SHA-256."""

import argparse
import csv
import json
from collections import defaultdict
from pathlib import Path


def dominates(a, b, fields):
    return all(a[k] <= b[k] for k in fields) and any(a[k] < b[k] for k in fields)


def summary(row):
    return (
        f"{row['Algorithm']} {row['Level']} at {row['Ratio']:.2%}, "
        f"{row['EncodeMiBs']:.1f}/{row['DecodeMiBs']:.1f} MiB/s"
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("native", type=Path)
    parser.add_argument("reference", type=Path)
    parser.add_argument("output", type=Path, help="output path prefix")
    parser.add_argument("--also", action="append", type=Path, default=[],
                        help="add references, replacing identical file/codec/settings")
    args = parser.parse_args()
    native_report = json.loads(args.native.read_text())
    reference_reports = [json.loads(path.read_text()) for path in [args.reference, *args.also]]
    native = {
        r["Dataset"]: r
        for r in native_report["Rows"]
        if r["Algorithm"] == "padat"
    }
    reference_rows = {}
    for report in reference_reports:
        for ref in report["Rows"]:
            if ref["Algorithm"] in {"padat", "padat-baseline"}:
                continue
            name = ref["Dataset"]
            if name not in native or ref["SHA256"] != native[name]["SHA256"]:
                parser.error(f"input fingerprint mismatch or missing native row for {name}")
            reference_rows[name, ref["Algorithm"], ref["Level"]] = ref
    references = defaultdict(list)
    for ref in reference_rows.values():
        references[ref["Dataset"]].append(ref)
    if set(references) != set(native) or not references:
        parser.error("native and reference reports must cover the same input files")

    fields = ("CompressedBytes", "EncodeSeconds", "DecodeSeconds")
    rss_fields = fields + ("EncodePeakRSS", "DecodePeakRSS")
    aggregates = defaultdict(lambda: dict.fromkeys(rss_fields + ("OriginalBytes",), 0))
    for name, p in native.items():
        for row in [p, *references[name]]:
            total = aggregates[row["Algorithm"], row["Level"]]
            for dimension in (*fields, "OriginalBytes"):
                total[dimension] += row[dimension]
            for dimension in rss_fields[len(fields):]:
                total[dimension] = max(total[dimension], row[dimension])
    md = [
        "# Per-file balanced-mode comparisons",
        "",
        f"Native rows use {native_report['Repetitions']} repetitions. Reference rows "
        f"use {', '.join(map(str, sorted({report['Repetitions'] for report in reference_reports})))}. "
        "Timings include process startup.",
        "",
        "The same-size reference column selects the fastest encoding reference "
        "whose archive is at most as large as Padat's. A frontier point has no "
        "competitor at least as good in every dimension and better in one.",
        "",
        "| File | Padat stored | Padat encode/decode MiB/s | Peak encode/decode RSS | Fastest same-size reference | 3D frontier | 5D frontier |",
        "|---|---:|---:|---:|---|---|---|",
    ]
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.output.with_suffix(".csv").open("w", newline="") as output:
        writer = csv.writer(output)
        writer.writerow([
            "file", "original_bytes", "sha256", "reference", "level",
            "padat_bytes", "reference_bytes", "padat_encode_mib_s", "reference_encode_mib_s",
            "padat_decode_mib_s", "reference_decode_mib_s", "padat_encode_peak_rss",
            "reference_encode_peak_rss", "padat_decode_peak_rss", "reference_decode_peak_rss",
            "padat_dominates_3d", "reference_dominates_3d",
            "padat_dominates_5d", "reference_dominates_5d",
        ])
        for name, choices in sorted(references.items()):
            p = native[name]
            same_size = [r for r in choices if r["CompressedBytes"] <= p["CompressedBytes"]]
            reference = min(same_size, key=lambda r: r["EncodeSeconds"], default=None)
            md.append(
                f"| {name} | {p['Ratio']:.2%} | "
                f"{p['EncodeMiBs']:.1f}/{p['DecodeMiBs']:.1f} | "
                f"{p['EncodePeakRSS']/2**20:.1f}/{p['DecodePeakRSS']/2**20:.1f} MiB | "
                f"{summary(reference) if reference else '—'} | "
                f"{'No' if any(dominates(r,p,fields) for r in choices) else 'Yes'} | "
                f"{'No' if any(dominates(r,p,rss_fields) for r in choices) else 'Yes'} |"
            )
            for r in choices:
                writer.writerow([
                    name, p["OriginalBytes"], p["SHA256"], r["Algorithm"], r["Level"],
                    p["CompressedBytes"], r["CompressedBytes"], p["EncodeMiBs"], r["EncodeMiBs"],
                    p["DecodeMiBs"], r["DecodeMiBs"], p["EncodePeakRSS"], r["EncodePeakRSS"],
                    p["DecodePeakRSS"], r["DecodePeakRSS"],
                    dominates(p, r, fields), dominates(r, p, fields),
                    dominates(p, r, rss_fields), dominates(r, p, rss_fields),
                ])
    md.extend([
        "", "## Corpus Pareto frontier", "",
        "The 3D frontier uses stored bytes and encode and decode wall time. "
        "The 5D frontier adds peak encode and decode RSS. Times sum across files "
        "and memory is the largest per-file peak.", "",
        "| Codec | Setting | Stored | Encode/decode MiB/s | Peak encode/decode MiB | 3D | 5D |",
        "|---|---|---:|---:|---:|---|---|",
    ])
    corpus_bytes = sum(row["OriginalBytes"] for row in native.values())
    complete = {k: a for k, a in aggregates.items() if a["OriginalBytes"] == corpus_bytes}
    frontier = []
    for (codec, level), a in complete.items():
        on_3d = not any(dominates(r, a, fields) for r in complete.values())
        on_5d = not any(dominates(r, a, rss_fields) for r in complete.values())
        frontier.append({"Algorithm": codec, "Level": level, **a, "Frontier3D": on_3d, "Frontier5D": on_5d})
        mib = corpus_bytes / 2**20
        md.append(
            f"| {codec} | {level} | {a['CompressedBytes']/corpus_bytes:.2%} | "
            f"{mib/a['EncodeSeconds']:.1f}/{mib/a['DecodeSeconds']:.1f} | "
            f"{a['EncodePeakRSS']/2**20:.1f}/{a['DecodePeakRSS']/2**20:.1f} | "
            f"{'Yes' if on_3d else 'No'} | {'Yes' if on_5d else 'No'} |"
        )
    args.output.with_suffix(".json").write_text(json.dumps(frontier, indent=2) + "\n")
    args.output.with_suffix(".md").write_text("\n".join(md) + "\n")


if __name__ == "__main__":
    main()
