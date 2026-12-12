"""Summarize complete runs and check archive determinism."""
import argparse
from collections import defaultdict
import csv
from pathlib import Path
from statistics import median

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("csv", nargs="+", type=Path)
args = parser.parse_args()

for source in args.csv:
    samples = defaultdict(lambda: defaultdict(list))
    with source.open(newline="") as infile:
        for row in csv.DictReader(infile):
            samples[row["variant"]][row["file"]].append(row)
    print(source.name)
    for variant, files in samples.items():
        assert set(files) == set(samples["control"])
        for name, rows in files.items():
            hashes = {r["archive_sha256"] for r in rows}
            assert len(hashes) == 1
            assert len(rows) == 5
            if not variant.endswith("+repeat") and variant != "density":
                assert hashes == {r["archive_sha256"] for r in samples["control"][name]}
        values = list(files.values())
        size = sum(int(rows[0]["input_bytes"]) for rows in values)
        stored = sum(int(rows[0]["stored_bytes"]) for rows in values)
        throughputs = []
        peaks = []
        for phase in ["encode", "decode"]:
            times = [sum(float(row[f"{phase}_s"]) for rows in values for row in rows
                         if int(row["trial"]) == trial) for trial in range(1, 6)]
            throughputs.append([round(size / (1024**2 * elapsed), 2)
                                for elapsed in [median(times), max(times), min(times)]])
            peaks.append(round(max(int(r[f"{phase}_rss_kib"]) for rows in values for r in rows) / 1024, 2))
        print(variant, len(values), size, stored, round(100 * stored / size, 4), *throughputs, peaks)
