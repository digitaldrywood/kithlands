# Fighting two enemies with Avoid aggro

Alden leads. Rook's Boss profile favors wounded enemies and caps threat at 90%. Scrip has just 124 of 1,944 HP, but Alden has only established threat on the Ink moth. Both are in range and in combat. The browser starts from a disposable copy of the Iron Steward encounter with Scrip's threat cleared. Rook has no automatic specials enabled, so only his ordinary ranged attack is being measured.

| Step | Rook's hit | Desktop Chrome | Portrait touch emulation |
| --- | --- | --- | --- |
| Alden holds the moth | 28 on the moth, leaving it at 169 | [Moth](desktop-secured.webp) | [Moth](touch-secured.webp) |
| The player cycles focus to Scrip and Alden hits him for 17 | 28 on Scrip, leaving him at 79 | [Steward](desktop-claimed.webp) | [Steward](touch-claimed.webp) |

The [previous server](previous.json) produced no Rook spark while Alden led through the opening. The browser waited for that hit before switching targets, so this comparison covers the opening only. In the [desktop](desktop.json) and [touch](touch.json) replays, actor 0 is Alden and actor 1 is Rook. Both stayed in their starting roles. The events establish the hit order. The pictures show the selected enemy and remaining health.

## Repeat the checks

From the repository root, substitute a built field port for 20212.

```sh
node client/e2e/expedition-party-battle.mjs 20212 --split-threat
node client/e2e/expedition-party-battle.mjs 20212 --split-threat --touch
node client/e2e/expedition-party-battle.mjs 20212
node client/e2e/expedition-party-battle.mjs 20212 --channel
cd server
go test ./cmd/mill_preview -run 'TestBasicRangeDoesNotLimitSkill|TestCompanionSafeBasic' -count=1 -v
```

The [server checks](basic.txt) include an unclaimed enemy, an enemy over the threat cap, neither enemy safe, focus, support only, healer triage, reserve mana, caster priority and the boundary of each role's basic attack. The two additional browser runs exercised direct control, automatic profile switching and a paid spell during a handoff. Physical touch devices remain unverified.
