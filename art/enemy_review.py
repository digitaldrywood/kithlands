"""Make repeatable native enemy contact sheets from the imported Godot project."""

import argparse
import json
import os
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
POSES = ("idle", "pursuit", "tell", "impact", "recoil", "collapse", "warning")


def field(key):
    return json.loads((ROOT / "shared" / f"field_{key}.json").read_text())


def lineup():
    """Keep render identities, including actor IDs for accessories, in shared data."""
    rows = []
    native = set()
    chronicles = field("chronicles")
    for story in field("origins")["stories"]:
        habitat = story.get("habitat")
        if habitat:
            native.add(story["id"])
            for encounter in habitat["encounters"]:
                guard = encounter["variant"] == "guardian"
                record = chronicles[story["id"]]
                kind = record["foe"] if guard else story["steps"][encounter["step"]][0]
                rows.append(
                    {
                        "kind": kind,
                        "livery": record["livery"] if guard else "",
                        "model": habitat["model"],
                        "id": story["id"],
                        "variant": encounter["variant"],
                        "name": encounter["name"],
                        "group": "Native",
                    }
                )
    for key, story in chronicles.items():
        if key not in native:
            rows.append(
                {
                    "kind": story["foe"],
                    "id": key,
                    "name": story["guard"],
                    "livery": story["livery"],
                    "group": "Chronicle",
                }
            )
    for contract in field("contracts"):
        if contract["id"] not in native:
            for stage in contract["stages"]:
                if stage.get("elite"):
                    rows.append(
                        {
                            "kind": stage["kind"],
                            "id": contract["id"],
                            "name": stage["elite"],
                            "livery": stage["livery"],
                            "group": "Contract",
                        }
                    )
    foes = {}
    for source in ("combat", "wilderness", "reckoning", "ninth_lock", "sunwash"):
        foes.update(field(source)["foes"])
    crossing = field("crossing")["tale"]
    foes[crossing["guardian"]] = crossing["keeper"]
    patrol = {
        p["id"]: p["kind"]
        for src in ("world", "wilderness", "frontier")
        for p in field(src)["patrols"]
    }
    for kind, foe in foes.items():
        row = {"kind": kind, "id": kind, "name": foe["name"], "group": "Field"}
        if "model" in foe:
            row.update(model=foe["model"], livery=foe["livery"], group="Regional")
        if kind == "lock_steward":
            row["id"] = "lock_captain"
        rows.append(row)
    for hunt in field("hunts")["targets"]:
        rows.append(
            {
                "id": hunt["id"],
                "name": hunt["name"],
                "livery": hunt["livery"],
                "kind": patrol[hunt["id"]],
                "group": "Hunt",
            }
        )
    for actor_id, kind in patrol.items():
        if actor_id.startswith("cf_") and actor_id != "cf_boss":
            rows.append(
                {"id": actor_id, "kind": kind, "name": actor_id, "group": "Crownwater"}
            )
    vault = field("vault")
    chambers = vault["spine"] + [r for branch in vault["branches"] for r in branch]
    for room in chambers:
        if "enemy" in room and room["id"] not in ("pool", "flood"):
            key = "vault_" + room["id"]
            rows.append(
                {
                    "id": key,
                    "kind": room["enemy"],
                    "name": room["name"],
                    "group": "Vault",
                }
            )
    rows.append(
        {
            "id": "drowned",
            "kind": vault["sentinel"],
            "name": next(p["name"] for p in field("world")["patrols"] if p["id"] == "drowned"),
            "group": "Vault",
        }
    )
    for row in rows:
        row.update(x=0, z=0, hp=1, level=1, cast="")
    return rows


def render(project, out, rows):
    path = out / "lineup.json"
    if path.exists():
        raise FileExistsError("Select a fresh output directory or use --reuse.")
    path.write_text(json.dumps(rows, indent=2))
    subprocess.run(
        [
            os.environ.get("GODOT", "godot"),
            "--path",
            project,
            "--script",
            ROOT / "art/creature_studies.gd",
            "--resolution",
            "96x96",
            "--rendering-method",
            "forward_plus",
            "--rendering-driver",
            "metal",
            "--audio-driver",
            "Dummy",
            "--max-fps",
            "45",
        ],
        check=True,
        env={**os.environ, "STUDIO_OUT": str(out), "STUDIO_LINEUP": str(path)},
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("out", type=Path)
    parser.add_argument("--project", type=Path, default=ROOT / "godot")
    parser.add_argument("--reuse", action="store_true")
    args = parser.parse_args()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    rows = lineup()
    if args.reuse:
        if json.loads((out / "lineup.json").read_text()) != rows:
            parser.error(
                "Saved lineup differs from current data. Render into a fresh directory."
            )
    else:
        render(args.project.resolve(), out, rows)
    sheets(out, rows)


def measure(out, index):
    boxes = []
    for pose in POSES[:-1]:
        path = out / f"{index:03d}-{pose}.png"
        with Image.open(path) as image:
            box = image.getbbox()
            if not box or min(box) <= 0 or max(box) >= 512:
                raise ValueError(f"empty or cropped pose at {path} {box}")
            boxes.append(box)
    left, top, right, bottom = zip(*boxes)
    area = min(left), min(top), max(right), max(bottom)
    return area, bottom[0] - top[0]


def sheets(out, rows):
    # Keep all poses registered within each row. One common idle height per
    # body exposes silhouette changes that would otherwise read only as size.
    width, height, margin = 184, 144, 196
    small = ImageFont.load_default(size=14)
    large = ImageFont.load_default(size=17)
    for title, kinds in {
        "habitats": ["kiln_newt", "reef_mantis"],
        "guardians": ["lockjaw", "tollkeeper", "boss", "archivist"],
        "wolf": ["wolf"],
        "goblin": ["goblin"],
        "slime": ["slime"],
        "bat": ["bat"],
    }.items():
        ids = [
            i for i, row in enumerate(rows) if row.get("model", row["kind"]) in kinds
        ]
        ids.sort(
            key=lambda i: (
                kinds.index(rows[i].get("model", rows[i]["kind"])),
                rows[i]["group"] != "Field",
                rows[i]["group"],
            )
        )
        bounds = {i: measure(out, i) for i in ids}
        fit = min(
            min((width - 14) / (x1 - x0), (height - 14) / (y1 - y0)) * h
            for (x0, y0, x1, y1), h in bounds.values()
        )
        sheet = Image.new(
            "RGB", (margin + 8 * width, 44 + height * len(ids)), "#16212a"
        )
        draw = ImageDraw.Draw(sheet)
        draw.text((14, 13), title.upper(), "#ffcd88", large)
        for col, header in enumerate(("silhouette", *POSES)):
            draw.text(
                (margin + (col + 0.5) * width, 22),
                header.title(),
                "#ffcd88" if col == 7 else "white",
                large,
                anchor="mm",
            )
        for j, i in enumerate(ids):
            row = rows[i]
            y = 44 + height * j
            box, idle = bounds[i]
            label = row["name"].split(",")[0]
            tag = row.get("variant", row["group"])
            if tag == "Crownwater":
                label = field("confluence")["wardenNames"].get(label, label)
            draw.text((14, y + 36), tag.upper(), "#ffcd88", small)
            draw.text((14, y + 60), label, "white", small)
            draw.text((14, y + 86), row.get("model", row["kind"]), "#9fb8c8", small)
            for col, pose in enumerate(("idle", *POSES)):
                x = margin + width * col
                color = "#c6d0cd" if col == 0 else ("#455059" if j % 2 else "#3d4752")
                draw.rectangle((x, y, x + width - 2, y + height - 2), color)
                with Image.open(out / f"{i:03d}-{pose}.png") as source:
                    if pose == "warning":
                        pic = source.convert("RGB").resize(
                            (height - 2,) * 2, Image.Resampling.LANCZOS
                        )
                        sheet.paste(pic, (x + (width - pic.width) // 2, y))
                    else:
                        pic = source.crop(box)
                        size = tuple(round(v * fit / idle) for v in pic.size)
                        pic = pic.resize(size, Image.Resampling.LANCZOS)
                        at = (
                            x + (width - pic.width) // 2,
                            y + (height - pic.height) // 2,
                        )
                        sheet.paste(
                            pic if col else Image.new("RGB", size, "#13202b"),
                            at,
                            pic.getchannel("A"),
                        )
        sheet.save(out / f"{title}.webp", quality=91)
        print(title, len(ids), "rows at", round(fit), "px idle")


if __name__ == "__main__":
    main()
