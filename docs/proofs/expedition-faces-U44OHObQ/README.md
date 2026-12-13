# Faces in motion

Compare [the old and new hair in Chrome](compare.webp). Mira’s locks now follow the part over her crown. Vara’s sides run under the clasp toward a rounded tail. The loose strands stay closer to the hair. The left column is 5ecdd5ad and the right is the new build. The creator runs a live idle animation, so glances and turns can differ.

## Sculpt and expression

The [matched front](front.webp) and [side](side.webp) views use fixed studio lighting on Mac Metal. From top to bottom the rows show Alden, Brin, Fenn, Mira, Rook, Sol and Vara. Each pair shows the old face on the left. These seven share a facial surface. Kest and Oren have separate eye construction and retain their existing GLBs.

- The skin rolls around the nasal wing. A tapered strip of shaded skin forms each nostril. The lip corners return into the face, and a shallow fold separates the lower lip and chin.
- The outside third of the brow rises with a small difference between sides. The rim of the iris curves behind the eyelids. Each glance is projected over the individual eye socket during the Blender build.
- [Six eye poses](eyes.webp) show left, resting, right, focused, partial blink and closed. Compare the green of Mira’s irises in the fourth row. Highly reflective eyes, angular braids and the broad planes of the chin still read as stylized at close range.

## Measuring the problem

The original animation test verified that the eyes moved. On Mira the inward-moving iris could sink behind the white of the eye. The new check casts parallel rays toward the front of the face from moving vertices at both gaze extremes. It measures exposed vertex samples, which include highlights and repeated vertices at colour boundaries. It does not measure pixel coverage. The two eyes should have similar exposure with some occlusion by the lids.

For this set of rigs the check requires at least 75% of samples per eye to clear the surrounding geometry and a gap of at most ten percentage points. Across seven heads, four appearance codes and two directions, [the baseline](20238.txt) failed 56 cases and [the revision](20240.txt) passed all 56. On Mira’s default right glance the gap fell from 31.7 to 2.5 points. The largest gap in the new set was 6.5 points. Revisit those thresholds if the eye topology changes.

## Gameplay and size

[Local Mac application](mac.webp) shows creation, targeting, combat and a drop. The Apple Silicon app passed local signature verification and ran in its own QA profile. This is an ad hoc build for this machine. Desktop Chrome and portrait touch emulation reached the field, saved and reloaded. Physical Android performance remains open.

| Chrome | Frontal | Turn |
| --- | --- | --- |
| Desktop | [Nine faces](web-front.webp) | [Nine profiles](web-profile.webp) |
| Touch emulation | [Nine faces](touch-front.webp) | [Nine profiles](touch-profile.webp) |

The initial Brotli game pack grew from 16,443,159 to 16,453,526 bytes. Including every separately loaded hero and the region pack, the combined difference was +82,716 bytes. These file comparisons exclude the engine and HTTP overhead. All nine hero GLBs reproduced byte for byte from the updated Blender recipes.

## Replay

Run from the repository root. The Web build uses an isolated staging directory. The head fitting test reads shared data relative to that directory.

~~~sh
python3 scripts/rebuild_field_art.py --only forge_heroes --only forge_kin
FIELD_PORT=20240 scripts/expedition.command build
stage=client/tmp/expedition-20240
test -e "$stage/shared" || ln -s "$PWD/shared" "$stage/shared"
for file in art/check_{expressions,gaze}.gd scripts/field_{head,stride,knockdown,support,swim,outfit_motion,motion_storage}_test.gd
do
  godot --headless --path "$stage/game" --script "$PWD/$file"
done
STUDIO_LIDS=1 STUDIO_OUT="$(mktemp -d)" godot --path "$stage/game" --resolution 640x640 --rendering-method forward_plus --rendering-driver metal --script "$PWD/art/expression_studies.gd"
node client/e2e/expedition-headwear.mjs 20240 --faces
node client/e2e/expedition-headwear.mjs 20240 --faces --touch
FIELD_PORT=20242 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20242/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-20242/Kithlands.app/Contents/MacOS/Kithlands
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~

The client suite passed 880 tests. Vite still reports a large chunk. The first head fitting run lacked the link to shared data. With the link in place the test checked 27 fittings.
