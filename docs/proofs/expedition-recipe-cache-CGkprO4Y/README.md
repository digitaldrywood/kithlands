# Reuse unchanged recipe lists

The server already sends a recipe table only when its contents change.
The client used to copy it on every update. The new client makes each
decoded recipe and its nested requirements read-only and shares that
table until a replacement arrives. Inventory and roster views still own
mutable copies.

## Cost of completing a snapshot

Three alternating runs per build with the same disposable init response
(208 recipes and nine roster rows). Each run discarded 50 warmup samples,
then timed 500 calls per case. Values below are the median of the three
run medians. See [baseline](before.txt) and [new measurements](after.txt)
for all samples including p95. This measures the Godot cache step only.
JSON decoding, network time, server costs and rendering are excluded.

| Input | Before | After |
| --- | ---: | ---: |
| All three tables unchanged | 339 µs | 61 µs |
| New recipe table | 457 µs | 633 µs |

The tradeoff is more work on a changed table. During one Chrome boss
encounter, one of 124 tagged party responses carried recipes. Opening
crafting, learning trades and collecting supplies can produce more changes.
These timings do not establish a frame-rate improvement.

![Healer, direct control, resumed and normal tactics](battle.jpg)

![Patterns, filter choice, automatic packing and save reload](verified.jpg)

## Repeat the checks

Use a separate test server for the init frame. The command below assumes
that server is on port 19965. For the baseline, use field_link.gd from
e6e8b3d2 in a separate disposable stage with the same benchmark script.

~~~sh
FIELD_PORT=19963 scripts/expedition.command build
curl -fsS -d '{"init":true}' http://127.0.0.1:19965/step > "$d/frame"
game=client/tmp/expedition-19963/game
godot --headless --path "$game" --script "$PWD/scripts/field_section_cost.gd" -- "$d/frame"
godot --headless --path "$game" --script "$PWD/scripts/field_sections_test.gd"
godot --headless --path "$game" --script "$PWD/scripts/field_storage_test.gd"
node client/e2e/expedition-party-battle.mjs 19963
node client/e2e/expedition-party.mjs 19963 --workshop
bash scripts/expedition_browser.sh 19963
FIELD_PORT=19964 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19964/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$d/finalmac" client/tmp/expedition-19964/Kithlands.app/Contents/MacOS/Kithlands
~~~
