# How much do player decisions matter against Vesper?

On Normal, both scripted players completed hundreds of encounters without
a knockdown. Leaving special abilities to companions alone exposed a
specific failure. On seed 7331, Alden fell at the Belfry in encounter 28.
The remaining two heroes wiped in encounter 37 against Vesper.

## Replay the same save

The rematch test loads a second copy of the Amber Court checkpoint
through the Go save reader. Both copies start with the same HP, positions
and clock. One uses the regular player rotation and the other leaves
specials to companions. Repeat with the save made after the wipe at camp.

| Starting point | HP by slot | Player uses specials | Only companions use specials |
| --- | --- | --- | --- |
| Amber Court | 0 / 67 / 70 | Win | Wipe |
| Camp after recovery | 77 / 67 / 70 | Win | Win |

Each row compares two runs from one save. The rows have different travel,
cooldowns and party health. The camp result alone cannot tell us which
change mattered. The two runs of the test produced the same results.
The regular campaign still fails on a wipe against Vesper. Only the
explicit rematch test expects that defeat and checks recovery.

## Whole journeys

[Selected runtime logs](runs.txt) from local directory
`client/tmp/shelves-OGXRl91V`. All runs started at creation. Each
completed journey recorded 20 saves and cold reloads. These routes
end at the third contracts. No position, gear or XP grants.

| Seed | Player | Encounters | Combat seconds | Lowest HP | Downs |
| --- | --- | ---: | ---: | ---: | ---: |
| 9107 | Regular | 326 | 1795.8 | 52% | 0 |
| 9107 | Slower | 331 | 1951.2 | 40% | 0 |
| 9107 | Basic attacks | 335 | 3184.6 | 7% | 0 |
| 7331 | Regular | 330 | 1807.4 | 52% | 0 |
| 7331 | Slower | 320 | 1965.2 | 50% | 0 |
| 7331 | Basic attacks | 37, stopped at Vesper | — | 0% | 3 |

All companions use automatic switching. The regular driver makes
decisions every 0.9 s. The slower driver takes 1.5 s in three-slot
combat and skips eligible interrupts on odd action counts, 102 times
on seed 9107 and 105 on 7331. Those two changes are coupled.
The basic driver keeps the regular cadence and withholds player
specials in three-slot combat, even when a member falls. All three
retain normal travel and smaller-party behavior. Different arrival times
alter patrol contacts, so totals across journeys are descriptive.

All five completed runs had zero aftershocks. The results support
testing late guardian positioning and windups further before changing
damage or health. None of these tests change gameplay.

## Reproduce from server

```sh
go vet ./cmd/mill_preview
KITHLANDS_PILGRIMAGE=7331/vesper-retry go test ./cmd/mill_preview -run '^Test(Pilgrimage|PilgrimageProfilePacing|VeteranWipeMetrics)$' -count=2 -v -timeout=5m
for mode in 9107/profiles 9107/profiles-relaxed 9107/profiles-only 7331/profiles 7331/profiles-relaxed; do
  KITHLANDS_PILGRIMAGE=$mode go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=35m
done
# Negative control. Expect a failed journey with "Vesper survived".
KITHLANDS_PILGRIMAGE=7331/profiles-only go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=35m
```
