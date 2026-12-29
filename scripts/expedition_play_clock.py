"""Summarize Kithlands play-clock logs without reading the game or its saves."""

import argparse
from collections import Counter, defaultdict
import json
from pathlib import Path
import re
import sys


PLAY = "active_ms combat_ms travel_ms xp_delta gold_delta recovery_ms".split()
OUTCOME = "starts kills downs handins spent income".split()
BAND = "class level party hero role quest profiles plans".split()
QUOTED = r'"(?:[^"\\]|\\.)*"'
RECORDS = {
    "play": rf"class=({QUOTED}) level=([1-9]\d*) party=([1-3]) "
    + " ".join(f"{key}=(-?\\d+)" if key.endswith("_delta") else f"{key}=(\\d+)" for key in PLAY),
    "outcome": rf"hero=({QUOTED}) role=({QUOTED}) quest=({QUOTED}) "
    + rf"profiles=\[({QUOTED}) ({QUOTED}) ({QUOTED})\] plans=\[(\d+) (\d+) (\d+)\] "
    + " ".join(f"{key}=(\\d+)" for key in OUTCOME),
    "inventory": r"level=([1-9]\d*) source=(buy|sell|loot|make|trade|quest|gather|vault|mail|consume|other) items_delta=(-?\d+) gear_delta=(-?\d+)",
    "milestone": r"event=(combat|kill|handin|supply|wipe) elapsed_ms=(\d+) level=([1-9]\d*) party=([1-3])",
}


def field(value):
    if value.startswith('"'):
        return json.loads(value)
    if value.lstrip("-").isdigit():
        return int(value)
    return value


def records(lines, name):
    pending = None
    for number, line in enumerate(lines, 1):
        kind, _, rest = line.strip().partition(" ")
        if kind not in RECORDS or not rest.startswith("mode="):
            continue
        where = f"{name}:{number}"
        mode, _, fields = rest[5:].partition(" ")
        match = re.fullmatch(RECORDS[kind], fields)
        if not match or mode not in ("manual", "scripted"):
            raise ValueError(f"{where}: malformed or incomplete {kind} record")
        try:
            values = [field(v) for v in match.groups()]
        except ValueError:
            raise ValueError(f"{where}: invalid {kind} field") from None
        if kind == "outcome":
            if not pending or pending[0] != mode:
                raise ValueError(f"{where}: outcome has no matching play record")
            _, start, stats, _ = pending
            hero, role, quest, *details = values
            key = (*start, hero, role, quest, tuple(details[:3]), tuple(details[3:6]))
            stats.update(zip(OUTCOME, details[6:]))
            if stats["gold_delta"] != stats["income"] - stats["spent"]:
                raise ValueError(f"{where}: inconsistent gold totals")
            yield mode, "bands", key, stats
            pending = None
        elif pending:
            raise ValueError(f"{pending[3]}: missing outcome after play record")
        elif kind == "play":
            character, level, party, *deltas = values
            stats = dict(zip(PLAY, deltas))
            if stats["combat_ms"] + stats["travel_ms"] + stats["recovery_ms"] > stats["active_ms"]:
                raise ValueError(f"{where}: activity exceeds active_ms")
            pending = mode, (character, level, party), stats, where
        elif kind == "inventory":
            level, source, items, gear = values
            yield mode, kind, (level, source), dict(items_delta=items, gear_delta=gear)
        else:
            event, elapsed, level, party = values
            yield mode, "milestones", (), dict(event=event, elapsed_ms=elapsed, level=level, party=party)
    if pending:
        raise ValueError(f"{pending[3]}: missing outcome after play record")


def summarize(streams):
    reports = {}
    for name, stream in streams:
        for mode, kind, key, values in records(stream, name):
            if mode not in reports:
                reports[mode] = {
                    "totals": Counter(dict.fromkeys(PLAY + OUTCOME, 0)),
                    "bands": defaultdict(Counter),
                    "inventory": defaultdict(Counter),
                    "milestones": [],
                }
            report = reports[mode]
            if kind == "milestones":
                report[kind].append(values)
            else:
                report[kind][key].update(values)
                if kind == "bands":
                    report["totals"].update(values)
    for report in reports.values():
        totals = report["totals"]
        totals["estimated_active_hours"] = round(totals["active_ms"] / 3_600_000, 6)
        for kind, names in (("bands", BAND), ("inventory", ("level", "source"))):
            report[kind] = [dict(zip(names, key), **values) for key, values in sorted(report[kind].items())]
    return reports


def logs(paths):
    for name in paths or ["-"]:
        if name == "-":
            yield "stdin", sys.stdin
            continue
        path = Path(name).resolve()
        if path.suffix.lower() in {".json", ".save", ".sav", ".db", ".sqlite"}:
            raise ValueError(f"{name}: supply a play-clock log, never a save")
        with path.open(encoding="utf-8") as stream:
            yield name, stream


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("logs", nargs="*", help="Server stderr logs or - for stdin (default)")
    args = parser.parse_args()
    try:
        report = summarize(logs(args.logs))
    except (OSError, ValueError) as exc:
        parser.error(str(exc))
    print(json.dumps(report, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
