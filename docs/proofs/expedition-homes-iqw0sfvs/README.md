# Where will your hero grow up?

Choose **Explore homeland** under the racial trait. Pick a different portrait
to compare the towns. The workshop and artisan come from the same places
you can visit in the world. Choose **Back to classes** to finish your hero.

![Rook with the Emberworks and a description of Cinderkin hearths](desktop.jpg)

![Fenn and the Pearl Distillery in portrait orientation](tablet.jpg)

## How the preview works

The creator uses the existing 208-pixel gallery pictures at their native
size. The first frame contains all nine workshops. Godot copies the
merchant and lodging names by story ID. The description comes from
`culture` in [the shared roster](../../../shared/field_roster.json).
No additional world download or change to saved characters is needed.
Opening the view hides the class and creation buttons. Only the active
character draft is shown. Returning to the previous portrait restores its
own class, name and appearance.

![Nine workshop panels in the Mac app](natives.jpg)

## Browser checks

The first portrait version put Baker Lin against the button edge.
The lower example places the workshop beside the button. A second tap
within 400 ms of returning cannot start the game.

![First and revised portrait workshop layout](portrait.jpg)

Chrome at 1280×720 and touch emulation at 840×1020 visited all nine towns,
returned to Rowan and double-tapped Back. The test then switched to Rook
and back, created the level-one Springkeeper and checked the saved name,
appearance, headwear, class, equipment and reload. Both final runs passed.
An initial desktop run entered only “Ro” before switching classes. Ten
isolated typing attempts including five with zero delay entered “Rowan”.
The final draft test uses 75 ms between keys. The intermittent input issue
remains unconfirmed. Touch emulation does not establish Android performance.

## Reproduce

From the checkout root using Godot 4.7.2 on Mac with Chrome installed.

```sh
FIELD_PORT=20035 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20035/field ./cmd/mill_preview)
node client/e2e/expedition-headwear.mjs 20035 --homelands --touch
node client/e2e/expedition-headwear.mjs 20035 --homelands
(cd client && npx prettier --check e2e/expedition-headwear.mjs && npm test && npm run build)
bash scripts/expedition_browser.sh 20035
FIELD_PORT=20036 scripts/expedition.command app
app=client/tmp/expedition-20036/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_HOMELANDS=1 FIELD_PROOF="$(mktemp -d)/mac" "$app/Contents/MacOS/Kithlands"
```

Local evidence under `client/tmp/` includes `founder-iqw0sfvs/mac-home-*.png`,
`regalia-CRS5KG/home-*.png` (portrait), `regalia-xPudD6/home-*.png`
(desktop) and `regalia-MCERkr/home-alden.png` (earlier panel).
The browser package is `Kithlands-Browser-vwV3y09q`.
