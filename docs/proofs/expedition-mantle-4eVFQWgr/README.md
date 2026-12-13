# Where the collar meets the neck

On `codex/old-mill-3d`, compare against c0221310. Each pair shows
the old fit on the left and the new one on the right. Look at the
front of Alden’s leather collar, the slope of his mail padding, the
linen under Mira’s stole and the outline of Rook’s throat.

![Four pairs at the original pixel scale](compare.jpg)

The nine bodies reuse their original neck rings. Shaping the sides and
the throat adds 48 bytes across the bodies. The four collar bindings turn
inward below the edge, adding 57,364 bytes to wardrobe.glb. These are
uncompressed GLB differences. Custom jaw shapes fade out before the base
of the neck. Beards, braids and high collars still hide some of the change.

## Visual checks

Rows are Alden, Brin, Fenn, Kest, Mira, Oren, Rook, Sol and Vara.

- [Native starter outfits](outfits.jpg) show each class from the front and
  turned 45 degrees. The study crops center on the collar and omit tall crests.
- [Custom jaws](jaws.jpg) show the original broad face, revised broad face
  and revised narrow face, each in two views.
- [Chrome creation](browser.jpg) shows the old pair then the new pair.
  The live turn control and idle animation differ from the studio pose.
- [Chrome touch](touch.jpg) shows front views followed by turns in portrait.
  This was emulated on Mac. No physical Android device was tested.
- [Local Mac tour](release.jpg) includes creation, movement and menus.

## Reproduce

Run from the repository root. Use a fresh output directory for each pass.
The Mac app used a disposable profile. The study uses Godot Compatibility.

```sh
python3 scripts/rebuild_field_art.py --only forge_heroes --only forge_kin --only wardrobe
FIELD_PORT=19974 scripts/expedition.command build
stage=client/tmp/expedition-19974
ln -s "$PWD/shared" "$stage/shared"
for file in art/check_expressions.gd scripts/field_{head,stride,knockdown,support,swim,outfit_motion,motion_storage}_test.gd
do
  godot --headless --path "$stage/game" --script "$PWD/$file"
done
STUDIO_SHOULDERS=all STUDIO_OUT="$(mktemp -d)" godot --path "$stage/game" --resolution 640x640 --script "$PWD/art/expression_studies.gd"
for code in 020000 030000
do
  STUDIO_APPEARANCE="$code" STUDIO_SHOULDERS=1 STUDIO_OUT="$(mktemp -d)" godot --path "$stage/game" --resolution 640x640 --script "$PWD/art/expression_studies.gd"
done
node client/e2e/expedition-headwear.mjs 19974 --faces
node client/e2e/expedition-headwear.mjs 19974 --faces --touch
FIELD_PORT=19975 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19975/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-19975/Kithlands.app/Contents/MacOS/Kithlands
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-headwear.mjs)
```

All ten GLBs reproduced byte for byte. Eight headless studies passed,
including 27 fittings and 36 heads. Both browser runs reached save and
reload. The client passed 880 tests and built with a chunk size warning.
Local captures under client/tmp used mantle-4eVFQWgr, regalia-8JH1rF,
regalia-tZ7KCP and regalia-KYiVIz.
