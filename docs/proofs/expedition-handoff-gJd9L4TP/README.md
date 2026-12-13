# Switching heroes under pressure

During the Iron Steward fight press **F3**, then **9** immediately. Mira should release Moonwell. Press **F1**, then **9** for Alden's Watch Cord. On a touchscreen tap the corresponding portrait and then the last skill before the backpack.

[Keyboard](keys.webp) · [Emulated touch](portrait.webp) · [Metal](native.webp)

The previous build sent rally while Mira took control and lost the cast. The roster now includes each founder's server skill ID. Slot nine resolves the incoming hero at input time. The remaining eight buttons keep their party-wide mappings. A failed connection clears the pending switch. Readiness, effects, cooldowns and the controlled hero remain authoritative on the server.

The browser test held Mira's request in flight while activating the last skill. For the return it held the preceding poll so the leader and action left in a single request. Both runs verified the request ID, responding hero, cooldown and a single matching release event. A separate channel test ordered Rook's cast and transferred control during it. The ordinary battle test checked automatic Boss, direct control and return to Normal. Metal used the same save fixture and real field server with both keys delivered together. A fixed screenshot timer initially captured the previous response. The repeat waited for the corresponding event before capturing each frame.

~~~sh
FIELD_PORT=20193 scripts/expedition.command build
for test in party_lesson_test field_save_queue_test; do
  godot --headless --path client/tmp/expedition-20193/game --script "$PWD/scripts/$test.gd"
done
node client/e2e/expedition-party-battle.mjs 20193 --heritage
node client/e2e/expedition-party-battle.mjs 20193 --heritage --touch
node client/e2e/expedition-party-battle.mjs 20193 --channel
node client/e2e/expedition-party-battle.mjs 20193
(cd server && go test ./cmd/mill_preview -run 'TestFieldAncestry|Test.*(Profile|Handoff|Channel)' -count=1)
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
~~~

The HUD test also covers a depleted outgoing hero, unordered roster entries, a rapid reversal and missing incoming identity. The server test checks all nine founders. These runs used a Mac. Physical touch hardware remains untested.

## Reading the floor through two spells

[Before and after on Metal](runes.webp) shows Moonwell alone on the left and Watch Cord overlapping it on the right. The old releases occupy the top row. Mira's petals now have a curved, transparent fold. Alden's two gold strands wind around each other. Both leave an opening under the party so that the red enemy focus ring and the position of each hero remain visible. These are live captures at slightly different phases.

[Drill entrance](brief.webp) · [Keyboard](cord.webp) · [Portrait touch emulation](touch.webp)

[All nine effects](gallery.webp) use the same terrain gradient as the party and a lower transparent draw priority than the red warning disc. Each pair shows normal and reduced motion at 0.43 seconds on a sloped test grid. The rows cover Alden, Rook and Mira, then Brin, Kest and Fenn, then Vara, Oren and Sol. Reduced motion keeps the static motif, fades it in and out, dims the initial light and removes spinning, traveling waves and flying sparks. The gallery tests the placement and draw order with a synthetic warning. The live Ninth Lock drill tests two overlapping powers. Additional region-specific boss effects and physical tablet testing remain open.

~~~sh
FIELD_PORT=20195 scripts/expedition.command build
out=$(mktemp -d "$PWD/client/tmp/powers-XXXXXXXX")
godot --headless --path client/tmp/expedition-20195/game --script "$PWD/scripts/field_heritage_test.gd"
STUDIO_OUT="$out" godot --path client/tmp/expedition-20195/game --script "$PWD/scripts/field_heritage_test.gd" --resolution 520x360 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
node client/e2e/expedition-party-battle.mjs 20195 --heritage
node client/e2e/expedition-party-battle.mjs 20195 --heritage --touch
node client/e2e/expedition-party-battle.mjs 20195 --brief --heritage
make test
make balance-sim
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~

The full Go suite passed, including mill_preview in 497.510 seconds. The balance simulator completed 200 battles per level for levels 1–20 with seed 42. This is the repository balance smoke test. The interactive drill separately exercises Expedition combat. All 880 client tests passed and Vite built with the existing chunk size warning.
