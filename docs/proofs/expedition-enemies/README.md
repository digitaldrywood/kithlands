# Enemy identity and warning review · December 12, 2026

The six sheets cover **10 distinct bodies and 72 appearances** in Godot 4.7.2 Forward+ on Apple M1 Max. Each row holds one camera angle across six poses. Idle height matches across rows on each sheet, including headgear. The leading silhouette uses the idle alpha channel. The final column preserves actual world scale instead. This makes it possible to tell when an enemy relies on size alone.

## Fixed during inspection

![Hall of Ropes and Last Watch tails before and after correcting the root](vanes.webp)

Hall of Ropes and Last Watch had visible cyan feathers suspended below the bats. The old generator subtracted the vane pivot as if it were the parent joint. The flying torso actually pivots at the origin. [13b250a3](https://github.com/digitaldrywood/kithlands/commit/13b250a3) corrected six translations across these two variants and the additional `vault_ash` library form. All geometry and index buffers remained byte-identical. The GLB grew by 456 bytes.

The two idle images had 63 fully transparent pixel rows between body and feathers at 512 × 512. The new images have no such gap across all twelve poses. The motion test now checks both vane roots against the torso mesh. It failed on all six old attachments at 0.745 m from the nearest vertex and passed at a tolerance of 0.055 m on the rebuilt asset. The extra library form received the attachment check only.

## Follow-up on the two highest priorities

![Matched bat and wolf silhouettes, poses and warning disks](crests.webp)

Five flying and four ground forms gained geometry in the shared menagerie. The first two columns show the old and new outlines at the same position, camera angle and magnification within each row. The remaining columns use the revised models. The earlier sheets below preserve the original evidence.

- The white listening blossom frames Echo of Briarwell. Hushwing trails paired moon reeds. The Ink moth has combed feelers and dark folded wings. Mother of Echoes has wide ear cups and divided membranes on the two wing pivots. Crown of Sleet carries branching ice.
- Quarry Howler bears a fractured iron seam, the Thicket Runner carries swept fern leaves and Keel runner has a copper-striped dorsal fin. The Widow of the Salt Road carries salt-white brow and cheek veils plus curved fangs. Her head detail is the most subtle at impact.

With the unchanged Mill Bat and Briar Wolf as controls, the 11 rows had four unique idle masks, four in pursuit, five each at tell, impact and recoil and three on collapse. The new captures have **11 distinct masks in each of the six poses**. Only the two controls match their old masks across all poses. This proves a difference in outline at the sampled view. It cannot establish recognition at a distance. In particular, the airborne bodies remain small above the warning rim.

The library grew from 520,660 to 669,980 bytes. Godot’s local imported `.scn` grew from 484,993 to 607,029 bytes. These are local measurements before distribution compression. The 13 new meshes share the existing materials and add 4,500 triangles across all nine appearances. Seven appearances each mount one mesh, the other two mount three each. The 21 previous meshes retained their triangle counts.

The local follow-up is in `client/tmp/trail-crests.BPF9NfqS` with `lineup.json`, the original 512 px captures and `masks.log`. Use the same native harness below to render the revised appearances as part of the full roster. The existing contract and motion checks passed. A second Blender rebuild reproduced the submitted GLB byte for byte.

```sh
python3 scripts/rebuild_field_art.py --only menagerie
godot --headless --path "$out/game" --script "$PWD/art/check_sovereigns.gd"
```

## Original priorities before the follow-up

1. **Distinguish the airborne hunts first.** Echo of Briarwell, Hushwing, Ink moth, Mother of Echoes and Crown of Sleet have identical idle outlines. All except Ink moth also match at impact. At warning distance the small body already merges into the upper arc. Give the Mother a divided trailing edge and Crown a high, forked crest. Preserve the dive silhouette. The Echo Warden's paired loops are a good reference for a shape that survives reduction.
2. **Separate wolf posture and coat.** Quarry Howler, The Thicket Runner, Keel runner and Widow of the Salt Road match at rest and impact. Their forward bite also changes little between the two attack samples. Try a hunched shoulder, broken mane and deeper jaw opening before adding another colored collar. Saltmaw's lower tusks and the broad antlers on Hart of Ash read distinctly.
3. **Replace three matching goblin profiles.** The False Witness, The Wick Thief and Aurik the Borrower share both sampled outlines. Give Aurik a hanging, off-center burden and the thief a hood that clears the ear. Check the hand nearest the camera. The Scrip scales and Crownwater chimneys already work at small scale.
4. **Protect attack cues on the heavy bodies.** The Undertow Archivist and Nameless Pilot separate by the wheel, but the bright book hides much of the motion. The Pilot, Toll Collector and Lockjaw cover parts of the far warning edge on the standard test disk. Try stronger movement of the book, claws or head and check the overlap on real terrain before changing the warning. Ilyra's pipes distinguish her from the Belfry Queen at rest.
5. **Give the two native hunters a second distinguishing feature.** The crown separates a guardian from a hatchling, but the smaller Prismclaw and Bellows Newt crests nearly disappear at field scale. Vary the claw and cheek profile respectively. The rising foam and cinders make these two warnings easier to separate. Recheck the cinders against orange paving.
6. **Retain the jelly's compression.** The flowering and moon-shaped forms stay distinct while stretching and flattening. The Walking Kiln and Drowned wax both resemble the basic jelly once pigment is removed. A vented rim or a broken wax lip would give them different outlines.

The exact matches above use binary alpha masks above 127 on the original 512 px transparent frames, before resizing. A match is specific to this pose and view. It does not imply shared mesh files or identical animation throughout a clip.

## Contact sheets

![Native hatchlings, hunters and guardians](habitats.webp)
![Lockjaw, Toll Collector, two winged bosses and two archivists](guardians.webp)
![Fifteen flying appearances](bat.webp)
![Seventeen wolf appearances](wolf.webp)
![Sixteen goblin appearances](goblin.webp)
![Twelve jelly appearances](slime.webp)

## Reproduction

Run from the repository root on a Metal Mac. Use an isolated, imported copy of the Godot project with current assets. Pillow 13.0.0 drew the labels and assembled the native frames. The optional `GODOT` variable selects the executable.

```sh
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/enemy-review.XXXXXXXX")
cp -R godot "$out/game"
godot --headless --path "$out/game" --import
godot --headless --path "$out/game" --script "$PWD/scripts/field_motion_test.gd"
uv run --with pillow==13.0.0 python art/enemy_review.py --project "$out/game" "$out"
```

Use `--reuse` to recompose existing PNGs with an unchanged lineup. The original local run is in `client/tmp/enemy-review.Z58wgeYZ`, with the old captures under `before/`. There are 504 native frames per run. The before/after comparison uses the same crop in both runs. The harness checks for empty and edge-clipped pose frames. Minor shader and accessory motion uses real time.

These are staged samples, using the actual actor, attachments, attack curve, recoil, collapse and warning shader. Pursuit advances the rig with local forward travel. Tell and impact sample attack ticks four and seven at 60 Hz. The final column uses a controlled 2.05 m disk at 78% charge on neutral stone, regardless of the live move. It checks occlusion and visual separation only. Phase transitions, full timing, actual cast radii, uneven terrain, night weather, browser lighting and Android require separate checks. The lineup samples phase one and representative encounter records. It does not count every spawn, alternate phase or repeated use of a rig.
