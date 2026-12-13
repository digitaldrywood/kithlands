# Picking up a drop and wearing a mantle

[Mill Bat, left to right](loot.webp) · The party earns XP on defeat. Six gold and a Stonecut edge stay at the mill. Tap the prompt, take the coins, then close. The sparkles remain. After restarting the server, a pouch still holds the edge. Taking it clears the marker. A separate portrait run enabled auto-loot and verified the balance, item count and preference after restart. The mantle study below uses a separate test save.

[Rear camera](route.webp) · Chrome, before above and after below. Idle, then two sprint samples. A cyan spot on the old coat disappeared and returned twice when toggling weather particles on a held frame. The weather shader now fades motes in front of party members and the target. The loot sparkle is separate. The samples show the same route, not synchronized animation frames.

[Compare all nine](cut.webp) · Metal, original left and revised right. Alden, Rook and Mira above Brin, Kest and Fenn, then Vara, Oren and Sol. [Turning](turn.webp) uses the same order. The studio uses synthetic equipment for comparison. The browser uses a seeded item roll and the server equip action. Stock fabric spans about 0.77–1.26 m. Measuring it per mesh keeps the neck fixed and lets each hem move through its full range. The new shared mesh has 931 vertices and 1,728 triangles per cloak. This is procedural motion, with no general garment collision simulation.

[Glasshouse Hollow and Ashfall Orchard](bench.webp) · Metal left, Chrome right. HUD on then off in each location. These are still views on one M1 Max. Reported HUD rates were about 60 fps native (capped) and 120 fps in Chrome. These scenes do not measure crowded combat or tablet performance.

## Reproduce from the repository root

Use unused ports and fresh output directories. Stop the profile server when finished.

```sh
FIELD_PORT=20285 scripts/expedition.command build
node client/e2e/expedition-loot.mjs 20285 --battle
node client/e2e/expedition-loot.mjs 20285 --battle --return --prompt
node client/e2e/expedition-loot.mjs 20285
node client/e2e/expedition-cloak.mjs 20285 --headless
for hero in brin sol; do
  node client/e2e/expedition-cloak.mjs 20285 --headless --stock --hero=$hero
done
game=client/tmp/expedition-20285/game
for test in gear drape outfit_motion; do
  godot --headless --path "$game" --script "$PWD/scripts/field_${test}_test.gd"
done
out=$(mktemp -d "$PWD/client/tmp/cloth-XXXXXXXX")
STUDIO_OUT="$out" godot --path "$game" --resolution 1260x720 --rendering-method forward_plus --rendering-driver metal --script "$PWD/scripts/field_cloak_study.gd"
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20286 PROFILE_OUT="$out/native" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20287 scripts/expedition.command web
# In a second terminal
node client/e2e/expedition-benchmark.mjs 20287
```

The gear check built 1,888 models from 78 items and seven cuts. The drape test covers nine ancestries, shelter, gusts, turns and restoration. The motion check covers 27 outfits. One native OpenGL compatibility diagnostic about a zero texture appeared both before and after the change. The matched Mac captures use Metal.
