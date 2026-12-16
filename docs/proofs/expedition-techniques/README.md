# Regional techniques

Open **Crafting** with **K** while in a homeland. Choose **Here**, then the recipe marked **Local**. Follow the [compass direction and distance](../expedition-turnin-5vgwOUHF/workshop.webp) to the entrance. Choose [Read restoration clue](../expedition-turnin-5vgwOUHF/nearby.webp) there. Restore the site to learn the technique. Bring one of each listed ingredient to the named bench. The puzzle and the local side trip pay out those materials, but gathered, purchased and gifted equivalents also work.

Each batch trains its listed profession and makes one intermediate material. Completing the town project adds one byproduct to every future batch, regardless of which project reward the party chose. A finished fellowship that supplies a relevant ingredient also reveals its repeatable contract source. Revisit via **Roster → Homelands** after recruitment. Existing restoration and project marks count automatically.

| Society workshop | Technique | Ingredients | Product | Extra after town project |
| --- | --- | --- | --- | --- |
| Alden · The Waterwheel Bakery | Breadboat curing | Flax + Brown trout | River hide | Silver fly |
| Rook · Emberworks | Orchard quenching | Russet apple + Amber | Nightsteel | Star filings |
| Mira · The Rain Conservatory | Wellflower pressing | Wild sage + Moonblossom | Blue oil | Press paper |
| Brin · Copperbell Works | Bell engraving | Iron ore + Silver ore | Iron ink | Star filings |
| Kest · Pine and Feather | High pine waxing | Suncomb honey + Rusted fern | Pine pitch | Silver fly |
| Fenn · The Pearl Distillery | Tidal annealing | Starfall crystal + Night reed | Rift glass | Press paper |
| Vara · The Snow Loom | Frost spinning | Silver ore + Starfall crystal | Moon cord | Press paper |
| Oren · The Willow Bindery | Sleeper’s varnish | Night reed + Suncomb honey | Reed oil | Silver fly |
| Sol · The Lantern Kitchen | Cloister reduction | Sunroot + Wild sage | Root gold | Leaf compost |

## Checks

In Chrome on macOS, three isolated Ashfall Orchard saves showed the [locked lesson](RUfsxt-locked.jpg), [learned recipe](XJR5DD-learned.jpg) and [town bonus](F47Yfs-mastered.jpg) at 1280×720. Clicking **Craft** consumed both ingredients. At 960×540, compare [Nightsteel alone](XJR5DD-compact.jpg) with [Nightsteel and Star filings](F47Yfs-compact.jpg). Further ingredient guidance scrolls in the details pane. Other societies were checked through server gameplay tests.

The heritage tests solve all nine puzzles and check the unlock after reloading. Regional tests exercise a returning party, locked and remote commands, material payment, normal and upgraded production, profession XP, save/load, contract hints and rejection of an excessive merchant rebate. These tests use synthetic progression marks to isolate each stage. The town project tests separately play the actual assignments.

```sh
GOMAXPROCS=2 make validate-data
cd server/cmd/mill_preview
GOMAXPROCS=2 go test . -run '^Test(Regional|RecipeGuide|Workshop|StarterRecipe|Exchange|HeritageHouses|HomelandVisit|TownProjects)' -count=1 -timeout=10m -v
# Optional isolated browser scenarios. The directory must be new.
KITHLANDS_TECHNIQUE_FIXTURE="$PWD/../../../client/tmp/techniques-$(date +%s)" go test . -run '^TestTechniqueFixture$' -count=1
```
