# Where the loot goes

In the Chrome workshop rehearsal, seven flax, five mint and nine iron
occupy three rows. The equipment bag remains empty. Alchemy puts mint
first among these materials. Click **Auto · by use** to cycle the other
orders and return to automatic grouping.

![Materials grouped by trade](stacks.webp)

The second rehearsal adds two helmets for the tank. **Packs first** applies
to new drops. **Auto-pack** moves one existing helmet to Alden. A second
press leaves the other in the company bag because the tank already has
a spare for that slot. The counts and routing preference survive F8
and a reload.

| Before | After | Second press |
| --- | --- | --- |
| ![Two loose helmets](routing.webp) | ![One in each bag](packed.webp) | ![No matching slots](packed-twice.webp) |

## Fitted artifacts

These native Godot screens use server snapshots at a workshop. The
first commission fits. The second uses the same slot and goes into
protected storage. Charter artifacts follow the same rule.

| First commission | Repeat order | Charter |
| --- | --- | --- |
| ![Buyer’s pack](first.webp) | ![Locked duplicate](duplicate.webp) | ![Charter delivery](charter.webp) |

## Checks

Run from the repository root with Chrome and the Godot web templates installed.

```sh
FIELD_PORT=19884 scripts/expedition.command build
node client/e2e/expedition-party.mjs 19884 --workshop
godot --headless --path client/tmp/expedition-19884/game --script "$PWD/scripts/field_storage_test.gd"
(cd server && go test ./cmd/mill_preview -run '^Test(CommissionOverflow|Storage.*|Charter.*|GuildPatrons|PersonalPacks|PackedKit)$' -count=1)
(cd server && go vet ./cmd/mill_preview)
make balance-sim
```

The Chrome fixture creates two random affixes. The exact helmet names
may vary. The browser test checks the three material counts, toggles
routing, presses Auto-pack twice and checks both bags after reload.
Visual inspection covers all five sort orders. Go tests exercise the
actual transactions, including full packs and full shared storage,
protected sales, salvage, and save recovery. No player save is required.
