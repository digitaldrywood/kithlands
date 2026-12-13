# Who is casting Wildfire?

![Party frames before the fix, after the fix, and after changing leaders](party.jpg)

Alden orders Wildfire. The original frame on the left only shows Rook's
mana. The middle shows the new progress bar on Rook. On the right Mira
leads and Rook is still casting. The character animation follows the
server's caster ID. Gathering and leader interactions retain their old
animations.

[Full screen](ordered.jpg) · [Desktop comparison](handoff.jpg) ·
[Touch cast and handoff](touch-cast.jpg) · [Touch control cycle](touch.jpg) ·
[Mac smoke tour](native.jpg) · [Step events](handoff.txt)

The old code special-cased Mend. A ready basic attack during a manually
ordered Spark took the target from 900 HP to 882 and the caster from 82
mana to 78.4 during the first 100 ms. Movement applied the slowdown to
the leader. In a follow test the leader traveled 0.22 m and the companion
casting Spark traveled 0.565 m.

A paid channel now occupies its owner whether the action came from the
player or a profile. The caster can travel at most 0.22 m in 100 ms,
including during evasion and while moving to a post. An unrelated leader
walks 0.46 m in that time on open ground. A ready basic can resume on
completion. The tests also check an independent attack during Mend and
taking over an automatic caster.

## Why were there no aftershocks?

A qualifying guardian strike must catch at least two party members to
start an aftershock. Boss profiles have **Dodge blasts** enabled. Both
companions start inside the warning with the leader and can step outside
before impact. The test mode `profiles-hold` changes only that flag in the
Boss profile, using the same order tick as enabling Auto. No enemy health,
damage, cooldowns or evasion settings were changed in the game.

| Seed | Dodge blasts | Encounters | Lowest HP | Downs | Wipes | Aftershocks | Hits from echoes |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 9107 | On | 317 | 52% | 0 | 0 | 0 | 0 |
| 9107 | Off | 317 | 23% | 0 | 0 | 55 | 90 |
| 7331 | On | 327 | 53% | 0 | 0 | 0 | 0 |
| 7331 | Off | 330 | 0% | 3 | 1 | 31 | 42 |

On seed 7331 with evasion off, Rook fell during encounter 250 against
the Nameless Pilot. The party wiped 1.4 seconds later, recovered and
finished all third contracts. Timing changes can affect patrols, so the
two runs do not contain exactly the same fights.

[Campaign results](campaigns.txt) include the older builds and manual
controls. [Casting trace](trace.txt) covers the four Auto runs in the
table. A temporary Go test overlay logged three existing transitions in
field_combat.go. BEGIN records the enemy ID, initial party bit mask,
phase and level after a resonant primary mark. LAND records the enemy ID,
number caught, dodge and block masks, and whether this was an echo after
processing the impact. CANCEL records ID, HP and mask when a phased
enemy ends a pending cast early. It includes unrelated casts. Pair by
enemy ID starting at BEGIN and exclude echoes from primary totals.

With evasion on, seed 9107 had 142 primary warnings. 81 ended early
while alive, five ended on death and 56 resolved. For 7331 the equivalent
counts were 143, 81, five and 57. Every resolved primary in those two runs
hit one hero and missed both companions. With evasion off, 55 of 55 and
31 of 54 resolved primaries caught at least two. The narrow
TestBossProfileAftershock also compares movement against an identical
initial warning. The long runs establish the behavior of this party and
route. Human difficulty and other compositions remain open.

## Saving after defeat

The first full Go run failed in TestFieldConfluenceResumeEveryStation.
With starter equipment and no automatic specials the party wiped at
the Archivist after 428.9 simulated seconds. The [paired replay](rescue.txt)
keeps that defeat. It writes a new save at camp, loads it, returns
control to Alden, switches both companions to Auto and walks back in
through the normal order flow. The second route enables Auto from the
start and verifies those orders at each station. Both must finish all
five checkpoints, earn exactly one reefglass and reject another reward.
No enemy stats or equipment changed to make the test pass.

## Reproduce

Run from the repository root. The overlay was only used for the extra
trace. The campaign commands below report actual aftershocks, hits and
casualties on the stock build. The legacy balance simulator is a separate
check for the older game.

```sh
GOFLAGS=-timeout=30m make test
make balance-sim
(cd server && go test ./cmd/mill_preview -run '^TestFieldConfluenceResumeEveryStation$' -count=1 -v)
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -count=1 -run '^Test(BossProfileAftershock|SparkChannelOwnership|ChannelMovementOwnership|ProfilePaidHandoff|VeteranWipeMetrics)$')
(cd server && KITHLANDS_PILGRIMAGE=9107/profiles,9107/profiles-hold,7331/profiles,7331/profiles-hold,9107/manual,7331/vesper-retry go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=35m)
(cd client && ./node_modules/.bin/prettier --check e2e/expedition-party-battle.mjs && npm test && npm run build)
FIELD_PORT=20007 scripts/expedition.command build
godot --headless --path client/tmp/expedition-20007/game --script "$PWD/scripts/field_cast_impact_test.gd"
godot --headless --path client/tmp/expedition-20007/game --script "$PWD/scripts/field_motion_test.gd"
node client/e2e/expedition-party-battle.mjs 20007 --channel
node client/e2e/expedition-party-battle.mjs 20007 --touch --channel
node client/e2e/expedition-party-battle.mjs 20007 --touch
bash scripts/expedition_browser.sh 20007
FIELD_PORT=20008 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20008/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-20008/Kithlands.app/Contents/MacOS/Kithlands
```

Local evidence under client/tmp includes guardian-gdhV6vq2 and
party-battle-G91nhl (before), party-battle-aIJ84e (desktop),
party-battle-R6kJtR (touch) and party-battle-DNhwAg (control cycle).
The touch run uses Chrome emulation. The ad hoc Mac app tour checks
startup and navigation. Combat screenshots are from the web export.

## Final verification

After the initial make target exposed the checkpoint failure, the full
Go test list ran in parallel. In server, the command
`go test ./cmd/mill_preview -list '^(Test|Example|Fuzz)'` identified
404 top-level entries. Six processes ran disjoint groups using every
sixth name, each with `go test ./cmd/mill_preview -run '^(names)$' -timeout=30m -count=1 -json`
and the exact names joined with |. Checked each result against its group.
393 passed and 11 optional tests skipped. The campaign comparisons ran
separately with KITHLANDS_PILGRIMAGE. All remaining packages passed via
`go list ./... | grep -v '/cmd/mill_preview$' | xargs go test -timeout=30m`.
The client passed 880 tests, built successfully and passed the battle
script formatting check. Both headless Godot checks passed.
