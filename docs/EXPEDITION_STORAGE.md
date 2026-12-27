# Bags and the company vault

Open **Equipment → Bags & vault**. Choose a hero from the list. At camp the list includes unlocked heroes in reserve.

- **Worn** shows equipped gear. It takes no bag space.
- **Pack** holds four spares for that hero at first. They stay with the hero and cannot be sold or salvaged.
- **Bag** starts with twelve shared gear slots. **Auto-pack** moves unlocked, compatible spares to eligible heroes, starting with higher-level gear and then higher-value pieces. It leaves worn gear alone and skips any slot already represented in the hero’s pack.
- **Vault** holds shared gear for this adventure. Visit **The Blue Kettle**, **Sailcloth Quay**, or **Cinder Yard** outside combat to access it. Choose **Store** in Bag or Pack. In Vault, choose **To bag** for the company or **To pack** for the selected hero. Choose a different hero if the piece says **No fit**. Vault gear keeps its enhancements and lock but grants no combat bonuses. Other adventure saves have their own vaults.

Press **B** for three shortcuts. **Auto · by use** sorts the list.
**Auto-pack** moves existing spares. **Bag first** is the default for
future pickups. Tap it to choose **Packs first**.
This preference stays with your adventure across reloads. New drops try the
first matching active hero with space and no spare in that slot. Other pieces
go to the shared bag. Switch back at any time. Existing assignments stay put.

### Reserve space for each hero

In **Pack**, choose a hero and click **Filter**. The choice stays with
that hero in this adventure, including when they move to the reserve.

| Rule | What goes into the pack automatically |
| --- | --- |
| Any gear | All compatible slots. This is the default for existing saves. |
| Armor | Wearable armor, including gloves and cloaks |
| Hand slots | Main hand and off hand |
| Jewelry | Necklaces, rings and trinkets |
| Manual | Nothing. Choose pieces yourself. |

For example, choose Armor for Alden and Manual for Mira. With Packs first,
Alden can take a helmet while Mira keeps her free slots. A second helmet
stays in the company bag if nobody else can wear it. Overflow follows
the same rules as new drops. You can still move compatible gear by hand.
Changing a rule never empties an existing pack.

### Outfit a reserve at camp

At camp, select a reserve hero in the **Pack** menu and choose **Armor**,
**Hand slots** or **Jewelry**. Open **Bag** and press **Auto-pack**.
An active specialist gets first choice, then matching reserves in roster
order, then active heroes on **Any gear**. Each piece still has to match
the recipient’s role, level, armor proficiency, capacity and open slots.

For example, put Brin on Armor and Alden on Any gear. With Alden active
and Brin in reserve, the best compatible loose helmet goes to Brin.
The next goes to Alden. Choose Brin in the pack menu to see his helmet.
If both choose Armor, active Alden gets the first helmet.
[Follow the helmet through a reload and the vault](proofs/expedition-reserve-HKIuxk/README.md).

### When two pieces compete for one space

Auto-pack checks the whole batch before it moves anything. Suppose Brin
can carry one more piece of armor. Alden already carries spare boots.
Both can take the better helmet, but only Brin can take another pair
of boots. Auto-pack sends the helmet to Alden and the boots to Brin.
It only reconsiders loose pieces in this batch. If there is room for
just one piece, the higher level wins, then the higher value.
[See the bags before and after saving](proofs/expedition-packing-wNZkHIZi/README.md).

For a commissioned artifact, the delivery preview checks the finished
item's required level. If the buyer can't wear it yet, it goes into the
company bag with a lock. Review the offer again if the destination changes
before you confirm. The old offer won't spend anything.

Reserve packs on Manual or Any gear stay out of automatic sorting.
Outside camp, Auto-pack considers the active party alone. Even at camp,
new drops and overflow never go straight to the bench. Existing packed,
equipped, locked and vaulted pieces stay where you put them.

### Shared supplies

Press **B** for the satchel. Matching materials combine into one stack per
type across the company. **Auto · by use** picks a trade from the recipes
using each material, preferring the controlled hero's primary trades, then
the trade with the most uses. Bigger stacks come first within each group.

For an ingredient used by several trades, select its stack and open
**Shelf · Automatic**. Choose a trade to keep it in that group even if
you switch heroes. Only trades with a recipe for that ingredient appear.
The choice affects **Auto · by use** and lasts through reloads, including
when you use the last unit and gather more later. Every recipe can still
use the shared supply. Choose **Automatic** to follow the active hero again.

Click the sort button to cycle through **Newest first**, **Name**, **Rarity**,
**Sort by value**, **Largest stacks** and **Auto · by use**.
Largest stacks puts supplies first across all trades. A single remaining
ingredient stays above individual gear. Value compares the entire quantity
at the current unit price and shows its total beside the item. Selling one
still trades only one unit. Your adventure remembers this order separately
from **Packs first**. Older adventures start on Auto. Reordering the list
leaves gear in its current bag.

Supplies, coins and quest items use no gear slots. When the company bag fills, new loot tries an open, compatible party pack slot first. If there is no match, the extra gear stays visible in the bag. Older saves also keep every piece, even above the limit. Make room or expand before moving another piece into a full bag.

## Collect a fitted artifact

Workshop commissions and charter artifacts go to the buyer's personal
pack when the filter accepts the piece, there is room and that slot has no spare. Check the destination
in the confirmation. If the slot is taken or the pack is full, the reward
stays locked in the company bag, even above capacity. This keeps it safe
from Auto-pack, sale and salvage. Existing saves keep their original gear
assignments. To make room, take spare gear to any of the three kingdom vaults and choose **Store**.

[See stacks, automatic assignment and delivery examples](proofs/expedition-packs-osfp7i/README.md).

## Make more room

Choose **Pack** or **Bag**, then **Expand**. The confirmation names the selected destination. Each upgrade permanently increases just that one bag. Buy at a merchant or have a hero trained in Weaving craft it at a workbench. The two methods give the same capacity. The counts on the recipe show how much you have and how much you need.

| Upgrade | Personal slots | Company slots | Buy | Craft |
| --- | ---: | ---: | ---: | --- |
| Rush weave | 8 | 16 | 32 gold | Weaving 1, 3 flax |
| Reed lining | 12 | 20 | 85 gold | Weaving 2, 4 flax, 2 night reed, 1 iron ore |
| Silver gussets | 18 | 26 | 180 gold | Weaving 4, 6 flax, 4 night reed, 2 silver ore |

![Bag, vault, upgrade offers and full destinations](proofs/expedition-storage-67Dsjmyp/bags.webp)

![Reserve hero, purchase confirmation and tablet layouts](proofs/expedition-storage-67Dsjmyp/tablet.webp)

## Integration and checks

[Storage rules](../shared/field_storage.json) define capacities, costs, profession levels and materials. [Go](../server/cmd/mill_preview/field_storage.go) keeps the vault and tiers in the current save’s field bank. It validates ownership, combat, location, proficiency, price, station, ingredients and the expected tier before moving an item or spending anything. No save conversion is required.

Frames expose `storage.packs` keyed by hero ID or `company`, with used slots, capacity and tier. The normal fitting request adds next offers for the selected hero and company. The server lists vault locations in `storage.vault_sites` and includes the vault contents only when `storage.accessible` is true. The [equipment panel](../godot/personal_packs.gd) waits for a confirmed snapshot.

| Action | Command |
| --- | --- |
| Set preferred loot destination | `bag:route:on` for packs or `bag:route:off` for bag |
| Choose the shelf for a shared ingredient | `bag-shelf:<material>:<trade>` or `bag-shelf:<material>:auto` |
| Remember display order | `bag-order:<newest, name, rarity, value, stacks or auto>` |
| Choose automatic pack contents | `bag:filter:<hero>:<rule>` using a rule ID from `storage.filters` |
| Place matching loose spares | `bag:sort` |
| Store with expected source | `vault:deposit:<instance>:<hero or company>` |
| Move from the vault | `vault:withdraw:<instance>:<hero or company>` |
| Buy or craft the quoted upgrade | `bag:buy:<hero or company>:<tier id>` or `bag:craft:<hero or company>:<tier id>` |

Run these from the repository root, using a Godot project with its assets imported.

```sh
(cd server && go test ./cmd/mill_preview -run 'Test(Storage|PersonalPacks|PackedKit)' -count=1)
godot --headless --path godot --script "$PWD/scripts/field_storage_test.gd"
```

The screenshots use native Godot with disposable server snapshots at 1280×720, 840×1020 and 800×1280. The full-bag cases adjust the capacity counters in the UI fixture. The Go tests fill actual bags, check command retries, move gear between heroes, and reload separate saves. The tablet frames test layout on Mac, without a physical device.
