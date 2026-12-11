# The Old Mill visual benchmark

Use **Z** for the close camera, **H** to hide the interface and **L** to cycle
weather. The wheel also adjusts distance. The camera keeps its compass bearing.
The close view gives up some situational awareness and the hotbar can cover
the hero's feet. Return to the default view before a large fight.

## Production choices

- Use [Blender in background mode](https://docs.blender.org/manual/en/latest/advanced/command_line/arguments.html)
  to build original, editable meshes using Python. This works on Apple silicon
  without a plug-in, an account or a hosted generation service. The published
  [TRELLIS.2 requirements](https://github.com/microsoft/TRELLIS.2#installation)
  call for Linux and at least 24 GB of NVIDIA GPU memory. That rules out
  its official local pipeline on this Mac.
- Use [Godot Forward+](https://docs.godotengine.org/en/stable/tutorials/rendering/renderers.html)
  on Metal for Mac. It adds ambient occlusion, ACES tone mapping, subtle bloom
  and far depth of field when zoomed in. Set FIELD_QUALITY=compatibility to
  compare the same content on the lighter renderer. Web uses Compatibility.
  On web and mobile the game lowers shadow cost and the far clipping distance,
  disables MSAA and selects simpler meshes sooner. Test Android on a physical
  device before claiming support or deciding frame budgets.
- Keep [automatic mesh LOD](https://docs.godotengine.org/en/stable/tutorials/3d/mesh_lod.html)
  on. Check fine details in motion with the regular camera. The assembled
  building shares geometry batches, the wheel rotates independently and
  woodland instances are grouped by cell. Preserve animation pivots on export.
- Separate [color, surface relief, roughness and occlusion](https://docs.godotengine.org/en/stable/tutorials/3d/standard_material_3d.html).
  The two custom linear data maps encode XY slopes, cavity occlusion and
  diffuse variation in RGBA. Keep mipmaps on and alpha-border processing off.
  The actor textures are embedded in GLBs and extracted by Godot at import.
  Inspect vertex colors on every surface, particularly the first material.

## Rebuild and review

Run from the worktree root with Blender 4.2.2, uv and Godot 4.7.2. Models
and maps are checked in. Only run the generators for assets being edited.
Run these after legacy actor and fauna scripts, which share some output paths.

```bash
blender=/Applications/Blender.app/Contents/MacOS/Blender
for model in mill forge_heroes nocturnes; do
  "$blender" -b -t 2 --factory-startup --python-exit-code 1 -P "art/$model.py"
done
"$blender" -b -t 2 --factory-startup --python-exit-code 1 --python-expr 'import runpy; runpy.run_path("art/region.py")["kit"]()'
uv run art/surface_maps.py
godot --headless --path godot --import
mkdir -p client/tmp
FIELD_PORT=18965 FIELD_PROOF="$PWD/client/tmp/visual-$(date +%s)" FIELD_VISUAL=1 ./scripts/expedition.command mac --max-fps 36
```

The proof tour records the HUD and zoom on a disposable save. It then disconnects
the snapshot handler, hides live actors, and poses models with sample equipment.
The three mill views use the same camera. Compare a baseline from before editing
with the new captures. Keep the renderer fixed when isolating asset changes.
A comparison of the old Compatibility and new Metal defaults includes both
lighting and asset changes. Test creation and travel separately on a fresh
web save. Do not treat the posed captures as proof of combat or frame rate.

This pass covers Alden, Rook, the wolf, bat, mill, trees, water and surface
materials. Class gear overlays change shoulder construction, trims and cuffs.
They do not replace the underlying outfit. Other heroes, many props and the
illustrated portraits still use earlier assets.
