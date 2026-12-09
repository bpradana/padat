#!/usr/bin/env python3
"""Measure bounded-memory Linux CLI streaming, including first stdout byte."""

import argparse
import hashlib
import json
import os
import random
import subprocess
import tempfile
import time
from pathlib import Path

MiB = 1 << 20


def run(exe, source, flags, workers, consume):
    env = dict(os.environ, GOMAXPROCS=str(workers))
    with source.open("rb") as input_file:
        start = time.perf_counter()
        with subprocess.Popen(
            [str(exe), *flags], stdin=input_file, stdout=subprocess.PIPE, env=env
        ) as child:
            first = child.stdout.read(1)
            first_at = time.perf_counter()
            try:
                size = consume(first, child.stdout)
            except BaseException:
                child.kill()
                raise
            _, status, usage = os.wait4(child.pid, 0)
            child.returncode = os.waitstatus_to_exitcode(status)
            elapsed = time.perf_counter() - start
            if child.returncode:
                raise RuntimeError(f"{flags[0]} exited {child.returncode}")
    return {
        "OutputBytes": size, "WallSeconds": elapsed,
        "FirstByteSeconds": first_at - start if first else None,
        "CPUSeconds": usage.ru_utime + usage.ru_stime,
        "PeakRSSBytes": usage.ru_maxrss * 1024,
    }


def generate(path, mib):
    rng = random.Random(714192)
    pattern = (b'time,station,measure,status\n1735689600,24,16.1,ok\n' * 30000)[:MiB]
    digest = hashlib.sha256()
    with path.open("wb") as f:
        for i in range(mib):
            if i % 8 == 0:
                data = rng.randbytes(MiB)
            else:
                # Vary a small region in each block and keep the stream bounded.
                data = i.to_bytes(8, "little") + pattern[8:]
            f.write(data)
            digest.update(data)
    return digest.hexdigest()


def benchmark(exe, source, archive, workers, source_hash, history):
    def save(first, pipe):
        size = 0
        with archive.open("wb") as f:
            for data in chunks(first, pipe):
                f.write(data)
                size += len(data)
        return size

    def verify(first, pipe):
        size = 0
        digest = hashlib.sha256()
        with source.open("rb") as original:
            for data in chunks(first, pipe):
                if data != original.read(len(data)):
                    raise ValueError("restored bytes differ")
                digest.update(data)
                size += len(data)
            if original.read(1) or digest.hexdigest() != source_hash:
                raise ValueError("restored length or SHA-256 differs")
        return size

    flags = ["compress", "--workers", str(workers)]
    if history == "independent":
        flags.append("--no-history")
    encode = run(exe, source, [*flags, "-"], workers, save)
    decode = run(exe, archive, ["decompress", "--max-output", str(source.stat().st_size), "-"],
                 1, verify)
    return {"Executable": exe.name, "Workers": workers, "History": history, "Encode": encode, "Decode": decode}


def chunks(first, pipe):
    if first:
        yield first
    while data := pipe.read(MiB):
        yield data


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("executable", type=Path, nargs="+")
    parser.add_argument("--mib", type=int, required=True)
    parser.add_argument("--workers", type=int, nargs="+", default=[1])
    parser.add_argument("--repeat", type=int, default=1)
    parser.add_argument("--history", choices=("linked", "independent", "both"), default="linked")
    args = parser.parse_args()
    if args.mib < 1 or args.repeat < 1 or any(n < 1 for n in args.workers):
        parser.error("mib, repeat, and workers must be positive")
    with tempfile.TemporaryDirectory(prefix="padat-stream-") as tmp:
        source, archive = Path(tmp) / "input.bin", Path(tmp) / "coded.pdt"
        fingerprint = generate(source, args.mib)
        modes = ("linked", "independent") if args.history == "both" else (args.history,)
        rows = [
            benchmark(exe.resolve(), source, archive, workers, fingerprint, mode)
            for trial in range(args.repeat)
            for workers in args.workers
            for exe in args.executable
            for mode in (modes if trial % 2 == 0 else modes[::-1])
        ]
        print(json.dumps({"InputBytes": source.stat().st_size, "SHA256": fingerprint, "Rows": rows}, indent=2))


if __name__ == "__main__":
    main()
