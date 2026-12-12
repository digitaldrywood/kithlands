# Trade projects

Open Crafting and select Projects. Each trade has a level 2 project that makes epic or better gear. The first completion permanently unlocks its perk for this company. The blue partner link opens the related project. Follow the back link to compare costs. Ingredient links lead to recipes and the pictured field guide.

The first project can be made alone. Once you have made its partner’s piece, you can choose **Joint craft** on the original project. Check the quote before confirming. That option costs the normal ingredients plus 45 gold and a catalyst. It raises the rarity floor by one tier, adds two points of raw stats and gives the partner trade practice. Check the Satchel for the net gain after scaling. Both options work on repeat crafts. Selling or salvaging the original piece leaves the perk active.

| Trade | Project | Perk after first craft | Partner and catalyst | Joint bonus |
| --- | --- | --- | --- | --- |
| Herbalism | Mothwing pendant | Blue oil with a completed herb sample set | Alchemy and glow resin | 1 armor, 1 mana/s |
| Mining | Geode guard | Rift glass with a mineral set | Herbalism and star slate | 2 armor |
| Farming | Orchard fleece | Root gold with a farm set | Tailoring and root gold | 1 power, 1 mana/s |
| Fishing | Pike scales | Opal scale with a catch set | Leatherworking and opal scale | 2 power |
| Blacksmithing | Fired ram crest | Nightsteel also yields filings | Mining and rift glass | 2 armor |
| Leatherworking | Cobbler’s runners | River hide also yields a fly | Fishing and river pearl | 2 power |
| Tailoring | Keeper’s mantle | River bindings also yield press paper | Weaving and moon cord | 1 armor, 1 mana/s |
| Weaving | Cinder sash | Press paper also yields compost | Farming and sunroot | 1 power, 1 mana/s |
| Enchanting | River glyph | Iron ink also yields filings | Blacksmithing and nightsteel | 2 power |
| Alchemy | Glasswing pin | Reed oil also yields press paper | Cooking and blue oil | 1 power, 1 mana/s |
| Cooking | Vintner’s chain | Field stew also yields compost | Enchanting and iron ink | 1 power, 1 armor |

## Validation

From `server/`, run `go test ./cmd/mill_preview -run TestGuildProject -count=1 -v`. The tests supply ingredients and levels to isolate 11 base crafts, 11 perks and 11 joint transactions, including save restoration, stale quotes, location gates and repeated confirmation. None of the new equipment projects has a fully buyable ingredient list. Prices below compare the lowest merchant input costs with the highest sales across markets, including perk outputs. This tests retail arbitrage, not overall campaign income.

| Craft | Inputs | Best total sale |
| --- | ---: | ---: |
| River hide and fly | 13 | 11 |
| Iron ink and filings | 14 | 7 |
| Press paper and compost | 11 | 6 |

Chrome used an isolated copy of the earned level 11 Hart save. A Go campaign driver issued Recall and walked to Juniper Apothecary. The following interactions used the actual Godot web UI at 1280×720 with no resource or skill grants. Local screenshots under `client/tmp/atelier-1797042248734/` were inspected.

- `guildwork-1797059782660-{projects,earned,toforge,mining,check,paid,crafted}.png` shows an epic Moondrop Pearl strand made from dewheart, fern and moss, then a walk to Emberforge. Joint crafting the Geode guard consumed one amber, iron ink, crystal and star slate. Gold fell from 1,477 to 1,432. The equipped comparison for the artifact rondel showed +1 net armor and −1 mana/s. Its 14 armor included +2 from Geode guard and +2 from Oak.
- `guildwork-1797059782660-sample.png` shows the first perk in action. Gathering river mint after a different herb in the previous save awarded mint, dewheart and bonus blue oil.
- The first pass exposed a generic shield preview. `guildwork2-1797060062688-{name,partner,sources}.png` shows a cold reload with both perks active, the corrected class-specific rondel, navigation to the partner project and back, illustrated ingredient counts and the iron ink recipe link.

The two Chrome projects cover the shared interaction. The other nine trade paths were tested in Go. Campaign-wide inflation and long-term uptake of every project still need wider playtesting.

## No-grant route across all trades

From `server/`, run `KITHLANDS_PILGRIMAGE=2048/projects,7331/projects go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1`. This longer scenario starts on the empty creation screen and uses actual commands, not injected supplies or training. It recruits Rook and Mira, completes the first Vale quests, visits every Vale gathering node and shops for shortfalls. The party makes seven ordinary projects and four joint projects. It also tends a composted flax crop, releases a second catch for opal scale, collects the Mining perk on a second survey and returns for the harvest. It then compares against all loot, equips upgrades without a negative stat change, sells unused project gear individually and reloads.

| Seed | Time from creation through sales | Project pieces worn | Sale receipts | Final gold |
| --- | ---: | ---: | ---: | ---: |
| 2048 | 824.0 s | 9 of 11 | 68 | 256 |
| 7331 | 823.1 s | 10 of 11 | 41 | 229 |

Both runs started the project branch at level 6 after 446.8 simulated seconds with 299 gold. All projects were complete at 798.8 seconds and level 8, with 39 encounters and zero downs. Travel and preparation covered crop growth without a deliberate wait. The 352 seconds are a scripted lower bound, excluding human reading, planning and menu time.

Both companies earned 182 gold along the route and spent 113 on supplies and 180 in joint fees. After selling spare pieces, their gold reserves fell by 43 and 70. The ingredients alone would have sold for 324 gold at base prices. Selling every finished piece would yield 443 or 450 gold, below the combined 504 gold in ingredients and fees. These numbers favor keeping the equipment. They do not establish a universal exchange rate or late-game gold balance.

One Leatherworking result was incompatible with the active Ember Mage in both runs. The preview now warns before consuming resources. If a compatible reserve is available, the preview names that hero. The player can still craft for trade or the perk. TestProjectFitBeforeCraft checks both cases.

Chrome at 1280×720 on the first route’s workbench checkpoint showed the warning before confirming Cobbler’s runners. After crafting, the perk link opened Cure river hide with its new Silver fly bonus visible. Inspected `client/tmp/atelier-1797042248734/joint2-1797060562134-{fit,learned,perk}.png`.
