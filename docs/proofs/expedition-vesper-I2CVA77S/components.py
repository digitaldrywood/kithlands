"""Group nested Godot captures. Fields overlap and should not be summed."""
from pathlib import Path
from statistics import mean, median
from math import ceil
import json

data = json.loads(Path(__file__).with_name("instrument.json").read_text())


def scan(trials):
    for name in trials:
        item = data[name]
        for values in item["rows"]:
            yield dict(zip(item["keys"], values))


def describe(frames, key):
    div = 1 if key in {"draws", "tris"} else 1000
    points = sorted(f.get(key, 0) / div for f in frames)
    stats = mean(points), median(points), points[ceil(.95 * len(points)) - 1]
    return "/".join(f"{v:.2f}" for v in stats)


def report(*names):
    frames = list(scan(names))
    groups = [frames, [f for f in frames if f["wire"]], [f for f in frames if not f["wire"]]]
    print(" + ".join(names), "  mean/median/p95 (ms except draws and tris)")
    print("All / with update / without update", [len(g) for g in groups])
    for key in sorted(set().union(*(set(f) for f in frames)) - {"offset"}):
        print(f"{key:10}", *(f"{describe(g, key):>25}" for g in groups))


if __name__ == "__main__":
    report("diagnostic1", "diagnostic2")
    report("detailwarm")
