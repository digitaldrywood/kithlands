# Fighting with a wall behind you

User request on `codex/old-mill-3d`, following 4d773967. No issue number.

## Try it

In **Class drill.command**, stay on Kest until the others settle. Brin should
move to a clear shooting position. Watch Alden's free hand for the gold
four-pointed crest. Use F3 to take over, then F1 to hand control back.
The visual release comes from the animated palm or fitted shield. Damage and
healing still happen on the server clock. When Alden takes point without a
tank the close swing has a contact pose instead.

[Native flight](sun.webp) · [Chrome near impact](release.webp) · [Portrait handoff](portrait.webp)

At a wall, two rows of positions can be completely blocked. The earlier
fallback put both companions on the tank, 1.5 m from the enemy. The Go
regression places a wall one metre behind the tank and checks two trios,
three formations and both one and two open sides. All six subtests failed
on the previous code. All twelve layouts now leave the controlled tank in
place, keep companions apart and at least 4.5 m from the foe, and retain a
clear healing line. The fallback can still close ranks in a narrow passage
where neither side is available. The screenshots show the drill. The wall
layouts use synthetic navigation meshes in the Go test.

## Compare outfits

[All 38 Chrome previews](creator.webp) follow the order in field_roster.json.
[Native fittings](fittings.webp) show the four Oathkeepers above the four
Skalds, with Kest and Fenn as Ironbound on the right. Look for a gilded
sun over pale steel, strings over red pleats and a dark ribbed bridge.
Replacing the shoulder slot hides these pieces. Removing it restores them.
The two source GLBs grew by 488,000 bytes together. The entire initial
Brotli pack went from 14,253,531 to 14,454,208 bytes between local exports
20308 and 20327, including code changes.

[Recovery on a slope](rise.webp) shows Kest in the new feather panels and
Fenn with upgraded gear. Fenn's carried gear previously passed up to 94 mm
through the bank. It now stays stowed longer while the swimmer gets up.
The sampled starter contact error on walking rigs peaked at 10.4 mm during
motion and 3.4 mm at rest across three slopes. The swimming rig intentionally
hovers. The contact sampler excludes decorative shoulder trim and flexible
capes. It checks rigid mesh vertices and articulated soles.

## Reproduce

Run from the repository root. Use an empty scratch directory for Blender
so the checked-in GLBs stay untouched while experimenting.

```sh
d=$(mktemp -d "$PWD/client/tmp/sunrise-XXXXXXXX")
for model in wardrobe career_mantles; do
  FORGE_OUT="$d" /Applications/Blender.app/Contents/MacOS/Blender --background --factory-startup --python-exit-code 1 --python art/$model.py
done
godot --headless --path godot --import
for t in signature finish mantle support volley head reversal limb outfit_motion landing; do
  godot --headless --path godot --script "$PWD/scripts/field_${t}_test.gd"
done
for mode in 1 equipped; do
  STUDIO_OUTFITS="$mode" godot --headless --path godot --script "$PWD/scripts/field_knockdown_test.gd"
done
STUDIO_OUT="$d/film" STUDIO_TAKE=alden-oath,rook-oath,brin-oath,sol-oath,brin-song,fenn-song,vara-song,oren-song,kest-anchor,fenn-anchor STUDIO_OUTFITS=1 godot --path godot --script "$PWD/scripts/field_knockdown_test.gd"
make test
make balance-sim
(cd server && go test ./cmd/mill_preview -run '^Test(CombatPosition.*|Enemy.*|Ranged.*|FrontlineFallback|Hybrid.*|.*[Ff]ormation.*|.*[Mm]arch.*)$' -count=1)
python3 scripts/expedition_assets.py
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20327 scripts/expedition.command build
pkg=$(bash scripts/expedition_browser.sh 20327)
node client/e2e/expedition-headwear.mjs 20327 --paths
node client/e2e/expedition-party-battle.mjs 20327 --hybrids --headless --sun
node client/e2e/expedition-party-battle.mjs 20327 --hybrids --headless --touch
FIELD_PORT=20328 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20328/Kithlands.app
cp "$pkg/hybrids.json" "$d/party.json"
client/tmp/expedition-20327/field -field -drill -port 20322 -shared "$PWD/shared" -save "$d/party.json" &
host=$!
FIELD_PORT=20322 STUDIO_OUT="$d" godot --resolution 1440x900 --max-fps 60 --path client/tmp/expedition-20327/game --script "$PWD/scripts/field_sun_capture.gd"
kill "$host"
```

## Benchmark smoke test

[Glasshouse Hollow and Ashfall Orchard](benchmarks.webp) show the signed
local app on the left and Chrome on the right. The screenshots caught the
same enemy health and distance. The profile names, lighting and framing
differ. These are HUD-on regression checks. The original matched HUD-off
benchmark gate still applies to broad environmental changes.

```sh
node client/e2e/expedition-landmarks.mjs 20327 --battle
for hero in fenn rook; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$d/$hero" client/tmp/expedition-20328/Kithlands.app/Contents/MacOS/Kithlands
done
```
