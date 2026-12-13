# Read the full item name before pickup

The Mac tour showed a longbow with its suffix cut off. The new layout
keeps the original type size, wraps the name and moves the detail line
below it. A short row still uses 58 logical pixels. The footer stays in
place when long lists scroll.

The first study uses four synthetic items and gold. From left to right
the images show the old window, the revised window and the last row.
The test initially failed on clipping and overlapping label bounds.
It now checks the visible lines, bounds, scrollbar and the ID attached
to the bottom row after scrolling.

![Before, after and scrolled](test.webp)

Chrome used an isolated save with an intentionally long item suffix.
The desktop view shows the gold and the complete item name. The portrait
view shows the same item after taking only gold. Touch pickup delivered
the same item to the bag. The desktop and portrait captures used 1280×720
and 840×1020. Touch was emulated.

![Mouse and portrait touch](browser.webp)

## Run locally

Use a staged project from the [fallen enemy tests](../expedition-fallen-SX2uFAaF/README.md)
and an ordinary browser export. The test writes to a disposable save.

```sh
d=$(mktemp -d)
for size in 1280x720 840x1020; do
  LOOT_OUT="$d/$size" godot --path client/tmp/expedition-20070/game --resolution "$size" --script "$PWD/scripts/field_loot_window_test.gd"
done
FIELD_PORT=20072 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20072/field ./cmd/mill_preview)
pkg=$(bash scripts/expedition_browser.sh 20072)
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --long-name --click
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --battle --return
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --return
FIELD_PORT=20075 scripts/expedition.command app
app=client/tmp/expedition-20075/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" "$app/Contents/MacOS/Kithlands"
(cd client && npm test && npm run build && npx prettier --check e2e/expedition-loot.mjs)
```
