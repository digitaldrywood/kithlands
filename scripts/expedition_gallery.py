"""Build a portable, offline contact sheet from native journeys and web creation."""
import argparse
import json
from html import escape
from pathlib import Path
from shutil import copyfile
from tempfile import mkdtemp

ROOT = Path(__file__).resolve().parents[1]


def build():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("journey", type=Path, help="Native FIELD_PROOF prefix with FIELD_ORBIT=1")
    parser.add_argument("creator", type=Path, help="Browser prefix with -hero-0.png etc.")
    args = parser.parse_args()
    heroes = json.loads((ROOT / "shared/field_roster.json").read_text())
    classes = {h["trait"]: h for h in heroes}
    sections = []
    files = {}
    for hero in heroes:
        key = hero["id"]
        if not key.isalnum():
            parser.error("Invalid hero ID")
        title = escape(hero["homeland"])
        group = []
        for i, view in enumerate(["arrival", "orbit", "map", *hero["paths"]]):
            if i < 3:
                caption = ["Arrival", "Portrait", "Map"][i]
                prefix, suffix = args.journey, view
            else:
                career = classes[view]
                armor = career.get("starter_armor", career["armor_type"])
                caption = escape(f'{career["title"]} · {armor}')
                prefix, suffix = args.creator, i - 3
            source = Path(f"{prefix}-{key}-{suffix}.png")
            if not source.is_file():
                parser.error(f"Missing {source}")
            name = f"{key}-{i}.png"
            files[name] = source
            group.append(f'<a href="{name}"><img loading="lazy" src="{name}" alt="{title} · {caption}">{caption}</a>')
        sections.append(f'<section><h2>{title} <small>{escape(hero["name"])} · {escape(hero["ancestry"])}</small></h2><div>{"".join(group)}</div></section>')
    out = Path(mkdtemp(prefix="company-gallery-", dir=ROOT / "client/tmp"))
    for name, source in files.items():
        copyfile(source, out / name)
    page = out / "index.html"
    page.write_text("""<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Kithlands · Homelands and starter kits</title>
<style>
*{box-sizing:border-box}body{margin:0 auto;max-width:1520px;padding:3vw;background:#08111a;color:#e6eef0;font:16px/1.5 system-ui}
h1,h2{font:normal clamp(24px,3vw,42px) Georgia,serif;color:#f4ce89;margin:0 0 14px}
h2{font-size:26px}small{font:15px system-ui;color:#a4c6c9;display:inline-block;margin-left:12px}
section{padding:26px 0;border-top:1px solid #35464c}div{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr));gap:14px}
@media(min-width:1000px){div{grid-template-columns:repeat(3,1fr)}}
a{color:#ebd6ab;text-decoration:none;padding:0 0 9px;text-align:center;background:#122332;border:1px solid #294352}
a:hover,a:focus{border-color:#f3c275;color:white}img{display:block;width:100%;aspect-ratio:16/9;object-fit:contain;margin-bottom:9px}
</style><h1>Kithlands · Homelands and starter kits</h1>
<p>Each row of Mac views shows the arrival, a close portrait and the local map. Compare the three level-one outfits below it in Chrome. Select any image for the full capture.</p>
""" + "\n".join(sections) + "</html>")
    print(page)


if __name__ == "__main__":
    build()
