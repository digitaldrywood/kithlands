# Leave the kiln hub clear

On codex/old-mill-3d after 394d6a38. Left is the previous placement.
Right is the same action point with the bed moved between the copper seeds.

![Ashfall kiln at the old and new positions](bed.webp)

The planter was 36 cm from the hero’s destination and its outer rim had
a radius of 76 cm. The hero stood among the flowers. The new centre is
1.26 m from the hub. The plant, coal bed, light, interaction marker and
work animation share the offset. The Go coordinates, quest and save format
are unchanged. The rim remains walkable.

![Rook arriving, the puzzle and a successful return to play](trial.webp)

A separate Chrome session used Rook at the actual quest step. A local
Go test overlay started the story, completed steps zero and one with
playChapter and placed the hero at the kiln. At 1280 × 720 clicking
(702, 345) opened Coals in the bloom. Clicking lamps 2, 3, 6 and 8
solved board 010101001. The response confirmed three mastery points and
the objective changed from 2/10 to 3/10. See landmark-rook-BAaPcN
and color-8nIMRtfA/solve.log under client/tmp.

## Surface and light

![Ripple troughs before and after](terrain.webp)

The wave phase drives a rough mix of dark shell fragments. Their normals
stay on the seabed as caustics travel overhead. Moving caustics differ
between captures.

![Cooling fissures before and after](clinker.webp)

Cool shoulders trap fine ash. The effect is subtle in the dry scene.
It softens the rock lip and changes reflections, keeping the hot seams
visible. Neither effect requires another texture fetch. The existing
portrait light simulates bounce near the hero in these two climates.
It stays near shoulder height when the camera rises and eases back to
the neutral close view. This approximation follows the camera.

## Matched views

Read down each sheet for native before, native after, Chrome before and
Chrome after. Each pair shows HUD on and off. Orbit columns use the same
four camera positions. The benchmark uses Alden as a consistent visitor.
The combat and puzzle runs use the local heroes.

![Glasshouse Hollow](fenn.webp)
![Glasshouse Hollow camera sweep](fenn-orbit.webp)
![Ashfall Orchard](rook.webp)
![Ashfall Orchard camera sweep](rook-orbit.webp)

![Live Cinderling and Tideglass warnings, impact and recovery](battle.webp)

The combat captures use release exports on fresh companies. They show
the first attack cycle. No changes to combat rules.

## Reproduce

Run from the checkout root. Use the old revision for the baseline and the
new one for the final captures. Run native and Chrome in the foreground
one at a time. A discarded first native run lost frames behind Chrome.
Use distinct prefixes and ports for each run.

```sh
d=$(mktemp -d "$PWD/client/tmp/kiln-XXXXXXXX")
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20016 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20017 scripts/expedition.command web
# While the profile server runs, in another terminal with the same d
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20017 >"$d/final-chrome.log"
python3 scripts/expedition_compare.py --mac-before "$d/baseline" --mac-after "$d/final" --web-before "$(head -1 "$d/before-chrome.log")" --web-after "$(head -1 "$d/final-chrome.log")" --orbit
FIELD_PORT=20020 scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 20020 --battle
bash scripts/expedition_browser.sh 20020
(cd client && npm test && npm run build)
```

The comparison viewer is in client/tmp/field-comparison-vfiyvp7d.
The Mac prefixes are baseline and final in color-8nIMRtfA. Chrome used
expedition-benchmark-LHGbxJ and expedition-benchmark-DOrbVO. The battle
captures are in landmark-rook-1ne6tF and landmark-fenn-vi1gnQ.

## Frame timing

Apple M1 Max at 1280 × 720, Metal Forward+ limited to 60 and Chrome
WebGL Compatibility. Each row summarizes 12 short views. The last column
is the largest of the 12 frame interval 95th percentiles.

| Run | Lowest view FPS | Worst p95 ms |
| --- | ---: | ---: |
| Mac baseline | 59.4 | 17.50 |
| Mac final during exports | 57.6 | 23.83 |
| Mac repeat after exports | 60.0 | 17.22 |
| Chrome baseline | 119.6 | 10.30 |
| Chrome final | 118.8 | 10.40 |

The isolated repeat recovered the missing frames. This does not establish
a cause for the earlier dip. These short static camera checks leave
sustained field performance and physical tablet play open.
