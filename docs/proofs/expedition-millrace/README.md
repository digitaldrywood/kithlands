# Old Mill · December 12

Left shows the previous river shader from 2a91066a. Right shows the same camera with reflected timber, wheel and lanterns. The wheel, foam, spray and particles keep moving. Actors, markers, HUD and sky overlay are hidden for this comparison.

| Camera | Forward+ on Metal | Chrome WebGL 2 |
| --- | --- | --- |
| At the wheel | [Low](metal-low.webp) | [Low](web-low.webp) |
| Typical play distance | [Play](metal-play.webp) | [Play](web-play.webp) |
| Looking back towards the bridge | [Evening](metal-evening.webp) | [Evening](web-evening.webp) |

The effect is most visible up close at dusk. At normal play distance the surface mainly shows the current. Three planes approximate the local architecture. The rim rotates with the mesh and the three highlights follow lamp positions and energy. The existing refraction samples gravel under the river. Other moving objects, party members and foliage have no mirror images. Regional ponds use a separate shader.

## Cost

Mac M1 Max, 1280 × 720, Godot 4.7.2. Four 1.25 s windows in old, new, new, old order per view, after 14 settling frames each. Each pair lists both observations. Frame times in milliseconds. Discarded an interrupted Metal run that reported insufficient visible frames and repeated it in the foreground. These samples exclude loading, network updates and combat. The display cadence limits how small a cost they can resolve.

| View | Old median | New median | Old p95 | New p95 | Old draws | New draws |
| --- | --- | --- | --- | --- | --- | --- |
| native low |16.67 / 16.66 | 16.68 / 16.67 | 16.94 / 16.92 | 16.89 / 16.88 | 127 / 127 | 128 / 127 |
| native play |16.66 / 16.65 | 16.66 / 16.67 | 16.88 / 16.9 | 16.89 / 16.92 | 240 / 240 | 240 / 240 |
| native evening |16.67 / 16.65 | 16.66 / 16.67 | 16.82 / 16.85 | 16.91 / 16.83 | 101 / 101 | 101 / 101 |
| chrome low |8.3 / 8.3 | 8.2 / 8.3 | 9.9 / 9.9 | 10.0 / 9.8 | 75 / 75 | 75 / 75 |
| chrome play |8.3 / 8.3 | 8.3 / 8.3 | 9.9 / 9.9 | 9.7 / 10.0 | 179 / 179 | 179 / 179 |
| chrome evening |8.4 / 8.3 | 8.3 / 8.3 | 10.0 / 10.1 | 10.0 / 10.0 | 77 / 77 | 77 / 77 |

The Web export imports the 512 × 256 atlas as 87,174 bytes including mipmaps. Regenerate in an imported project containing assets/mill.glb with the following command.

```sh
STUDIO_OUT="$PWD/godot/surfaces" godot --path godot --script "$PWD/art/mill_reflections.gd" --resolution 320x240 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy --quit-after 80
```

Local run files in client/tmp/race-1797108731091 include field_profile.gd, compare.gd, native.log and chrome.log. The Web QA build used FIELD_PROFILE=1 and port 19768. The timing script switches the river shader on the same material and restores its parameters between windows.
