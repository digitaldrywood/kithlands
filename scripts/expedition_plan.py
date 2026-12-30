import argparse
import csv
import json
from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]
EXTRA_HOMELAND_BRIEFS = {
    "H01.11": ("wake", "inquiry", "side_wake"),
    "H02.11": ("cinder", "errand", "side_cinder"),
    "H03.11": ("lantern_moth", "moth", "side_bloom"),
    "H04.11": ("oven", "project", "side_oven"),
    "H05.11": ("roost_exchange", "project", "side_exchange"),
    "H06.11": ("tide_beacon", "guide", "side_beacon"),
    "H07.11": ("gallery_stubs", "inquiry", "side_stubs"),
    "H08.11": ("fen_shoal", "fish", "side_shoal"),
    "H09.11": ("cloister_lifeline", "watch", "side_lifeline"),
}
REGIONAL_BRIEFS = {"Z01": 46, "Z02": 35, "Z03": 68, "Z04": 36, "Z05": 35, "Z06": 35, "Z07": 17}
TRIAL_REGIONS = {"Z05": "walking_wood", "Z06": "shelf", "Z07": "basin"}


def data(name):
    return json.loads((ROOT / "shared" / f"field_{name}.json").read_text())


def rows(name):
    for line in (ROOT / "docs" / f"EXPEDITION_{name}_PLAN.md").read_text().splitlines():
        if line.startswith("| "):
            yield [cell.strip() for cell in line.strip("|").split("|")]


def require(ok, message):
    if not ok:
        raise ValueError(message)


def briefs():
    heroes = data("roster")
    classes = {h["trait"]: h for h in heroes}
    classes.update({entry["id"]: entry for entry in data("classes")})
    by_title = {entry["title"]: key for key, entry in classes.items()}
    codes = {}
    for label, *cells in rows("CLASS"):
        if re.fullmatch(r"CL\d\d .+", label):
            code, title = label.split(" ", 1)
            key = by_title[title]
            codes[key] = code
            trees = [branch["name"] for branch in data("talents")["classes"][key]["branches"]]
            require(trees == cells[-1].split(" · "), f"Tree mismatch for {title}")
    require(set(codes) == set(classes), "Missing class")
    for i, hero in enumerate(heroes, 1):
        prefix = f"H{i:02d}"
        pairings = [cells[1] for cells in rows("CLASS") if cells[0] == hero["name"] + " · " + hero["ancestry"]]
        require(len(pairings) == 1 and set(pairings[0].split(", ")) == {codes[key] for key in hero["paths"]}, f"Check {hero['name']} class options")
        for code, *cells in rows("HOMELAND"):
            if code.startswith(prefix + "."):
                level, title, objective, reward = cells
                yield code, level, hero["homeland"], title + " · " + objective, reward
    titles = {code: classes[key]["title"] for key, code in codes.items()}
    for code, *cells in rows("CLASS"):
        if code in titles:
            for i, (level, cell) in enumerate(zip((3, 10, 20, 40, 60), cells, strict=True), 1):
                objective, reward = cell.split(" → ")
                yield f"{code}.{i}", str(level), titles[code], objective, reward
    school = data("professions")["school"]
    trades = set(school["primary"]) | set(school["common"])
    for label, *cells in rows("TRADE"):
        if len(cells) == 4 and re.fullmatch(r"TR\d\d .+", label):
            code, name = label.split(" ", 1)
            require(name in trades, f"Unknown or repeated trade {label}")
            trades.remove(name)
            for suffix, cell in zip("ABC", cells[:3], strict=True):
                gate, task = cell.split(" · ", 1)
                yield f"{code}.{suffix}", gate, name, task, cells[3]
    require(not trades, f"Missing trades {trades}")
    regions = {}
    extras = {'winter_handrail': data('rime_line')['quest'], 'salt_cradle': data('salt_dive')['cradle']['quest']}
    shoals = {job["quest"]["id"]: job["quest"] for job in data("shoals")["jobs"]}
    extras.update(shoals)
    extras["vale_line"] = data("survey_lift")["rescue"]["quest"]
    extras["vale_door"] = data("survey_lift")["door"]["quest"]
    extras["vale_across"] = data("winterboat")["crossing"]["quest"]
    extras["salt_stitch"] = data("salt_stitch")["rescue"]["quest"]
    extras["salt_pin"] = data("salt_pin")["pin"]["quest"]
    extras["shoal_breach"] = data("shoal_breach")["order"]["quest"]
    extras["shoal_vane"] = data("shoal_vane")["vane"]["quest"]
    extras["shoal_flag"] = data("shoals")["flag"]["quest"]
    extras["shoal_names"] = data("shoals")["names"]["quest"]
    extras["bloom_walk"] = data("bloom")["quest"]
    extras["causeway_signal"] = data("knock")["quest"]
    extras["counterfoil"] = data("counterfoil")["quest"]
    extras["cart_seat"] = data("cart_seat")["quest"]
    extras["short_pan"] = data("short_pan")["quest"]
    extras["walking_cutting"] = data("cutting")["quest"]
    extras["fry_glass"] = data("fry")["quest"]
    extras.update({job["id"]: job for job in [j["quest"] for j in data("ferry_nets")["jobs"]]})
    extras.update({job["id"]: job for job in data("noon")["flood"]["jobs"]})
    extras.update({job["id"]: job for job in data("noon")["jobs"]})
    extras["winter_relief"] = data("relief")["quest"]
    extras["winter_thrush"] = data("thrush")["quest"]
    extras["winter_objection"] = data("objection")["quest"]
    extras["winter_glint"] = data("winter_loads")["glint"]["quest"]
    extras["winter_rig"] = data("winter_rig")["quest"]
    extras["ember_culvert"] = data("ember_culvert")["quest"]
    extras["bren_share"] = data("barge")["bren"]["quest"]
    extras["kiln_measure"] = data("kiln_order")["measure"]["quest"]
    extras["salt_stores"] = data("salt_stores")["stores"]["quest"]
    extras["salt_relay"] = data("salt_stores")["stores"]["relay"]["quest"]
    extras["salt_skiff"] = data("salt_stores")["stores"]["rescue"]["quest"]
    extras["coal_cradle"] = data("coal_relief")["cradle"]
    for job in data("hind")["driver"]["jobs"]:
        extras[job["quest"]["id"]] = job["quest"]
    extras["court_escort"] = data("salt_dive")["escort"]["quest"]
    extras["coal_slice"] = data("coal_slice")["order"]["quest"]
    extras["coal_loom"] = data("coal_yard")["loom"]["quest"]
    extras["coal_graft"] = data("coal_sounding")["frame"]["quest"]
    extras["coal_canvas"] = data("coal_choir")["shelter"]["quest"]
    extras["coal_night"] = data("coal_night")["quest"]
    extras["coal_tread"] = data("coal_yard")["tread"]["quest"]
    extras["coal_names"] = data("coal_relief")["names"]
    extras["coal_cistern"] = data("coal_cistern")["cistern"]["quest"]
    extras["shoal_seam"] = data("shoal_seam")["seam"]["quest"]
    extras["shoal_bolts"] = data("shoal_bolts")["bolts"]["quest"]
    extras["shoal_bowl"] = data("shoal_bowl")["bowl"]["quest"]
    extras["shoal_basket"] = data("drydock_fishing")["quest"]
    for quest in data("shoal_rent")["rent"]["cases"]:
        extras[quest["id"]] = quest
    extras["salt_undertow"] = data("undertow")["quest"]
    extras["salt_bounty"] = data("salt_bounty")["bounty"]["quest"]
    extras["salt_appeal"] = data("salt_dive")["appeal"]["quest"]
    extras["salt_port_hand"] = data("salt_sound")["port"]["quest"]
    extras["salt_press"] = data("salt_sound")["press"]["quest"]
    extras["winter_rush_roof"] = data("reed_crown")["roof"]["quest"]
    trials = {
        f"{region}.{index:02d}": job["quest"]
        for region, name in TRIAL_REGIONS.items()
        for index, job in enumerate(data(name)["jobs"], 1)
    }
    pump = data("shelf")["pump"]["quest"]
    require("Z06.34" not in trials, "Shelf pump overlaps another assignment")
    trials["Z06.34"] = {"xp": 0, "gold": 0, **pump}
    trials["Z06.35"] = {"xp": 0, "gold": 0, **data("shelf")["tow"]["quest"]}
    for index, quest in enumerate(data("basin_oar")["oar"]["jobs"], 15):
        code = f"Z07.{index:02d}"
        require(code not in trials, f"Basin freight overlaps {code}")
        trials[code] = {"xp": 0, "gold": 0, **quest}
    for label, *cells in rows("REGION"):
        code = label.split(" ", 1)[0]
        if re.fullmatch(r"Z[0-9]{2}", code):
            require(code not in regions, f"Duplicate region {code}")
            regions[code] = label.removeprefix(code + " ")
        elif re.fullmatch(r"Z[0-9]{2}[.][0-9]{2}", code):
            region, seat = code.split(".")
            require(region in regions and 1 <= int(seat) <= REGIONAL_BRIEFS.get(region, 0), f"Invalid regional seat {code}")
            gate, objective, reward = cells
            if region in TRIAL_REGIONS:
                quest = trials.pop(code, None)
                require(quest and label == f"{code} {quest['id']}" and gate.startswith(f"Level {quest['level']} ") and reward.startswith(f"{quest['xp']} XP, {quest['gold']} gold"), f"Trial brief mismatch {label}")
            elif int(seat) > 26:
                quest = extras.pop(label.split()[1], None)
                require(quest and gate.startswith(f"Level {quest['level']} ") and reward.startswith(f"{quest.get('xp', 0)} XP, {quest.get('gold', 0)} gold"), f"Regional brief mismatch {label}")
            yield code, gate, regions[region], objective, reward
    require(not trials, f"Missing trial assignments {list(trials)}")
    require(not extras, f"Missing extra assignments {list(extras)}")
    require(set(regions) == {f"Z{i:02d}" for i in range(1, 19)}, "Missing region")


def main():
    parser = argparse.ArgumentParser(description="Check planned assignments against game data and export matching briefs.")
    parser.add_argument("prefix", nargs="*", help="Optional ID prefixes such as H01 CL06.1 TR13 Z01")
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    items = list(briefs())
    expected = set()
    for key, count, suffixes in [
        ("H", 9, [f"{i:02d}" for i in range(1, 11)]),
        ("CL", 12, "12345"),
        ("TR", 13, "ABC"),
    ]:
        expected.update(f"{key}{i:02d}.{s}" for i in range(1, count + 1) for s in suffixes)
    homeland_rows = {row[0]: row for row in rows("HOMELAND")}
    for code, (job, field, quest_id) in EXTRA_HOMELAND_BRIEFS.items():
        quest = data(job)[field]
        require(quest["id"] == quest_id, f"Missing return quest for {code}")
        require(homeland_rows.get(code, [])[1:3] == [str(quest["level"]), quest["name"]], f"Check return level and title for {code}")
        expected.add(code)
    for region, count in REGIONAL_BRIEFS.items():
        expected.update(f"{region}.{i:02d}" for i in range(1, count + 1))
    actual = {row[0] for row in items}
    require(expected == actual and len(items) == len(actual), f"Duplicate or missing IDs. Check {expected ^ actual}")
    require(all(all(row) for row in items), "Empty brief field")
    for prefix in args.prefix:
        require(any(key.startswith(prefix) for key in actual), f"Unknown prefix {prefix}")
    if args.check:
        plan = (ROOT / "docs" / "EXPEDITION_LEVEL_60.md").read_text()
        for segment, prefix in [("H01–H09", "H"), ("CL01–CL12", "CL"), ("TR01–TR13", "TR"), ("Z01–Z18", "Z"), ("Total", "")]:
            count = sum(key.startswith(prefix) for key in actual)
            require(re.search(rf"^\| {segment} \| [^|]+ \| {count} \| \d+ \|$", plan, re.M), f"Update {segment} brief count to {count}")
        print(f"Checked {len(items)} design briefs, class trees, origin pairings and trade coverage")
        return
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["Plan ID", "Level or gate", "Area of work", "Proposed assignment", "Reward or trade test"])
    out.writerows(row for row in items if not args.prefix or row[0].startswith(tuple(args.prefix)))


if __name__ == "__main__":
    main()
