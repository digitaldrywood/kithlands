# The first craft after a cache

Start at level one. Open the homeland map, choose the side trail, then find and open the chest. Press **K** or choose **Satchel → Crafting**. **Cache lesson** marks recipes with a permanent bonus. The newest discovery leads the list for this session. Reloading retains the lessons and returns them to catalogue order within the group.

## From ore to a split wedge

[Brin’s receipt](brin-reward.webp) points to [the recipe](brin-recipe.webp). [Review trade](brin-review.webp) still shows both slots free. Confirming [Learn Blacksmithing](brin-learned.webp) uses one slot and includes Mining. **Back to recipe → Visit bench** walks Brin to [the forge](brin-bench.webp). [The result](brin-crafted.webp) includes the wedge and one extra Blacksmithing XP. Use the wedge in **Garden → Fieldwork** before mining for rift glass.

## A meal without a primary slot

[Alden’s receipt](alden-reward.webp) points to the Satchel. Choose [Crafting](alden-recipe.webp), [Visit bench](alden-bench.webp) and [Craft](alden-crafted.webp). Cooking is common. Herbed trout grants +3 party armor for 150 seconds. Alden used only touch input in Chrome at 720 × 1280. This does not establish physical Android performance.

## A touch that used to send Brin to the wrong place

On the 720 × 1280 chart, [Fathom Quarry](quarry.webp) covers the HUD’s class trainer. Tapping the trail at (106, 298) produced the correct destination in Godot, then sent a second input to the trainer. The queued request became an interaction with [Carver Tarn](wrong-turn.webp). The atlas now stays in front until Godot has delivered both parts of the tap. The browser test requires a movement request to (−626, −47) with no interaction. It continues to [the recipe](touch-recipe.webp), [trade decision](touch-review.webp) and [completed craft](touch-crafted.webp).

## All nine journeys

Each founder completed this route in Chrome with their default class. Kest and Vara fought on the way out, then chose their trail again. [Compare the crafting results](results.webp) in table order, top to bottom. Every craft awarded one extra XP in its trade.

| Founder | Lesson output | Trade |
| --- | --- | --- |
| Alden | Herbed trout | Cooking |
| Brin | Split wedge | Blacksmithing |
| Fenn | Reed oil | Alchemy |
| Kest | River hide | Leatherworking |
| Mira | Three potions | Alchemy |
| Oren | Leaf compost | Farming |
| Rook | Bracken mail | Blacksmithing |
| Sol | Mint broth | Cooking |
| Vara | Flax linen | Tailoring |

## Mac review

The isolated Godot 4.7.2 Metal check loaded server frames captured at the chest during TestFounderHollowJourney. It opened the actual Satchel, checked the selected lesson and local bench action, and followed Review trade when present. Each gallery is alphabetical by founder ID. The Mac check covers menu presentation and navigation. The browser runs exercise travel, combat interruptions and crafting in the field.

| View | All nine recipes | Six trade decisions |
| --- | --- | --- |
| 1280 × 720 | [Recipes](1280x720.webp) | [Trade review](1280x720-review.webp) |
| 720 × 1280 | [Recipes](720x1280.webp) | [Trade review](720x1280-review.webp) |

A lesson grants supplies and a trade XP bonus. Normal proficiency rules still apply. For example, Rook’s Bracken mail fits a qualified tank. A solo damage dealer can save it for a later recruit. The chest also rolls separate personal gear.

## Replay the checks

~~~sh
FIELD_PORT=20236 scripts/expedition.command build
game=client/tmp/expedition-20236/game
godot --headless --path "$game" --script "$PWD/scripts/atlas_test.gd"
for test in lessons finds trade; do
  godot --headless --path "$game" --script "$PWD/scripts/field_${test}_test.gd"
done
(cd server && go test ./cmd/mill_preview -run '^Test(HomelandHollows|HollowLessonRetroactive|HollowLessonValidation|FieldSectionInvalidation|FounderHollowJourney)$' -count=1)
node client/e2e/expedition-trails.mjs 20236 --touch --lesson
node client/e2e/expedition-trails.mjs 20236 brin --touch --lesson
for founder in brin mira sol rook fenn kest oren vara; do
  node client/e2e/expedition-trails.mjs 20236 "$founder" --lesson
done
~~~

Each Chrome run uses a new temporary server with its own founder. The test checks the station request, the exact recipe command, a gain in the relevant trade, the named bonus and no spending. The isolated menu test also covers a full profession list, switching back to the same recipe after enrollment, and a second discovery. The focused Go tests check the exact trade XP increase, preservation of older saves and refresh of the recipe data after opening a cache.

The initial nine browser journeys ran on the staged Web export. After the touch fix, Alden completed the touch route again. After the unlearned rank correction, Brin completed both touch and desktop runs on the full build at 20238. The final Mac gallery includes the rank correction. The full Go suite passed with `GOFLAGS=-timeout=25m make test`. All 880 client tests and the Vite build passed with the existing large chunk warning.
