# Preloading the first combat effects in WebGL

The first Ninth Lock replay had an 817 ms gap between animation frames near the first support effect. Waiting for the five WebGL link-status queries for that shader took 680 ms in total. A separate baseline with the offensive impact art saw a 749 ms gap at the first offensive hit. Those were individual observations. Driver caching and other activity can change the magnitude considerably.

[Godot’s Compatibility renderer guidance](https://docs.godotengine.org/en/stable/tutorials/performance/pipeline_compilations.html) recommends putting the shaders in view for a frame during loading. A 16 × 16 private viewport draws the selection ring, trail, danger zone and two impact programs once with local light and the valley environment. The first prototype without a lamp missed the local-light variant. The stage frees itself after drawing and has no gameplay actors, sounds or HUD. The web client retains the shader resources used for gameplay. Forward+ and Android skip this path.

## Matched boss replays

The two temporary exports differ only in the call to warm_combat in expedition.gd. Both use the same 8cc44049 staging with the 82187de0 impact files and the same compression. Chrome on Mac M1 Max, 1280 × 720, fresh local browser profile and save per replay, same machine and driver cache. Each run takes over Mira, returns to Alden, switches to Rook, then restores Alden and defeats the boss.

Arrival is elapsed browser time until the test sees the loading overlay removed. Checks and waits cover only the five identified effects after arrival. The last column covers all browser animation frame intervals after arrival, including screenshot activity. All times are in ms.

| Preload | Local run | Arrival | Link checks in combat | Link wait | Worst interval |
| --- | --- | ---: | ---: | ---: | ---: |
| Off | party-battle-QvNiXe | 7814 | 20 | 100.6 | 135 |
| On | party-battle-sGcGh0 | 7703 | 0 | 0 | 151 |
| On | party-battle-hcLPEX | 8214 | 0 | 0 | 132 |
| Off | party-battle-GhLRsj | 7796 | 20 | 107.8 | 133 |

All four runs passed the boss handoff assertions. Each identified five variants per effect, 25 checks total. Without preloading, the selected enemy was already visible at arrival. The other 20 checks happened during play. With preloading all 25 ran before arrival. Average arrival in this small sample increased by 154 ms. The longest intervals still overlapped. This moves identifiable first-use work out of combat. It does not eliminate all stutter.

Run the command below after a normal build-only export at the selected port. It creates a disposable save. No timings are collected in normal gameplay.

```sh
FIELD_SHADER_TIMING=1 node client/e2e/expedition-party-battle.mjs 19790
```

Inspect shaders.json next to events.json in the printed client/tmp directory. Check that each effect appears five times before comparing. The probe uses Compatibility shader uniform names that can change with renderer versions. It only times queries already made by the renderer. The instrumentation itself may affect performance. The two temporary builds used ports 19790 and 19791. The initial exploratory traces used a separate diagnostic script in client/tmp/race-1797108731091.

## Casting ribbons and enemy dissolve

After the initial five effects, the next touch-emulated trace showed a 1,165 ms gap at the boss defeat. WebGL made seven link-status checks on the dissolve program during that frame. The larger test now identifies those plus five for the casting ribbons. A one-frame directional light enables the shadow variant. Only the dissolve mesh casts shadows in the preload viewport.

Both runs below used the same staged 40ef8b16 build with the two additional effects and the expanded diagnostics. Run the command above with port 19795, adding `--touch` for portrait. Inspect shaders.json for 37 identified links before arrival, including seven release links. The new runs each had a single unclassified link after arrival. The shader probe covers these specific effects, not every material in the game.

| Chrome input | Local run | Arrival ms | Identified checks in combat | Worst interval ms |
| --- | --- | ---: | ---: | ---: |
| Touch emulation | party-battle-kaVXtg | 10510 | 0 | 42 |
| Keyboard | party-battle-xH2sub | 10362 | 0 | 32 |

Both runs passed the handoff and boss-target checks. [After the Steward falls](after-steward.webp), the two companions resume Normal and Mira’s heal is visible. These short runs do not establish a sustained frame rate. Startup took over ten seconds on both, including local transfer, initialization and the newly front-loaded shader work.
