# Ground contact and recovery

Fenn's Frostblade could balance the entire body on one fin. Measuring
only the lowest vertex missed a 43 cm gap at the wrist. The swimmer now
releases the class stance during the roll and rests on the side. A new
test checks the wrist independently of the tail. In the comparison below
the top row shows the original fall and the bottom row shows the correction
at frames 51, 84 and 106.

![Frostblade reaches the bank, settles, then rises](fenn.webp)

The landing review covered 27 starter outfits. Each row below shows a
selection from the same sloping stage. The numeric tests also cover
flat ground, an opposing grade and upgraded gear. Across 27,000 samples
of four swimmer builds on five grades at 30 and 60 Hz, the maximum
resting tail gap was 3.4 mm. Some upgraded outfits still have up to
20 mm of resting clearance.

![All 27 starter outfits at rest](landings.webp)

## Field rendering

One transparent plane per hero shades the body, heels and toes. Each
foot gets narrower, darker contact where it meets the ground. A raised
boot casts a softer patch. Swimming uses the outer fins. During a fall
the separate patches fade into the body shadow. The plane follows the
cached deck height. At a sharp ledge it still approximates a step with
one surface. Enemy shadows remain separate work.

The [previous lamp captures](../expedition-lamplight-K39q6Y8r/README.md)
are the baseline for these held 1280 × 720 crossing views. They use the
same camera and Alden in mail. These measurements preceded the isolated
swimmer correction. HUD-on p95 frame intervals in the [Mac log](mac.txt)
were 17.15 and 17.12 ms. The [Chrome log](web.txt) recorded callback
intervals of 9.9 and 10.1 ms. Browser callbacks do not measure displayed
frame rate. These samples do not cover Android.

| View | Glasshouse Hollow | Ashfall Orchard |
| --- | --- | --- |
| Mac | ![Glasshouse](mac-fenn-clean.webp) | ![Ashfall](mac-rook-clean.webp) |
| Mac HUD | ![Glasshouse](mac-fenn.webp) | ![Ashfall](mac-rook.webp) |
| Chrome | ![Glasshouse](web-fenn-clean.webp) | ![Ashfall](web-rook-clean.webp) |
| Chrome HUD | ![Glasshouse](web-fenn.webp) | ![Ashfall](web-rook.webp) |

## Reproduce from the repository root

Use an empty directory for d. Run the web server in a separate terminal
after native capture. Use a fresh staged export for the playtest.

```sh
FIELD_CROSSING=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19911 PROFILE_OUT="$d/fixed" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_CROSSING=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19912 scripts/expedition.command web
FIELD_CROSSING=1 node client/e2e/expedition-benchmark.mjs 19912
game=client/tmp/expedition-19911/game
for t in stride knockdown contacts pivot landing swim; do
  godot --headless --path "$game" --script "$PWD/scripts/field_${t}_test.gd"
done
for outfit in 1 equipped; do
  STUDIO_OUTFITS=$outfit godot --headless --path "$game" --script "$PWD/scripts/field_knockdown_test.gd"
done
STUDIO_OUT="$d/final-poses" STUDIO_OUTFITS=1 godot --path "$game" --resolution 496x400 --script "$PWD/scripts/field_knockdown_test.gd"
FIELD_PORT=19913 scripts/expedition.command build
bash scripts/expedition_browser.sh 19913
node client/e2e/expedition-party-battle.mjs 19913
FIELD_PORT=19914 scripts/expedition.command app
app=client/tmp/expedition-19914/Kithlands.app
codesign --verify --strict --deep "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" "$app/Contents/MacOS/Kithlands"
```
