"""Summarize Vesper's 60 Hz Android emulator captures. No SDK required."""
from pathlib import Path
from statistics import median
from math import ceil
import json


def summarize(label, trials):
    intervals = sorted(ns / 1e6 for trial in trials for ns in trial["interval_ns"])
    count = len(intervals)
    seconds = sum(intervals) / 1000
    elapsed = sum(trial["samples"][-1][0] for trial in trials)
    ticks = sum(trial["samples"][-1][1] for trial in trials)
    gl = sum(trial["gl_ticks"] for trial in trials)
    slow = sum(value for value in intervals if value > 100) / seconds / 10
    print(
        f"{label:>12} {count:4} {seconds:6.2f} {count / seconds:6.2f} "
        f"{median(intervals):6.2f} {intervals[ceil(.95 * count) - 1]:7.2f} "
        f"{max(intervals):7.2f} {slow:6.1f} {ticks / elapsed:5.1f} {gl / elapsed:5.1f}"
    )


def opening(trials):
    """The first three seconds include windup and the first Briar circle."""
    intervals = []
    for trial in trials:
        elapsed = -trial["first_sample_lag_ns"]
        for n in trial["interval_ns"]:
            start = elapsed
            elapsed += n
            if start >= 0 and elapsed <= 3_000_000_000:
                intervals.append(n / 1e6)
    assert intervals
    return len(intervals) * 1000 / sum(intervals), sorted(intervals)[ceil(.95 * len(intervals)) - 1]


if __name__ == "__main__":
    records = json.loads(Path(__file__).with_name("timings.json").read_text())
    print("       trial    n    sec    fps    p50     p95   worst >100ms  CPU%   GL%")
    for record in records:
        summarize(record["label"], [record])
    for prefix in dict.fromkeys(r["label"].rstrip("0123456789") for r in records):
        summarize(prefix, [r for r in records if r["label"].rstrip("0123456789") == prefix])
    for prefix in ("before", "diagnostic", "candidate", "round"):
        trials = [r for r in records if r["label"].startswith(prefix)]
        if trials:
            fps, tail = opening(trials)
            starts = [r["engaged_s"] for r in trials]
            print(f"{prefix} launch to engagement {starts} s, opening {fps:.2f} fps, p95 {tail:.2f} ms")
