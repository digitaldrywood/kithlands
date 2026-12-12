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
