# A promise at the council

At a council, press **E** or tap **Talk to**. Each permanent story choice includes its reward, the title of the later quest and that quest's first lead. A local guide shows the first stop for each route. The server sends these captions from the same routes used for progression. The current chapter can still have work to do before the new lead becomes active.

Press **↑** or **↓** to browse, or use a number to select a path. The green row and confirmation button identify your current choice. **Escape** discards it. On reopening, pressing **Enter** without a selection does nothing. **Enter** or the confirmation button commits the highlighted path. Ordinary numbered replies and lessons remain immediate. **Enter** or keypad Enter closes the conversation once Farewell appears.

## Two homelands

| Region | Mac review and outcome | Chrome landscape | Chrome portrait touch |
| --- | --- | --- | --- |
| Ashfall Orchard | [Kiln keeper Seta](rook-metal-review.webp) · [Promise](rook-metal-promised.webp) | [Review](rook-chrome-review.webp) | [Choose](rook-chrome-selected.webp) · [Star slate](rook-chrome-answered.webp) |
| Glasshouse Hollow | [Diver Kes](fenn-metal-review.webp) · [Promise](fenn-metal-promised.webp) | [Review](fenn-chrome-review.webp) | [Choose](fenn-chrome-selected.webp) · [Dewheart](fenn-chrome-answered.webp) |

These QA saves start directly at the council site after five objectives. They advance the story for the conversation test. They do not represent a natural character level or earned inventory. Mac used keyboard navigation, Escape, reopening and confirmation. Chrome switched to a portrait viewport during the conversation. It verified the story was still undecided after reopening, after a bare Enter and after tapping a path. The final tap had to return the reward for the selected path. Touch used Chrome emulation.

The Go tests check both previews per homeland and the first stop of each local guide route. They also cover save and reload, and accepting only one answer. The Godot test uses long synthetic copy, exercises keypad confirmation, repeated input, lessons, ordinary replies, interruption by combat and Farewell. Check the Godot log for script errors in addition to its exit status.

## The other seven councils

Chrome also exercised [Alden, Mira and Vara](first.webp), [Kest, Brin and Sol](second.webp) and [Oren](oren.webp). Each run previewed the second option with Up in landscape, left with Escape, reopened, checked that Enter alone did nothing, chose the first path by number in portrait and confirmed with Enter. Each returned its promised material. The seven additional visits used a keyboard.

## Through the orchard

A separate native playthrough started Rook's homeland from camp, without a council fixture. The tour now confirms permanent choices and waits for a new server response. It [compared the paths](long-rook-decision-4.webp) and [gave the coal to the children](long-rook-decision-4-result.webp). After gathering amber and completing the Tollman's trial, [the quest tracker](jars.webp) matched the preview of The children’s winter and Count the clay jars. Rook gathered both clues, [answered Seta](after.webp), earned two leaf compost and four Farming experience, restored the orchard and [joined Alden at camp](camp.webp). The automatic tour uses guided trials. It tests progression and presentation without evaluating manual puzzle difficulty.

## Reproduce

Run in the expedition checkout. The browser driver owns its temporary server, save and Chrome profile. The local Mac release has a separate QA profile for its founder smoke test.

```sh
make test
(cd server && go test ./cmd/mill_preview -run 'Test(Pledge|Bell|CouncilHallRoutes)' -count=1)
(cd server/cmd/mill_preview && go test . -run '^TestChronicleChoices$|^TestFellowshipRoutes$' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20160 scripts/expedition.command build
godot --headless --path client/tmp/expedition-20160/game --script "$PWD/scripts/field_dialogue_test.gd"
out=$(mktemp -d)
for hero in rook fenn; do
  (cd server/cmd/mill_preview && KITHLANDS_COUNCIL_HERO=$hero KITHLANDS_COUNCIL_FIXTURE="$out/$hero.json" go test . -run '^TestCouncilFixture$' -count=1)
  FIELD_COUNCIL=1 FIELD_SCENARIO="$out/$hero.json" FIELD_PROOF="$out/$hero" FIELD_PORT=20159 scripts/expedition.command mac
  node client/e2e/expedition-council.mjs 20160 "$hero"
done
for hero in alden mira vara kest brin sol oren; do
  node client/e2e/expedition-council.mjs 20160 "$hero" --keyboard
done
FIELD_ORIGINS=rook FIELD_PROOF="$out/long" FIELD_PORT=20159 scripts/expedition.command mac
FIELD_PORT=20161 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20161/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$out/local" client/tmp/expedition-20161/Kithlands.app/Contents/MacOS/Kithlands
bash scripts/expedition_browser.sh 20160
```

All 22 tested Go packages passed, including mill_preview in 534.208 seconds. The 880 client tests passed. The client build passed with the existing Vite chunk warning. The local app signature and founder smoke run passed.
