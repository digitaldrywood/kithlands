# Healing and guard impacts

A short emerald spiral follows the recipient of a heal. Six blue facets with gold edges close around a guarding hero. Both cues signal the moment of impact. The shield graphic fades after 0.94 seconds even if the guard remains active. A full heal lasts 0.84 seconds and passive recovery has a smaller 0.52-second cue. Reduced motion fixes the shape in place, removes the floating sparks and retains a fade.

These are client effects at the existing combat-text impact point. Cast timing, projectiles, enemy warnings, targeting, health and guard duration still follow the original rules.

![Guarded Alden receives a heal as the attack telegraphs remain visible](mend-sequence.webp)

Native close-ups show approximately 0.16, 0.46, 0.64 and 0.83 seconds after impact. The green +19 stays above the affected hero. The camera and animation continue moving throughout the effect.

## Field checks

Two fresh temporary copies of the same level-ten Alden, Rook and Fenn party entered Stormbreak with Alden at 55/89 HP. Alden guarded and Fenn automatically healed him to 74/89. A later manual attempt to use the healing skill while it was recharging did not generate an extra effect. The Chrome run handed control to Fenn later in the fight. Both runs used the real preview server and HUD at 1280 × 720.

| Renderer | Guard | Heal |
| --- | --- | --- |
| Godot 4.7.2 Forward+ on Metal, M1 Max, port 19775 | [Mac guard](mac-guard.webp) | [Mac mend](mac-mend.webp) |
| Chrome WebGL, port 19774 | [Browser guard](web-guard.webp) | [Browser mend](web-mend.webp) |

Captures are from separate real-time battles and are not frame-synchronized. Lighting and camera distance differ slightly. No shader errors occurred in either final run. The native probe exited with a server request still in flight, which logged one broken pipe at shutdown.

## Regression checks

Run from the repository root with a Godot project that has imported the game assets.

```sh
godot --headless --path godot --script "$PWD/scripts/field_bloom_test.gd"
godot --headless --path godot --script "$PWD/scripts/combat_text_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_support_test.gd"
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

The three Godot checks passed in the isolated Mac stage with its adjacent copy of the shared roster. They covered recipient movement, repeated hits, passive recovery, hostile drain exclusion, expiry, reduced motion, number placement and 18 support builds. The effect reuses a 318-triangle mesh and keeps at most two effect instances per recipient. The client passed 880 tests and built with the existing Vite bundle-size warning.
