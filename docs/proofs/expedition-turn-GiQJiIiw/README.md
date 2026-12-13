# A short step through a half turn

Try it in the [local preview](http://127.0.0.1:20031/). Press **H** for
a clear view. Walk forward, stop and tap the opposite direction. The
hero should finish facing the way you tapped, even when the last position
arrived before the hips finished turning. Press **H** to restore the HUD.

## Same step on two Mac builds

![Top row stops partway through the turn. Bottom row completes the turn.](native.jpg)

Alden starts facing right and takes one 30 cm step left. These views
use the same stationary camera before movement and at frames 6, 12, 18
and 60 at 60 Hz. The top row uses the previous game from 6b9487b1.
Both runs reached x = −0.30 m at frame 6 and stayed there. The old
heading remained at 147.94°. The revised heading reached 269.91°.
The intended heading is 270°. The solver keeps the outstanding bearing
only while the hero still needs to turn. Targeting, gathering, collapse
or teleporting clears it. A purely vertical offset gives no bearing.

The isolated regression used turns at 30, 60 and 120 Hz. The original
missed by 119.4°, 120.8° and 126.9°. All three finished within 0.11°
after the change. Those figures come from a separate headless test with
a shorter initial idle than the rendered comparison. See
`client/tmp/turn-audit-4gAxfzmN/{before-turn,after-turn}.log`.

## Live Chrome movement

![Alden turning on foot and Fenn turning with a tail in Chrome](chrome.jpg)

The browser test creates a character in a temporary server, walks down,
waits and asks for the reverse direction until the first changed position.
The images are crops of approach, turn-0, turn-2, turn-4 and rest.
Alden returned 0.574 m. Fenn returned 1.234 m. Screenshots use live
input and vary with frame and network timing. The Mac comparison above
isolates the original failure at a fixed distance.

## Hearing the step

The previous mixer played a sound for every 1.12 metres of travel.
Alden and Brin have different strides. The new sound originates at
the supporting ankle when it plants. A swimming hero cues the water
sound on each moving half sweep. Only the living leader feeds these
cues to the mixer. Switching control does not carry a distance counter
into the new hero.

At 30 and 60 Hz the same nine-metre route gave six contacts for Brin,
six strokes for Fenn and seven contacts for each other founder.
The regression checks each step against a planted foot within 6 cm,
then checks for silence at rest and after a 50 m warp. These counts
measure animation events. The mixer can suppress closely spaced sounds.
The headless audio test checks the terrain and clothing layers separately.
The outfit motion suite measured a peak support displacement of 14.2 mm
over 27 outfits. The cross-slope reversals measured 0.06 mm peak drift
during planted contact.

## Repeat the checks

Use a fresh port for the export. These commands ran on an Apple M1 Max
with Godot 4.7.2. The checks use the staged game because the unprepared
source cache was missing imported textures.

```sh
FIELD_PORT=20031 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20031/field ./cmd/mill_preview)
base=client/tmp/expedition-20031
mkdir -p "$base/shared"
cp shared/field_roster.json "$base/shared/"
for t in stride audio pivot motion outfit_motion swim reversal; do
  godot --headless --path "$base/game" --script "$PWD/scripts/field_${t}_test.gd" || exit 1
done
STUDIO_SHORT=alden STUDIO_OUT="$(mktemp -d)" godot --path "$base/game" --script "$PWD/scripts/field_pivot_test.gd" --resolution 96x96 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
(cd client && npx prettier --check e2e/expedition-turn.mjs && node e2e/expedition-turn.mjs 20031)
(cd client && npm test && npm run build && node e2e/expedition-party.mjs 20031 --audio)
```

Under `client/tmp/`, see `footfall-GiQJiIiw/{before,after}/alden-*.png`,
`contacts.log` and `surface.log` in the same run, and Chrome directories
`alden-turn-bnkeAx` and `fenn-turn-tGMprT`. The earlier native capture
used the imported game under expedition-20028 and the same camera script.

The 177 MiB local Mac app passed ad hoc signature verification. Inspected
all 14 founder tour images in `client/tmp/footfall-GiQJiIiw/final-*.png`.
Chrome completed the separate mixer, party and save checks in
`client/tmp/party-orders-0o1jNk`. The web mixer measured zero peak
while muted and 0.164 after restore. This is a mix check, not a latency
measurement for individual steps.

```sh
bash scripts/expedition_browser.sh 20031
FIELD_PORT=20032 scripts/expedition.command app
app=client/tmp/expedition-20032/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/final" "$app/Contents/MacOS/Kithlands"
```
