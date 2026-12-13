# Loading the first hero

The expedition now starts with empty ambience players and loads each
loop on its first fade in. Shared styles for normal monsters, bosses,
vault sentinels and Crownwater creatures load independently. The
automated tour script loads only when requested. A camera owns the
distant reef mesh as soon as it is created. This also fixes a leaked
mesh in the isolated audio tests that never create a camera.

## Chrome

Two runs on each build, alternating the original at 86945e5c and the
revision on an M1 Max. Each opened a new profile and a new server save,
customized a hero, tried all three careers, started as a Springkeeper,
saved and resumed. The browser ran locally at 1280 × 720. Times in ms.

| Run | Navigation to creator | Begin to second field snapshot | Reload to resume |
|---|---:|---:|---:|
| Original 1 | 5757 | 5377 | 7051 |
| Revised 1 | 5428 | 5068 | 6798 |
| Original 2 | 5746 | 5004 | 6918 |
| Revised 2 | 5564 | 4943 | 6825 |

Navigation times include the 400 ms fade. Field timing measures the
return of the game loop after processing the creation response.
Shader compilation, filesystem cache and concurrent work affect these
short samples. The first revised field run overlapped a headless check.
The initial Brotli game pack changed from 25,040,861 to 25,038,038 bytes.
Assets still ship in the pack. Larger download savings and multi-second
waits remain open. Android hardware was not measured.

Top row shows the original, bottom row the revision. Left to right show
the initial hero, changed career, opening story and resumed adventure.

![Chrome creation through reload](hero.webp)

## Mac release

The headless engine loaded each release PCK five times in separate
processes with the network link stopped. The median time to load,
instantiate and attach the expedition scene changed from 1105 to
1050 ms. This measures construction before any server response. Godot
static memory dropped by 4,743,789 bytes in every pair. This counter
excludes GPU memory and other process allocations.

The regression test found eight ambient streams, three enemy catalogues
and the tour script resident in the old build. All twelve were absent
in the revised build. The mixer checks verified real samples and loop
reuse. Starting with Vesper, the Pale Runner, a vault sentinel or a
Crownwater encounter all produced the correct equipment. The motion
checks cover 11 sentinels and 17 Crownwater rigs.

## Reproduce

Run the following in a fresh checkout with the normal art imports.
Use an unused port for each build. These runs used 20105 and 20106 for
the original and 20107 and 20108 for the revision.

```sh
FIELD_PORT=20107 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20107/field ./cmd/mill_preview)
node client/e2e/expedition-headwear.mjs 20107 --draft
FIELD_PORT=20108 scripts/expedition.command app
stage="$PWD/client/tmp/expedition-20108"
app="$stage/Kithlands.app"
codesign --verify --deep --strict "$app"
godot --headless --main-pack "$app/Contents/Resources/KithlandsRenderer.pck" \
  --script "$PWD/scripts/field_entry_test.gd"
for check in audio_mix audio reef_fog grade creature_contact; do
  godot --headless --audio-driver Dummy --path "$stage/game" \
    --script "$PWD/scripts/field_${check}_test.gd"
done
for first in wolf boss vault rescue; do
  godot --headless --path "$stage/game" \
    --script "$PWD/scripts/field_motion_test.gd" -- "--$first-first"
done
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/founder" "$app/Contents/MacOS/Kithlands"
```

## Playthroughs

The local Mac app with an ad hoc signature completed its 16-shot founder
tour. The Pine Hunter could inspect a Pinewatch longbow of the Fox from
the fallen Mill Bat and find the same item in the Satchel.

![Mac creation, combat and pickup](mac.webp)

A separate run of `node client/e2e/expedition-party.mjs 20107 --audio`
metered only this game tab. Peak amplitude was 0.029 for ambience,
0.099 for effects and 0.083 for music when isolated. Master mute,
disabling all three buses and field mute each gave zero. The restored
field peaked at 0.148.

## Reload diagnostics

The first party check restored the saved tactics, then failed its console
assertion on a fetch error. It navigated directly from the running field.
The regular test now opens Adventures with F8 and waits for the saved
slot list, keeping the link paused during navigation. Request failures
are logged and the console assertion remains enabled. The independent
departure check held two requests across navigation. Only the field
update completed. An abrupt refresh can still cancel the old page's
response. See [earlier transport tests](../expedition-drafts-tqwhz058/README.md).

```sh
node client/e2e/expedition-party.mjs 20107 --audio
node client/e2e/expedition-departure.mjs 20107
node client/e2e/expedition-headwear.mjs 20107 --draft --abrupt
```

The F8 rerun completed without a console error. It switched between
all three leaders, copied the healer's settings to the boss profile,
visited a fresh hero slot and verified the original party's saved tactics.
The abrupt check reported ERR_ABORTED for the old tab's step and restored
Rowan with the chosen class, appearance and headwear. These two tests ran
together and are excluded from the timing table.

![Audio settings, party orders, leadership, save slots and return](party.webp)
