# Equipment progression and transaction checks

## Player route

The Satchel's **Better** filter shows pieces with at least one positive net change and no negative changes. It deliberately omits tradeoffs. Use Gear to compare alternatives, including set thresholds and mana regeneration. Sorting starts the selection at the top of the new order. Inspect gear opens the individual slot, with Lock next to the pack control. A locked item can still be worn, stored or improved.

At the workbench or forge, choose Upgrade, Socket or Enchant to review the bill. Improvements apply to raw gear ratings. The net gain assumes this piece is worn by the selected eligible hero and compares it with the same piece before treatment. If there is no immediate gain the preview shows the additional rating needed after purchase. The item breakdown includes the affix, reinforcement total, gem and enchantment already counted in its ratings. Set bonuses apply separately.

## Chrome observations

These runs used a real Godot Web export at 1280 × 720 and disposable copies of the level 15 seed 2048 campaign, with no material or currency grants. The workbench copy had salvaged seven spare pieces for nine filings. The merchant copy retained all 162 pieces. All PNGs and logs below are local under `client/tmp/atelier-1797042248734/`.

- `gear-1797056531807-{sorted,locked,rank1,rank2,rank3,socket,enchant,worn,result}.png` covers the Better filter, rarity sort and Amber sunrise of the Kingfisher. The level 15 trinket added 3 power and 3 armor after scaling, moving Rowan from 27/13 to 30/16. The equipped set went from two to three Weirguard pieces, short of the four-piece power threshold. Temper warned that two more raw power would still be needed. Masterwork then supplied one extra armor. Rank 3 with Honeyglass and Dewsong cost 51 gold total, leaving 6,181. Final item ratings were 15 power, 9 armor and 1 mana/s. Rowan displayed 30 power and 22 armor. An earlier browser run exposed a floating-point rank string blocking the second upgrade. The client now sends integer rank tokens.
- `gear-1797056531807-{blocked,salvage,scrapped}.png` shows disabled salvage on the locked trinket, explicit review of a different trinket and receipt of three filings. The first item remained equipped.
- `sales-1797056697271-{review,cancel,offer,paid,surplus,lot,liquidated}.png` covers a canceled sale of Lantern vestment of the Oak with both a Moondrop set warning and an upgrade warning. Selling Stonecut edge took the purse from 6,232 to 6,248 gold. Review and sale of ten spares took it to 6,404.
- That bulk-sale run preceded the final retention refinement. A raw sum can hide a different useful build. The final server keeps locked, owned, packed, improved and top-tier gear and requires a retained alternative matching role, slot, material and set with no lower power, armor or mana. In a separate Go replay on the same 162-piece market save, exhausting all final offers sold 77 items, kept 85 and yielded 1,542 gold. Every sale had a retained alternative checked independently. An inferior duplicate can still improve a currently empty slot. Inspect the retained copy before purchasing enhancements.

## Campaign reward evidence

The assisted seed 2048 pilgrimage on the working tree with the new origin trials finished at level 15 after 6,320.8 simulated seconds, 294 encounters and 20 save/reload checkpoints. A temporary Go overlay logged the call site and rolled result at the equipment append in rollGear, using the caller of awardHeroPrize for delegated rolls. No drop decisions, resources or gear were overridden. Local log `gear-1797056531807-journey.log` records 163 rolls. This is a separate run from the browser fixtures.

| Source | Rolls | Observed results |
| --- | ---: | --- |
| Ordinary combat | 92 | 74 common, 9 uncommon, 7 rare, 1 epic and 1 legendary including a level 10 Ashwing headpiece |
| Boss combat | 11 | 9 epic and 2 legendary, including a level 15 Linden main hand |
| Origin chronicles | 9 | 7 rare, 1 epic and 1 artifact |
| Quest claims | 8 | 2 uncommon, 2 rare, 2 epic, 1 legendary and 1 artifact |
| Opened caches | 4 | 3 rare and 1 epic |
| Far Roads secrets and stories | 8 | 2 rare, 4 epic, 1 legendary and 1 artifact including a level 12 Moondrop headpiece |
| Contracts | 27 | 6 epic, 9 legendary and 12 artifact |
| Return victories | 3 | 1 legendary and 2 artifact rings |
| Forge | 1 | Level 4 uncommon Stonecut main hand |

The assisted campaign did not grind the master crafts. TestFieldArtisanBench separately verifies the Leatherworking chain from Riverhide through Pineguard and a gated artifact headpiece with a specialist socket discount. TestGuildPatrons verifies commissioned artifacts in the selected hero's pack. TestCareerRewards checks class eligibility across starting paths. TestFieldLootDistribution measured 916 of 1,000 random rolls usable by the initial trio. These are route-specific measurements, not guaranteed drop rates.

## Reproduction

From `server/` run the following checks. The ordinary pilgrimage reproduces the route without the disposable logging overlay. In the browser use the Satchel, Equipment and Trade tabs at the workbench and Bram's Provisions.

```sh
go vet ./cmd/mill_preview
golangci-lint run ./cmd/mill_preview
go test ./cmd/mill_preview -run 'TestGear|TestCareerRewards|TestArtifice|TestSetThresholdsAndRings|TestEquipment|TestLegacyGear|TestFieldTrade|TestFieldSurplus|TestFieldLoot|TestDropFills|TestGuild|TestReserve|TestPacked|TestPersonal|TestWild|TestFieldArtisan' -count=1
go test -race ./cmd/mill_preview -run '^Test(Gear.*|FieldSurplus|PackedKit)$' -count=1
KITHLANDS_PILGRIMAGE=2048 go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v
```

The review key for a browser equipment sale binds the instance, merchant, price and treatment state. Legacy direct sell commands for eligible unlocked gear remain supported. Locks and ownership checks apply to both paths. A lock is useful for a favorite appearance or sentimental piece even when another item fully covers its stats.

## Earned inventory and protected batches

Trade / Surplus now offers a choice between a sale and dismantling for Star filings. Review lists the entire batch and confirms the return before removing a single item. Choosing another row or pressing Cancel leaves the items alone. The server recomputes eligibility on each confirmation. It rejects partial lists, stale or repeated commands, attempts away from a merchant and combat transactions. Equipped and reserve kits, personal packs, locks, improved pieces, legendary and artifact items are excluded. Among remaining pieces, an alternative has to preserve role, slot, material and set and match or beat every raw stat. A surplus item can still be an upgrade over an empty slot. Lock any spare you want to keep.

Chrome used an isolated copy of `client/tmp/hart-1797058327398/scenario.json`, earned level 11, 66 pieces, all nine origins, 1,477 gold. Field inventories grow without a slot cap. The player recalled using 8, opened the bag, and used ordinary inputs throughout. Local evidence is in `client/tmp/atelier-1797042248734/`.

- `supply-1797059057135-{gear,hover,look,locks,sorted}.png` shows the net loss of one power for common Frost leather compared to Alden’s worn chest. Locked this piece and checked the Locked filter. Better sorted by rarity put the artifact Amber sunrise of the Minnow first, showing three effective power gained over an empty charm slot.
- `supply-1797059057135-{reserve,sol,swap,wear,goods,made}.png` follows reserve Sol, level 10. Stored Weirguard Ferry seal in Sol’s pack and confirmed the first-ring kit swap. Reserve armor went from zero to four. At the workbench, Stocked recipes showed 2 flax and 1 mint. Crafting Thornweave + Potion upgraded the weave and brewed a potion.
- `supply-1797059057135-{vendor,review,scrapped}.png` shows the merchant returning two Star filings for Amber sunrise of the Fox and Moondrop Dew band. Gold stayed at 1,477. Initial visual inspection prompted an opaque hover card and removal of gold figures from the salvage confirmation.
- `supply2-1797059325569-{tooltip,dismantle,confirm,sold}.png` shows the final UI on a cold copy of the same merchant checkpoint. Checked the locked tooltip, cancelled salvage, then sold those two pieces for 22 + 16 gold. Result was 1,515 gold. Both saves contained 64 pieces, retained the lock on gear-2 and kept gear-65 worn by reserve Sol.

From `server/` run `go test ./cmd/mill_preview -count=1 -race -run 'FieldSurplus|Reserve|Pack|GearReview|Salvage|Slot|FieldTradeLoop|GearLock|SwapKit'`. TestFieldSurplusSalvage uses 130 generated pieces to verify a ten-item batch and failure cases.
