# How light catches a scaled creature

Compare the blue plates along the mantis’s flank and the newt’s forehead under the same camera and lighting. The difference is subtle. The animations, water, sparks and sampling times vary between frames.

| Guardian | Before | After | Before with HUD | After with HUD |
| --- | --- | --- | --- | --- |
| Reef mantis | [Shell](fenn-before-clean.webp) | [Shell](fenn-after-clean.webp) | [Bridge](fenn-before.webp) | [Bridge](fenn-after.webp) |
| Kiln newt | [Scales](rook-before-clean.webp) | [Scales](rook-after-clean.webp) | [Bridge](rook-before.webp) | [Bridge](rook-after.webp) |

The [shader](../../../godot/field_hide.gdshader) samples a texture from three directions. On a sloping cheek, two samples might pull light in different directions. Each now contributes along its own axes. The material removes the part of the tilt that points straight out of the cheek and ignores the model’s scale. It still reads the same three samples.

Run node client/e2e/expedition-relief.mjs to compile the shader function in WebGL 2. It compares seven pixel values with known normals including opposite slopes, rotation, uneven scaling and a tilt perpendicular to the surface. Godot’s field_highlight_test.gd and field_bank_test.gd cover selection, material isolation and foot contact.

Follow the [wildlife benchmark](../expedition-tracks-uNxoUIJ6/README.md#reproduction) using the web commands with isolated ports. Both short headless Chrome captures reported 60 FPS with the HUD on and off. Draw calls with the HUD remained at 267 for the mantis and 256 for the newt. Both captures reported 337,584 more GPU bytes after the change. These runs do not measure extended play or native rendering.
