"""Paired, pinned balanced-mode CLI measurements. Run under taskset."""
import argparse
import csv
import hashlib
from pathlib import Path
import random
import subprocess
import tempfile

def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()

def measure(timer, command):
    wall, cpu, rss = subprocess.check_output([timer, *command], text=True).split()
    return float(wall), float(cpu), int(rss)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--variant", action="append", nargs=2, required=True,
                        metavar=("NAME", "BINARY"))
    parser.add_argument("--timer", type=Path, required=True)
    parser.add_argument("--repeats", type=int, default=5)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--fixture", action="store_true")
    parser.add_argument("--fixture-frames", type=int, default=256)
    parser.add_argument("input", type=Path)
    args = parser.parse_args()
    files = [args.input] if args.input.is_file() else sorted(
        path for path in args.input.rglob("*") if path.is_file())
    with tempfile.TemporaryDirectory() as temp, args.output.open("w", newline="") as report:
        temp = Path(temp)
        if args.fixture:
            frame = random.Random(42).randbytes(512 * 1024)
            fixture = temp / "duplicate-frames.bin"
            with fixture.open("wb") as stream:
                for _ in range(args.fixture_frames):
                    stream.write(frame)
            files = [fixture]
        table = csv.writer(report)
        table.writerow(["file", "variant", "trial", "input_bytes", "stored_bytes",
                        "encode_s", "decode_s", "encode_cpu_s", "decode_cpu_s",
                        "encode_rss_kib", "decode_rss_kib", "input_sha256", "archive_sha256"])
        archive, decoded = temp / "archive", temp / "decoded"
        for path in files:
            expected = digest(path)
            size = path.stat().st_size
            name = str(path.relative_to(args.input)) if args.input.is_dir() and not args.fixture else path.name
            jobs = args.variant.copy()
            for trial in range(args.repeats):
                for label, binary in jobs:
                    flags = ["--deduplicate"] if label.endswith("+repeat") else []
                    enc, enc_cpu, enc_rss = measure(args.timer, [
                        binary, "compress", path, "-o", archive, "--mode", "balanced",
                        "--workers", "1", *flags])
                    dec, dec_cpu, dec_rss = measure(args.timer, [
                        binary, "decompress", archive, "-o", decoded, "--workers", "1"])
                    subprocess.run(["cmp", path, decoded], check=True)
                    assert digest(decoded) == expected
                    table.writerow([name, label, trial + 1, size, archive.stat().st_size,
                                    enc, dec, enc_cpu, dec_cpu, enc_rss, dec_rss, expected, digest(archive)])
                    report.flush()
                    archive.unlink()
                    decoded.unlink()
                jobs = jobs[1:] + jobs[:1]

if __name__ == "__main__":
    main()
