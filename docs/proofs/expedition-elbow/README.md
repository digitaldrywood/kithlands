# The bend between sleeve and cuff

Each pair shows the old sleeve on the left and the fitted insert on the right. The camera follows the right elbow. Read each row from rest into an action and back through recovery. These are Godot 4.7.2 Metal renders in the fittings studio, with the same rig and gear on each side of the comparison.

![Paired Metal renders of the four sleeves](sleeves.jpg)

| Wearer | Rest | First action sample | Second action sample | Recovery |
| --- | ---: | ---: | ---: | ---: |
| Alden Mill Warden | 36 | **46** | 54 | 68 |
| Alden Pine Hunter | 36 | 46 | **58** | 68 |
| Fenn Field Alchemist | 36 | 46 | **49** | 68 |
| Fenn Frostblade | 36 | **42** | 46 | 68 |

The gesture starts at tick 38. Bold ticks mark the longest shoulder-to-palm distance sampled in rig space at 60 Hz from ticks 39–75, using the right palm point from work_contact.gd. The hunter's old upper sleeve ended at a square edge above the bracer. The insert now bridges it even during the tight draw. The Warden retains mail above the bend and gains a flexible dark lining under the elbow. Fenn's fins and the Hunter's shoulder trim hide parts of the crease at some angles.

![Compatibility closeups at tick 46 of the Hunter, Warden and Frostblade](compatibility.jpg)

A separate desktop OpenGL Compatibility render caught a double color conversion in the first pass. These crops show the corrected fabric. A packaged browser run remains separate.

## Scope and cost

The starter sleeve turns inward where the insert begins. The insert blends rotation about the elbow between the upper arm and the final forearm pose. It shares mesh data by size, uses the existing twill relief and adds 480 triangles and one mesh submission per visible elbow before shadows. Cloth flounces and equipped shoulders keep their own geometry. Hand shapes, equipment attachment points and skin geometry are unchanged. The palm contact and foot tests still pass. Full shoulder skinning, more individual finger poses and contact with every prop remain open.

## Reproduce

Run from the repository root. Use a fresh output folder for each renderer.

```sh
for method in forward_plus gl_compatibility
do
  STUDIO_MATRIX=elbow STUDIO_OUT="$(mktemp -d "$PWD/client/tmp/elbow-XXXXXXXX")" \
    godot --path godot --script "$PWD/art/fittings.gd" --resolution 96x96 \
      --rendering-method "$method" --audio-driver Dummy || exit 1
done
for test in finish inspection limb volley outfit_motion
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

All five checks passed on December 12. The 27 starter routes check both inserts, full endpoint weights, shoulder replacement and restoration. The limb check reported 0.09 mm attack drift. The outfit test measured 11.42 mm maximum support slide and 2.42 mm sole error.
