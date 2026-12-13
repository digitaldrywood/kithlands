# Reading the party fight · December 13

Branch `codex/old-mill-3d`, following 63a88219. User request, no issue number.
The three casts can overlap. Look for bronze links around a pinned enemy,
paired trails on quickened allies and a gold shield on the protected hero.
Each sound fires once on release. Restoring a save restores the remaining
effect without playing the cast again. Reduced motion holds the shapes still.

[Mac drill](mac.webp) · [Chrome drill](browser.webp) · [Portrait touch](touch.webp)

The native capture observed all three effects start and clear. The browser
runs checked the action icons, release events and overlapping timers through
leader changes. A later portrait frame showed the selected enemy at the edge
when controlling a backliner. The opening shot alone doesn't test that.

[Glasshouse Hollow](fenn.webp) and [Ashfall Orchard](rook.webp) show packaged
Mac above Chrome at impact with HUD. The cameras and warning timers differ
slightly. These are encounter checks, not pixel comparisons.

## Reproduce

From the repo root with Godot, Go, Node and the export templates installed:

```sh
make test
make balance-sim
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^Test(Hybrid.*|TechniqueSignatures|CareerFollowThrough|RangedExchange)$' -count=1 -timeout=15m)
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
python3 scripts/expedition_assets.py
FIELD_PORT=20305 scripts/expedition.command build
for t in powers signature class_picker audio_mix; do
  godot --headless --path client/tmp/expedition-20305/game --script "$PWD/scripts/field_${t}_test.gd"
done
godot --headless --path godot --script "$PWD/scripts/field_identity_test.gd"
node client/e2e/expedition-party-battle.mjs 20305 --hybrids --headless
node client/e2e/expedition-party-battle.mjs 20305 --hybrids --headless --touch
node client/e2e/expedition-landmarks.mjs 20305 --battle
bash scripts/expedition_browser.sh 20305
FIELD_PORT=20306 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20306/Kithlands.app
d=$(mktemp -d "$PWD/client/tmp/impact-XXXXXXXX")
for hero in fenn rook; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$d/$hero" client/tmp/expedition-20306/Kithlands.app/Contents/MacOS/Kithlands
done
```

For the native drill, serve a disposable copy of the package's hybrids.json
with mill_preview on port 20318 in field mode. Run
`FIELD_PORT=20318 STUDIO_OUT="$d" godot --resolution 1280x720 --max-fps 60 --path client/tmp/expedition-20305/game --script "$PWD/scripts/field_signature_capture.gd"`.
