# Expedition production ledger

[Full requirements and delivery checklist](EXPEDITION_GOAL.md) · [Play guide](EXPEDITION.md) · [Art workflow](EXPEDITION_ART.md) · [Mac distribution](EXPEDITION_SIGNING.md)

Work continues on `codex/old-mill-3d`. The old release ledger covers the previous build. All proof files below are local to this checkout under `client/tmp/`. Use a new prefix and disposable save for every run.

## December 12 · first benchmark pass

- [x] Record both starter scenes at 1280×720 on Metal and Chrome, including a fixed camera with the HUD toggled. The instrumented renderer uses a synthetic party snapshot for reproducible placement. Ignore its camp objective and use the live tour for story and combat acceptance.
- [x] Replace orange fish with articulated striped Pennantfish and add moving luminous ribbon kelp. Break up regular bands of sand with light pools, exposed shelf and crossed caustics. Reduce visual clutter on playable paths.
- [x] Separate molten and cold crust, illuminate shoreline geometry, add motion-sensitive heat shimmer and isolate basalt seams from sand ripples. The first pass wrongly modulated heat with dune stripes.
- [x] Add three saved graphics profiles and keep window resolution, reduced motion and shadow controls independent. Check the settings page in a real browser game.
- [x] Orbit by middle drag or brackets and rotate the minimap and movement with the camera. Verify the inverse projection, reset with Home, and check both journeys from character creation.
- [ ] Recheck instructor and puzzle labels in photo mode and confirm close-up fill lighting. Check all nine regions at landscape and portrait distances.
- [ ] Check combat in both benchmarks, atmospheric depth, silhouettes, landmark legibility and movement before broader material rollout. Inspect hero and creature models from close angles. Continue improving homes, plants, settlements and distant scenery.
- [ ] Complete the remaining requirements in sections 1–16. Equipment geometry, crafting progression, AI, onboarding, dungeons, audio listening, tablet controls, sustained frame times, save migration, Android testing and production packaging remain open for acceptance.

### Reproducible runs

Use the same revision of the profiling harness in both builds. Wait for one foreground measurement to finish before opening the other. A covered Mac window can suspend rendering. The native cap is 60 FPS. The web log reports browser callback intervals, which can exceed the physical display refresh rate. These short stationary samples do not establish sustained combat performance.

```sh
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19540 PROFILE_OUT="$PWD/client/tmp/metal-$(date +%s)" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=19543 ./scripts/expedition.command web
# Visit http://127.0.0.1:19543/?benchmark=1 with a fresh Chrome profile
FIELD_PORT=19540 FIELD_ORBIT=1 FIELD_FOUNDER=1 FIELD_ORIGINS=fenn,rook FIELD_SHORT=1 FIELD_PROOF="$PWD/client/tmp/orbit-$(date +%s)" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
```

| Local prefix | Evidence |
|---|---|
| initial-1797090490761-mac | Baseline, separate run after first capture stalled under Chrome |
| before-1797090427896-chrome | Browser baseline |
| depth-1797090552576 | Rejected excessive seabed contrast and striped fissures |
| refine-1797090699626-mac | Fenn 57.4 FPS, Rook 58.1 FPS. Both median frame times 16.7 ms, 95th percentile about 25 ms |
| polish-1797090838462-chrome | Fenn 10.1 ms and Rook 9.9 ms at the 95th percentile. First rendered frame 8.18 seconds |
| orbit-1797090893594 | New founder, both regional arrivals, close view, map and camera reset |
| shore-1797091009951 | Actual browser Fenn creation, orbit, walking and F9. Found a lingering Train label when hiding the HUD |

For benchmark PNGs append `-fenn.png`, `-fenn-clean.png`, `-rook.png` or `-rook-clean.png`. Terrain validation examined 287,784 positions, 31,660 paving faces and 22 bridge openings. Fenn's swim test covered four builds and three slopes.

### Engineering references

The [published Slopwater demo](https://games.tslop.org/slopwater/) uses Three.js r180, specialized seafloor materials, depth haze, light shafts and bloom. Kithlands uses original Godot shaders. The direct inspiration is how scattered light and sand highlight shape, with a separate dark rock response. No demo assets or source code are included.

Use [Godot instancing guidance](https://docs.godotengine.org/en/stable/tutorials/performance/optimizing_3d_performance.html) for schools grouped by room, [renderer capabilities](https://docs.godotengine.org/en/stable/tutorials/rendering/renderers.html) for the Forward+ and WebGL split and [texture import guidance](https://docs.godotengine.org/en/stable/tutorials/assets_pipeline/importing_images.html) for compression trials. The web export currently compresses opaque detail images and preserves packed data maps. Measure Basis Universal quality, transfer size and startup time before applying it to normal or mask channels.
