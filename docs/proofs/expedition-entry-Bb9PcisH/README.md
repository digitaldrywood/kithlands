# From the creator to the first drop

[Follow the six browser frames from left to right](loot.webp). Select the glowing Mill Bat, take six gold, close the window and restart the server. The same Stonecut edge of the Fox remains in a glowing pouch. Press Y and choose Loot all. The pouch disappears and the gold stays at six.

Eleven enemy scenes now travel with the shared field archive. The release check looks for premature access before mounting, verifies archive hashes and decodes all 37 scenes and 1,218 surfaces afterward. A separate browser run rejected a deliberately damaged archive, retried and resumed without fetching another copy.

| Bytes | b5a0f5bb | New export |
| --- | ---: | ---: |
| Initial index.pck.br | 16,474,439 | 14,118,868 |
| Field ZIP | 5,850,907 | 8,194,286 |
| Combined | 22,325,346 | 22,313,154 |

These are file sizes. Engine, shell, extra heroes and regional packs are separate. The first visit to the field now requires a larger download. No cold mobile timing claim.

Run from the repository root with matching Godot export templates.

```sh
FIELD_PORT=20262 scripts/expedition.command build
web="$PWD/client/tmp/expedition-20262/web"
godot --headless --main-pack "$web/index.pck" --script "$PWD/scripts/field_entry_test.gd"
godot --headless --main-pack "$web/index.pck" --script "$PWD/scripts/field_scene_test.gd" -- "$web/packs"
node client/e2e/expedition-headwear.mjs 20262 --draft --retry-field
node client/e2e/expedition-loot.mjs 20262 --battle --return
(cd server && go test ./cmd/mill_preview -run 'Loot|Drop|Pickup' -count=1)
```

Also checked the previous release with `node client/e2e/expedition-loot.mjs 20260 --battle` and `node client/e2e/expedition-loot.mjs 20260`. The second run verifies Auto-loot across a server restart and switches it off in the Satchel.
