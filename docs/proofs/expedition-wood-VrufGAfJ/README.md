# Kest and Oren in motion

[Front](front.webp) and [profile](side.webp) compare fixed Mac Metal studio poses. The left column shows 5284f96e. The right shows the new model. Kest has three overlapping rows of feathers over the beak. Oren's split grain now curves around the mouth and down the jaw. A knot forms the bridge of the nose. The lips tighten with the focus expression.

[Eye contact](eyes.webp) shows the two glances on either side of rest, then focus, half blink and full blink for each hero. The iris, pupil and highlight travel together on a curved surface. The previous meshes buried the moving details in the eye. In the default left glance, only 45% of the samples from one of Oren's eyes cleared the surrounding mesh. Now both clear about 80%. The sample distribution changed with the geometry. These percentages measure vertex visibility, not screen area. All 72 checks passed across nine heroes, four appearances and two directions.

[Desktop Chrome](web.webp) and [portrait touch emulation](touch.webp) show the creator. The poses vary with idle motion. The feathers and jaw still have angular edges, especially in profile. Physical tablet play remains unverified.

## Reproduction

The two GLBs grew by about 91 KiB combined before import. A full forge reproduced all seven kin assets byte for byte. The studio and desktop builds used a two-character export. The full export used for portrait had identical geometry and binary buffers with different Blender mesh name suffixes.

~~~sh
python3 scripts/rebuild_field_art.py --only forge_kin
FIELD_PORT=20246 scripts/expedition.command build
node client/e2e/expedition-headwear.mjs 20246 --faces --touch
node client/e2e/expedition-headwear.mjs 20244 --faces
node client/e2e/expedition-loot.mjs 20244 --battle --return --prompt
node client/e2e/expedition-loot.mjs 20240 --cycle --click
(cd server && go test ./cmd/mill_preview -run 'Test(Loot|Hunt|Tempest|.*FullBag)' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
test -e client/tmp/expedition-20246/shared || ln -s "$PWD/shared" client/tmp/expedition-20246/shared
for file in art/check_{expressions,gaze}.gd scripts/field_{head,stride,knockdown,support,swim,outfit_motion,motion_storage,loot_select,loot_order,loot_window,loot_pose}_test.gd; do
  godot --headless --path client/tmp/expedition-20246/game --script "$PWD/$file" || exit 1
done
~~~

## Loot regression

After a Mill Bat fight, open its golden sparks with **Y** or select the prompt. [Take only the coins](loot.webp), restart and open the pouch. The same item should remain. Loot all clears the prompt. Auto-loot starts off and can be changed in the panel or Satchel. A separate two-enemy run checked selection, automatic collection and remembering the preference after restart.
