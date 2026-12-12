# Glasshouse Hollow current and sand

![Glasshouse Hollow comparison](channels.webp)

**Top** compares Metal before and after. **Middle** compares Chrome before and after. **Bottom** shows the revised scene with the HUD on Metal and Chrome. All four samples used the same stationary benchmark at 1280×720. The left samples come from the orchard run immediately preceding this change, with the same Fenn shader, assets and camera. Fish, particles and water move during the capture.

The old reef shader laid gravel and moraine underneath shell chips and coral. The new reef samples only its own relief. The travelled channel uses the existing terrain mask to thin the shells, mute the brightest caustics and soften the path edge. The margins retain the fractured blue shelf. Other homelands still use the original ground relief.

![Moving caustic detail](currents.webp)

These cropped views show the same 240×150 patch of the revised southern approach at two times roughly 1.6 seconds apart on Metal and Chrome, respectively. Refracted highlights move across the stationary ripples.

## Local contrast check

For each original HUD-free PNG, convert each crop to 8-bit gray and measure the RMS difference from a Gaussian blur of sigma 2 pixels. Lower values mean less fine detail competing with actors. The fixture uses a stationary hero. This is an image diagnostic, not a performance measurement.

| Crop in pixels | Metal before → after | Chrome before → after |
|---|---:|---:|
| Southwest 148×50 at 252,456 | 14.2 → 8.8 | 11.5 → 6.6 |
| East 104×35 at 940,273 | 17.8 → 11.9 | 12.0 → 9.4 |
| South 106×94 at 664,510 | 13.9 → 9.7 | 12.3 → 6.5 |
| North 80×42 at 490,202 | 11.7 → 9.0 | 9.9 → 17.6 |
| Hero 64×96 at 618,292 | 21.3 → 19.6 | 20.5 → 18.3 |

A fish crossed the north crop in the revised Chrome capture. That pair cannot isolate the floor. The other three approaches show reduced fine detail on both renderers. HUD-off draws remained 378 on Metal and 263 in Chrome. This comparison does not prove a frame-rate improvement.

## Reproduction

Use a disposable staging copy. Godot 4.7.2, Apple M1 Max and Chrome with ANGLE Metal were used. The native profile selects a private port. For web, run the field service with port 0, wait for its reported port, then pass that port to the benchmark in another terminal.

```sh
export FIELD_PROFILE=1 FIELD_PORT=19799
FIELD_BENCHMARK=1 PROFILE_OUT="$PWD/reef" bash scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --audio-driver Dummy
bash scripts/expedition.command build
out="$PWD/client/tmp/expedition-$FIELD_PORT"
"$out/field" -field -shared "$PWD/shared" -port 0 -report-port -save "$(mktemp -d)/qa.json" -web "$out/web"
```

The verified run used `node client/e2e/expedition-benchmark.mjs 64223` and completed all four windows without errors. An earlier attempt to launch on a fixed port was discarded when that port proved occupied. The graphics profile suite and all nine terrain checks passed in the staged Godot project.
