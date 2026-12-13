# From cast to contact

User request on `codex/old-mill-3d` after 2ee63b1c. No issue number.

## Read a fight

Launch **Range drill.command** in the browser package. The Copper Thief
throws first. Look for warm sparks on Alden and green vanes on the thief
when Alden answers. **F8** opens practice. Select **Retry fight** to reset.

[Five Chrome frames per hit](flight.webp) show the two reactions from the
same exchange. The hit points change when Go resolves the attack. The local
flight, sound and recoil cannot inflict additional damage. In a [second
native fight](party.webp), read left to right for acid on the tank, an ember
and a leaf on the Moss Jelly. These are three separate moments. The small
hits use the existing mesh on each recipient. A small hit during a larger
spell keeps the larger effect visible.

[Healing comparison](healing.webp) shows the same 4.32 m Oathkeeper cast,
at age 0.476 in both views. The first has a flare traveling over an arc.
Below it, reduced motion gives a steady narrow ribbon with a gentle fade.
[Targeting comparison](marker.webp) shows the old direction arrow on the
left and the health marker on the right. The quest panel ends above the
thief. The reticle and floating combat numbers now share that measured edge.

[Mac and Chrome](benchmarks.webp) show Glasshouse Hollow above Ashfall
Orchard, at impact with the interface on. The Mac app is ad hoc signed
for local play. Native project captures on the M1 Max printed a one-time
OpenGL sampler warning. No missing texture was evident in these frames.
Touch checks used Chrome emulation. Physical tablet validation remains open.

## Check the timing

The shader reaches the destination at age 1 / 1.36. In
[feedback.gd](../../../godot/feedback.gd), the first tween follows the
recipient up to that age. Only the age advances during the remaining fade.
Removing the recipient or moving it at least three metres from its starting
point before contact cancels the local reaction. The tests step real Godot
tweens through moving, disappearing and relocated targets for normal and
reduced motion. They check both a thrown stone and a heal.

```sh
for suite in field_target field_flight field_reticle combat_text field_cast_impact field_bloom field_support; do
  godot --headless --path godot --script "$PWD/scripts/${suite}_test.gd" || exit 1
done
python3 scripts/expedition_assets.py
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20340 scripts/expedition.command build
pkg=$(bash scripts/expedition_browser.sh 20340)
FIELD_PORT=20341 scripts/expedition.command app
app="$PWD/client/tmp/expedition-20341/Kithlands.app"
codesign --verify --deep --strict "$app"
node client/e2e/expedition-party-battle.mjs 20340 --lane --headless --contacts
node client/e2e/expedition-party-battle.mjs 20340 --lane --headless --touch --contacts
node client/e2e/expedition-party-battle.mjs 20340 --hybrids --headless --touch
node client/e2e/expedition-landmarks.mjs 20340 --battle
study=$(mktemp -d "$PWD/client/tmp/flight-XXXXXXXX")
for hero in fenn rook; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$study/$hero" "$app/Contents/MacOS/Kithlands"
done
```

Use the generated package in the same shell. Each native run below starts
its own local server with a read-only practice fixture. The fixed step
makes short shots easier to sample. These are visual checks, not FPS tests.

```sh
capture_flight() (
  set -eu
  out=$(mktemp -d "$study/capture-XXXXXXXX")
  "$pkg/field" -field -create -drill -shared "$pkg/shared" -save "$1" -port 0 -report-port > "$out/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  for i in {1..100}; do test -s "$out/port" && break; sleep .1; done
  script=$2
  still=$3
  shift 3
  FIELD_PORT=$(head -1 "$out/port") STUDIO_OUT="$out" FIELD_CONTACTS=1 FIELD_STILL="$still" \
    godot --fixed-fps 60 --path godot --script "$PWD/scripts/field_${script}_capture.gd" -- "$@"
)
for still in 0 1; do
  capture_flight "$pkg/lane.json" shot "$still"
  capture_flight "$pkg/hybrids.json" mend "$still"
done
(cd server/cmd/mill_preview && KITHLANDS_PARTY_FIXTURE="$study/party.json" go test . -run '^TestPartyFixture$' -count=1)
python3 - "$study" <<'PY'
import json, pathlib, sys
folder = pathlib.Path(sys.argv[1])
state = json.loads((folder / "party.json").read_text())
state.update(Leader=1, Target="reedling", Members=[dict(x=12,z=17.6)]*3, Attack=[6,2.85,1.05])
next(f for f in state["Foes"] if f["id"]=="reedling").update(Chasing=True,Timer=1.9)
(folder / "magic.json").write_text(json.dumps(state))
PY
capture_flight "$study/magic.json" shot 0 leaf acid ember
```
