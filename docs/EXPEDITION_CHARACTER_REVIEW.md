# Character and motion review · December 12, 2026

## Decision

Keep character production and locomotion open in [sections 4 and 5](EXPEDITION_GOAL.md#4-character-and-creature-production). At creation distance the biggest remaining repetition is the cut of the clothes across societies. In motion the clearest gap is how similar most upright bodies look when they turn, brake or fall. At portrait distance hair, fingertips and the edge of a sleeve deserve attention before adding more jewelry.

This is a visual review of existing evidence through `f002a24b`. No additional export was made for this review. The gallery predates the newest runtime changes. Small stills can establish silhouette and pose. They cannot establish timing, clean skin weights or continuous contact.

## What the evidence shows

| Evidence inspected | What reads clearly | Where it breaks down |
| --- | --- | --- |
| Chrome creation gallery, all 27 level-one kits | Alden's Warden has chain panels and a structured shoulder, the Hunter wears fitted leather and the Springkeeper has a long divided gown. Brin has a much lower center of mass than Sol. Fenn keeps a finned tail across three classes. | At thumbnail scale Kest’s three brown leather outfits rely heavily on the held item. The cream gown and dark stole recur on Alden, Mira, Rook and Sol. Several plate torsos share the same layered arcs. |
| Nine Mac founder views and portrait comparisons | Rook's cracked dark skin, Oren's vertical bark and crown, Kest's hooked bill, Fenn's swept crest and Brin's beard survive the smaller icon. | Mira and Vara have similar hair masses and profiles. Straight hair ends look like individual rigid strips against the back of a helmet. Alden's fringe and beard have very uniform edges. The portrait pairs cover few expressions. |
| [Equipment and nine live first objectives](proofs/expedition-study/README.md) | Fingers turn to display the fitted setting. The empty hand remains visible, including beside Fenn's flasks. The tail replaces boots. Crouching, tapping rock, greeting, examining a find and raising hands are distinct. | Close fingers look rounded and uniformly spaced. A hand may stop short of the prop. Live checks covered only the first objective per origin with one class each. |
| [Rig sequences and two live warning responses](proofs/expedition-motion/README.md) | The tail banks differently from a biped. The nine rows show lowered weight, an off-axis escape and recovery. The earlier 27-pair route measured 11.42 mm peak support drift and 2.42 mm sole error. | Several bipeds settle on the same side after a fall. Walk, run and braking frames remain close in silhouette. The tail study found up to 4 mm of penetration. Browser and Android movement still need a matched pass. |
| [Regional predator studies](EXPEDITION_NATIVE_FAUNA.md), hunter shot and healing sequence | The low, jointed newt and tall, raised claws of the mantis separate well. Both remain readable against the warning circles. Hand and launch effects read at ordinary combat zoom. | Bright claws and eye plates pull attention from smaller joints. Other ordinary families, elites, uncommon encounters and bosses still need equivalent proof. |

## Highest-value next passes

1. **Cut distinct clothing around the body.** Start with Kest's leather classes and the repeated cream robes. Try a shorter split hem that clears the feathers, a fitted field satchel and an asymmetric feather guard. Give Rook heat-darkened overlapping folds and Mira a lighter pleated skirt. Keep the armor proficiency and equipped-slot overrides intact. Compare all 27 from front, side and rear with props temporarily hidden.
2. **Prove one deforming shoulder and hand.** Use Alden and Fenn as opposing test cases. Inspect the upper-arm twist, elbow crease, wrist taper and thumb side of a closed grip with and without a sleeve. Keep rigid fittings on their attachment points. Compare a continuous weighted sleeve against the current bend at full reach, through a draw and on recovery. Check stretched edges, seam openings and prop contact before extending the technique. Keep the existing grip and foot tests.
3. **Give weight transfer a visible profile.** Test a short planted pivot for Brin, a wider deceleration stance for Sol and a delayed tail sweep for Fenn. Capture starts, 90° and 180° changes, interrupted strides and collapse on flat ground and a ramp. Review at normal and quarter speed at 30 and 60 fps. Preserve the measured contact baseline and resolve the tail intersection. Match Mac and Chrome cameras.
4. **Vary the face at rest and under effort.** Break up hair tips and beard contours, soften the brow-to-lid transition, and check near and far eye focus. Compare the same ancestry with different face settings in profile, at rest, during a cast and after a hit. Render each small HUD portrait alongside the large face.
5. **Audit enemy families individually.** Build a row per distinct body with idle, pursuit, tell, impact, recoil and collapse. Pair the ordinary and guardian versions at equal apparent height to expose differences hidden by scale. Prioritize families that lose their identity in silhouette. Check silhouette and warning readability again under native and browser lighting.

## Evidence locations

The [motion](proofs/expedition-motion/README.md) and [inspection](proofs/expedition-study/README.md) pages contain committed sheets and reproduction commands. The [art guide](EXPEDITION_ART.md) records the Blender and Godot workflow. Local proof paths below are relative to `client/tmp/` and are outside Git.

- `company-gallery-4xsndsbr/index.html` with the nine `*-1.png` Mac views and every Chrome `*-3.png` through `*-5.png` kit.
- `homepredators-67Dsjmyp/` with `check-face.jpg`, `portrait-compare.jpg`, `six-comparison.jpg`, `armorapproved-high-Cowl.jpg`, `wildfinal.jpg`, `wildlive.jpg`, `finalswingalden-cleave.jpg`, `hunterfinalshot.jpg` and `keeperfinalmend.jpg`.

## Follow-up after the review

[Seven regional patterns](proofs/expedition-tailoring/README.md) address the first priority. Their matched front, rear and running captures include a correction to calf coverage discovered when testing Brin’s shorter hem. The earlier gallery remains the baseline. The other priorities are still open.

## Head studies and weight transfer

[Planted pivots](proofs/expedition-motion/README.md#planting-the-feet-during-stops-and-turns) address part of priority 3. [Alden before and after](proofs/expedition-faces/alden.webp) shows the previous head above the new one. The temple layers connect to a lower crown, the long lock behind the ear follows the jaw, and the moustache blends into the beard. In the first revision the trailing lock was still visibly detached in profile. The second revision pulled it in. Only Cowl changed vertex count (22,534 to 23,552). The GLB grew by 49,936 bytes. The HUD portrait was regenerated with the studio.

[All nine founders](proofs/expedition-faces/profiles.webp) are shown in alphabetical order with no headwear, facing front, three-quarter, profile and rear three-quarter. Render a fresh sheet's source frames without overwriting portraits with:

```sh
out=$(mktemp -d "$PWD/client/tmp/head-review-XXXXXXXX")
STUDIO_FACES=1 STUDIO_OUT="$out" godot --path godot --script "$PWD/art/studio.gd" \
  --resolution 384x384 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
for test in head tangent outfit_motion
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

The December 12 Metal run saved 45 files under client/tmp/beard-1797101755936/heads including nine framed portraits. All 27 helmet checks and 27 outfit routes passed. Peak support slide was 11.42 mm, sole error 2.42 mm. The three imported normal-mapped clothing surfaces retained tangents. This is a neutral-pose study. Expression changes, interchangeable hairstyles, bright highlights on Vara's fringe and the uniform locks on Brin still merit close review.

[Native enemy contact sheets and ranked findings](proofs/expedition-enemies/README.md) cover the fifth priority across ten bodies and 72 appearances. The pass found and repaired detached vault bat feathers. Matching silhouettes among named hunts and warning visibility under field and browser lighting remain open.

## December 12 fitted elbows

[Matched Alden and Fenn reach study](proofs/expedition-elbow/README.md) compares the starter sleeve with a deforming insert under Mail and Leather. It also covers Plate in the 27-kit attachment tests. The elbow seam now bends with the cuff. The shoulder and finger work in item 2 remains open.

## December 12 Brin and Vara

[Matched Metal profiles](proofs/expedition-faces/brin-vara.webp) show Brin before and after, then Vara before and after. Brin's broad forehead now has an off-center copper wave and a curl over one brow. The swept temples expose the ear and clasp above the three beard plaits. Vara's cooler, darker silver roots turn up behind the ears into a high tie. Shorter layers cover the nape. The moon circlet, cheek markings and paired front braids remain visible. The rear hair and bangs still have some straight edges in extreme close-up.

[Live rig fittings](proofs/expedition-faces/brin-vara-fittings.webp) show the dawn headpiece at rest, blink, focus with a rightward glance, then equipped headgear. The middle two samples use explicit blend values on the live actor in the fittings studio. The animation check separately advanced the pose controller on 36 appearance combinations and checked both beard dyes and clasps. All 27 headgear fittings, 27 outfit motion routes and three imported tangent surfaces passed.

| Founder | Cowl vertices before and after | GLB increase |
| --- | --- | ---: |
| Brin | 22,001 to 22,650 | 32,652 bytes |
| Vara | 16,900 to 19,352 | 119,176 bytes |

Only Cowl changed position data. Some procedural vertex tints changed on other parts. The two refreshed HUD portraits add 3,900 bytes combined. The sixth Blender iteration removed coincident nape locks found during export. The final build, import and native studio captures completed without warnings. Rebuild in a scratch copy with the following commands, then run the Metal head study and the three fit tests above. No package or browser check was made for this change.

```sh
KIN_ONLY=vara,brin /Applications/Blender.app/Contents/MacOS/Blender -b -t 2 --factory-startup --python-exit-code 1 -P art/forge_kin.py
godot --headless --path godot --import
godot --headless --path godot --script "$PWD/art/check_expressions.gd"
```

## December 12 Kest and Oren

[Matched neutral portraits](proofs/expedition-faces/kest-oren.webp) show Kest before and after, then Oren before and after. Kest has a stronger keratin hook and small feather layers at the temples. Oren's side roots cover the smooth patch between the antler and cheek. Both keep their original face proportions and gaze channels.

[Helmet and expression comparison](proofs/expedition-faces/kest-oren-fittings.webp) uses the same row order. Columns show rest, half blink, full blink, focus with a rightward glance and equipped headgear. The old blink compressed the pupil into a line. Closing folds now cover the round eye. Kest's amber iris markings travel with the pupil. Oren's bark eyelid stays attached during a glance.

The last iteration adds 52,352 bytes to Kest and 125,152 to Oren. Only Cowl and Expression changed position data. Procedural vertex tint also varied on the body. The two HUD portraits grew by 640 bytes combined. The native Metal studio rendered 45 unhelmeted samples including HUD portraits and 54 fixed equipment and expression samples. The 36 appearance, 27 helmet, three tangent and 27 outfit checks passed. The crown tips can extend beyond these tight crops. Use the wider equipment studio for full helmet outlines. Browser and Android packages were outside this check.

Run the same head study and tests as above with `KIN_ONLY=kest,oren`. The fixed expression studio now covers all nine founders, including a sixth sample combining blink and focus. These samples deliberately set the weights directly so that the same frames can be compared. The separate expression script exercises the animated rig.

```sh
out=$(mktemp -d "$PWD/client/tmp/eye-review-XXXXXXXX")
STUDIO_MATRIX=expressions STUDIO_OUT="$out" godot --path godot --script "$PWD/art/fittings.gd" \
  --resolution 96x96 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
```

## December 12 · Riverfolk and ceremonial headwear

[Alden from four angles](proofs/expedition-faces/riverfolk.webp) shows the former model above the new one. The side part now curves around the temple, sideburns join the beard, and the rear locks taper at the neck. The model gained 146,220 bytes. The matching HUD portrait shrank by 392 bytes. The loose ends and upper wave still show angular edges under close inspection.

The new bands use raised rims, tapered leaves and inset stones. Alden's band shifts forward to clear the fringe. Brin and Vara have extra clearance at the temples and Mira wears the band above her green diadem. See [front](proofs/expedition-faces/diadem-0.webp) and [side](proofs/expedition-faces/diadem-1.webp). Columns show bare, Dawn, Laurel and Wings. Rows show Alden, Brin, Fenn, Kest, Mira, Oren, Rook, Sol and Vara. These 72 Metal studies cover default hairstyles. Some feathers, braids and horns still hide sections of the band from the side. They do not cover every custom build or hairstyle.

[Browser founder screen](proofs/expedition-faces/creator.webp) shows the close camera nearer eye level. Rotation arrows now render in front of the model. The first wide-shouldered figure obscured both controls in the previous close-up. Lighting and backdrop changes ramp in only as the camera approaches the head.

Reproduce from a clean staging copy. Keep generated images outside the production portrait folder until reviewed. Copy only the selected model and matching portrait.

```sh
out=$(mktemp -d "$PWD/client/tmp/river-study-XXXXXXXX")
FORGE_OUT="$out" /Applications/Blender.app/Contents/MacOS/Blender -b --factory-startup -t 2 --python-exit-code 1 -P art/forge_heroes.py
cp "$out/hero.glb" godot/assets/
godot --headless --path godot --import
STUDIO_FACES=1 STUDIO_OUT="$out/faces" godot --path godot --script "$PWD/art/studio.gd" --resolution 384x384 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
STUDIO_HEADWEAR=1 STUDIO_OUT="$out/fittings" godot --path godot --script "$PWD/art/expression_studies.gd" --resolution 384x384 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
godot --headless --path godot --script "$PWD/art/check_expressions.gd"
for test in head tangent outfit_motion
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
FIELD_PORT=19762 bash scripts/expedition.command build
node client/e2e/expedition-headwear.mjs 19762
node client/e2e/expedition-headwear.mjs 19762 --touch
```
