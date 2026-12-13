# Vesper and the first two hunts

## Try the party

Open **Vesper drill.command** from the packaged browser folder. Use
**Enter the fight**, then right-click Vesper or tap twice. Rowan leads
with Kest and Oren on Auto. Select their portraits to take control, or
use F1 through F3. The drill runs from a separate copy of a level-eight
save. Stop the launcher with Control+C and relaunch for another attempt.
Reloading the page reconnects to the same session.

![Briefing, selection, mid-fight and result](drill.webp)

The initial win screenshot showed the room label covering the loot
message. The revised HUD defers the room guide until the message fades.
The loot button shows the short name and retains the title in its tooltip.
The button also clears the casting bar while a skill is active.

## How much does active play matter?

For each of 27 trios on Normal, the test starts at the empty creation
screen on seed 7331. A tank founds the company. The three heroes earn
their places through their own origins, craft and quest in the valley,
fight the Queen and solve the Court. Six groups reached Elin before
killing both bats. The driver now follows her bridge and east road leads
when necessary, without changing quest requirements.

Each row of three trials uses a single Amber Court save. All start with
automatic profile switching. The test checks position, lineup, time, HP
and mana on reload. The duration includes the walk from the checkpoint
through the arch. The low figure is the median of the lowest individual
HP percentage in each trial, including zero for a fallen party member.

| Player input | Wins | Median seconds | Median low HP | Knockdowns |
| --- | ---: | ---: | ---: | ---: |
| Regular skills every 0.9 s | 27/27 | 27.0 | 74% | 0 |
| Slower skills every 1.5 s, some interrupts skipped | 27/27 | 28.5 | 63% | 0 |
| Basic attacks, companions choose specials | 27/27 | 44.1 | 38% | 4 |

[All 81 measurements](rematches.csv) matched on two full runs. The slower
driver skipped 43 interrupt opportunities. It changes two variables, so
the result does not isolate reaction time. The four basic-only groups
with a casualty paired Oren with Alden or Sol and Kest or Rook. Each
trio earned its own gear and arrived at a different time. These outcomes
alone do not establish a healer imbalance. The [earlier two-survivor
wipe](../expedition-vesper-OGXRl91V/README.md) started from a different
journey with an already fallen member.

The Chrome drill uses that Alden, Kest and Oren route through the arch.
The browser selected Vesper with Tab, engaged by right-click and used
the number keys until the boss fell. This exercises the rendered controls.
It remains a scripted test. Human play, alternate classes, additional
seeds and longer pressure on attentive groups remain open. No health
or damage changes in this pass.

### Does Oren spend the heal too soon?

The first four fallen heroes were the tanks. I replayed each of the nine
Oren checkpoints with one change. In a local Go test overlay, I cloned
`run.rules.Traits` after loading the checkpoint and set the Bloom trait's
`Aid.Reason` to an empty string in the clone. This makes `anticipatoryAid`
decline offensive Bloom and preserves damage on healing casts. The other
half of each pair kept the default rules. No saved profile changed.

In [54 paired runs](bloom.csv), this suppressed 12 offensive casts in the
basic group, 24 in regular and 27 in slower play. The same four tanks fell
in basic play and all nine parties still won. The median minimum HP stayed
at 4% for basic play. It went from 76% to 74% for regular input and from
62% to 53% for slower input. This gives no reason to disable offensive
Bloom generally. Only this seed and this boss were compared.

## Heartwood Den

The top pair shows the previous and revised Chrome view at the arch.
The lower pair shows the new Mac room with the HUD on and off.
Range arrows now use drawn lines so the glyph cannot be missing. Selecting
Vesper clears the room label. The location remains on the minimap.

![Before and after in Chrome, then Metal with and without the HUD](heartwood.webp)

Four rootstocks emerge from the rear walls. A single mesh holds 12,800
triangles and uses the existing oak map for bark relief and occlusion.
The curved strands vary in taper, twist and surface ridges. Sap follows
cracks in the grain. The renderer waits until the party reaches the den
to make the mesh, reuses it and culls it at 30 metres. The geometry test
checks the clear center, the height of the roots and the surface normals.
The room has no new collision or pathfinding rules. At close range a
large boss can still obscure a party member from some camera angles.

## First enemy releases

The left column is the original shader. On the right, the orange seam
breaks over dark ash and the white foam runs over dark teal water.
Both follow the warning's incline. The center stays clear around the
hero. Each cast reuses a shared 4,480-triangle sheet, up from 3,200
triangles, with an independent fade and slope. Reduced motion holds
the shape still and fades it out. The browser warms the shader before
combat. These are real level-one fights captured at the gameplay camera.
Timing varies slightly between runs.

![Chrome impact crops](chrome.webp)

![Mac impact crops](mac.webp)

![Chrome warning, impact and later frame](release.webp)

The last Chrome column shows the next eruption starting in the orchard
and the defeated opponent at the reef. The server determines the cast
center, damage and follow-up. The effect expires after 620 ms.

## Reproduce

Run from the expedition worktree on a Mac with Godot 4.7.2, matching
templates and Chrome. Use fresh ports and unique output directories.

```sh
(cd server && KITHLANDS_COURT_MATRIX=1 go test ./cmd/mill_preview -run '^TestCourtPressure$' -count=1 -v -parallel=3 -timeout=40m)
FIELD_PORT=20132 scripts/expedition.command build
bash scripts/expedition_browser.sh 20132
node client/e2e/expedition-party-battle.mjs 20132 --court
node client/e2e/expedition-party-battle.mjs 20132 --brief
node client/e2e/expedition-party-battle.mjs 20132 --channel
node client/e2e/expedition-landmarks.mjs 20132 --battle
for test in field_heartwood_test field_notice_test field_rupture_test field_cast_impact_test field_bloom_test combat_text_test; do
  godot --headless --path client/tmp/expedition-20132/game --script "$PWD/scripts/$test.gd"
done
FIELD_PORT=20133 scripts/expedition.command app
app=client/tmp/expedition-20133/Kithlands.app
codesign --verify --deep --strict "$app"
out=$(mktemp -d)
for id in rook fenn; do
  FIELD_FOUNDER=1 FIELD_RUPTURE=$id FIELD_PROOF="$out/$id" "$app/Contents/MacOS/Kithlands"
done
```

The matched Chrome hunts used ports 20120 and 20122. The Mac hunts
used 20121 and 20123 with the same tour commands in both versions.
The briefing and packaged drill followed on 20124 and 20125. The corrected victory HUD was captured on 20128 and the Mac creation,
loot and village tour reran on 20129. Final room captures used 20132
and 20133. For the native den camera, use a disposable copy of the
browser package fixture.

```sh
FIELD_PORT=20136 FIELD_SCENARIO="$pkg/vesper.json" FIELD_DEN=1 FIELD_PROOF="$(mktemp -d)/den" scripts/expedition.command mac
```

Set `pkg` to the directory printed by the browser packaging command.

## Leave an item behind

![Mill Bat before and after taking only the gold](loot-return.webp)

Read left to right. Tap the sparkling body, take six gold and close the
window. After restarting the server, press Y at the glowing pouch.
Only the Stonecut edge remains. Loot all clears the prompt. A separate
portrait run checked switching bodies and saving the Auto-loot preference.

```sh
node client/e2e/expedition-loot.mjs 20132 --battle --prompt
node client/e2e/expedition-loot.mjs 20132 --battle --return
node client/e2e/expedition-loot.mjs 20132
GOFLAGS=-timeout=25m make test
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

The default ten-minute Go timeout expired during the first run. The full
rerun passed with the longer allowance. All 880 client tests passed.
Vite built successfully with a chunk size warning.
