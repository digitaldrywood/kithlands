# Creature contact on the two crossings

The wolf uses four paw contacts. Each goblin boot projects a heel, an
instep and a toe. Lockjaw has four broad feet and a tapered tail shadow,
and the Tollkeeper has six independent stilt tips. Shadows follow the
final animated joints, including on a slope. The bat and moth project
their wings separately. Their shadows and the Archivist's spread and
lighten as the torso rises. The slime leaves a wider contact on landing.
All eight share the previous predators' single plane per creature.

The camera holds four visitors at each bridge for comparison. Visitors
exist only in this rendering test. The HUD belongs to the hidden hero.
The test fetches both outer region archives before staging the guardians
in Chrome. It does not add them to the initial download for players.
Fish, particles and water keep moving between captures. The toolbar
partially covers Lockjaw, so use the clean views to inspect its feet.

## Reproduce

Use the same profile script in both exports. The baseline uses the
actor, creature motion and predator shader from 3ba61005.

```sh
FIELD_WILDLIFE=pack FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19931 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=19935 scripts/expedition.command web
# In another terminal after the server starts
FIELD_WILDLIFE=pack node client/e2e/expedition-benchmark.mjs 19935
for t in creature_contact bank contacts landing patrol stride highlight; do
  godot --headless --path client/tmp/expedition-19931/game --script "$PWD/scripts/field_${t}_test.gd"
done
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-benchmark.mjs)
FIELD_PORT=19933 scripts/expedition.command build
bash scripts/expedition_browser.sh 19933
FIELD_PORT=19934 scripts/expedition.command app
codesign --verify --strict --deep client/tmp/expedition-19934/Kithlands.app
node client/e2e/expedition-party.mjs 19933 --workshop
node client/e2e/expedition-party-battle.mjs 19933
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" client/tmp/expedition-19934/Kithlands.app/Contents/MacOS/Kithlands
```

## Results

The contact test checks eight rigs at normal and 1.52× scale over a
10.4 cm deck, both banks, turns, attacks, collapse, revival and deck
removal. The mesh landing test across ten families found a peak gap
of 2.22 cm and a resting gap of 3.7 mm. Patrol re-entry matched across
945 mesh comparisons. The ground plane still approximates abrupt ledges.
The native HUD-on p95 changed from 17.08 to 17.10 ms in Glasshouse
Hollow and 17.03 to 17.18 ms in Ashfall Orchard. Browser timings measure
callback spacing. These are held views, not combat performance estimates.

Chrome HUD-on callback p95 moved from 10.0 to 9.7 ms in Glasshouse
and 9.8 to 11.2 ms in Ashfall. The bat is hard to see against the rail
in deep shade, particularly in Chrome. The clearest change is the
broader shadow beneath the Tollkeeper.

In a separate Chrome workshop save, 7 flax, 5 mint and 9 iron retained
one row each after F8 and reload. Auto-pack moved one of two helmets
to Alden and left the second in the company bag. Packs first persisted.
The party battle passed the Boss → direct control → Boss → Normal sequence.

| View | Before | After |
| --- | --- | --- |
| Mac Glasshouse HUD | ![Before](mac-base-fenn.webp) | ![After](mac-final-fenn.webp) |
| Mac Glasshouse clean | ![Before](mac-base-fenn-clean.webp) | ![After](mac-final-fenn-clean.webp) |
| Mac Ashfall HUD | ![Before](mac-base-rook.webp) | ![After](mac-final-rook.webp) |
| Mac Ashfall clean | ![Before](mac-base-rook-clean.webp) | ![After](mac-final-rook-clean.webp) |
| Web Glasshouse HUD | ![Before](web-base-fenn.webp) | ![After](web-final-fenn.webp) |
| Web Glasshouse clean | ![Before](web-base-fenn-clean.webp) | ![After](web-final-fenn-clean.webp) |
| Web Ashfall HUD | ![Before](web-base-rook.webp) | ![After](web-final-rook.webp) |
| Web Ashfall clean | ![Before](web-base-rook-clean.webp) | ![After](web-final-rook-clean.webp) |
