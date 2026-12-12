# Comparing heroes before starting

Rowan keeps the same face, dye and Silver Wings while trying three paths.
Compare the shoulders, hem and legs. Returning from Rook restores Rowan's
name and chosen path. Drafts last only while this creator stays open.

| Mill Warden · mail | Pine Hunter · leather | Springkeeper · cloth |
| --- | --- | --- |
| ![Warden](cleave.webp) | ![Hunter](chain.webp) | ![Keeper](spring.webp) |

| Back from Rook | Saved at level one | After reload |
| --- | --- | --- |
| ![Creator](returned.webp) | ![Adventures](saved.webp) | ![In town](restored.webp) |

Desktop Chrome ran at 1280×720. The second row uses emulated touch at
840×1020. The browser tests compare the saved career, name, portrait
settings, armor and starting prop to the selected class. Native Godot
also rendered 18 saved portraits and tested switching a draft during a
render without changing the in-game gallery.

## Reproduce

Run from the repository root with Godot web templates and Chrome installed.

```sh
FIELD_PORT=19882 scripts/expedition.command build
node client/e2e/expedition-headwear.mjs 19882 --draft
node client/e2e/expedition-headwear.mjs 19882 --draft --touch
node client/e2e/expedition-headwear.mjs 19882 --draft --abrupt
node client/e2e/expedition-arrival.mjs 19882
node client/e2e/expedition-departure.mjs 19882
STUDIO_OUT="$(mktemp -d)" godot --path client/tmp/expedition-19882/game --script "$PWD/art/check_portraits.gd"
```

The departure test uses the exported HTML with a stand-in engine. A local
server holds two POST responses across navigation. The old shell dropped
both. With the change, the field update completed and the unrelated request
still cancelled. During the real abrupt reload Chrome reported ERR_ABORTED
for the old page, then restored Rowan. This is a best effort for requests
already in flight. Use **F8** and check the save before leaving.
