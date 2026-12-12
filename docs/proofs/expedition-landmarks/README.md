# The High Pines and Moonfen Crossing

## Return markers

Kest is on top and Oren below. The left column shows Chrome at `0ca6cc29`.
On approach, the camera faded each crystal as foreground scenery. The right
column shows the carvings and crystals 62 cm farther back within the same
brass rings. The hero can stand inside the ring and see the return stone.
Both interactions keep their original positions.

![Kest and Oren return stones before and after the adjustment](gates.webp)

## First quests

The left column shows each new hero arriving. On the right, Kest follows
boot prints and feathers between the ferns. Oren finds a seed above the
lily basin surrounded by tuned reeds.

![Arrivals and close views of the two quest clues in Chrome](quests.webp)

## Reproduce the browser checks

Run from the repository root with the client dependencies installed. Choose
an unused build number to keep other exports intact.

```sh
FIELD_PORT=47244 ./scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 47244
```

The Playwright script starts two individual loopback previews on OS-assigned
ports. It creates fresh saves and Chrome profiles under `client/tmp`. Hero
creation and waypoint commands use the preview's own step endpoint. Chrome
renders each streamed settlement, receives the hero's position, hides the HUD
and zooms for inspection. Check the six original PNGs in the printed folders.
The assertions cover pack integrity, successful responses, client errors
and arrival within 20 cm of each waypoint. Visual review remains necessary.

These captures used Godot 4.7.2 and Chrome WebGL 2 on Apple silicon on
2026-12-12. The tested export delivered 944,914 bytes for Kest and 1,927,140
bytes for Oren in their individual landscape packs. Separate Mac Metal
walkthroughs confirmed both revised gates and first clues. Other camera
angles can still hide objects when they block the hero.
