# One counter opportunity per warning

The Archivist test reuses 27 party lineups on each of two seeds. Each fight starts from the same saved encounter for that party and seed. The 648 scripted runs do not measure human reaction times.

[Control runs](control.csv) compare four tactics across 54 encounters. Basic attacks with Auto won 18 with 110 knockdowns. Disabling the healing penalty for that same tactic (previous) gave 40 wins and 42 knockdowns. Active skills without manual counters (open) won 53 with five knockdowns. Active skills with counters (regular) won all 54 without a knockdown.

[Single attempts](single.csv) sample the action bar once per warning at each delay. A missing counter at that instant counts as no_hint. The script waits for the next warning instead of trying again. Negative delay disables manual counters. During_cast counts orders issued while a party member was casting. Damage records guardian damage and low_pct records the lowest health percentage.

At 0, 300, 700, 1100, 1500 and 1900 ms, all 324 fights ended in victory without knockdowns. The script used 1,395 counters, 106 while a cast was in progress. At 2300 ms the openings had closed. Results matched the no-counter group. These trials leave little incentive for a skilled party to react beyond avoiding damage. No live difficulty values changed.

The basic attack driver now closes on stationary ranged targets and fails a replay if the tank never lands a basic attack. The separate profiles-archivist route uses active skills until the Confluence approach so unrelated early defeats cannot prevent the comparison. Use profiles-only to test a passive journey from the start.

Run from server/cmd/mill_preview.

```sh
KITHLANDS_WARNING_DELAYS=single KITHLANDS_PILGRIMAGE=2048/profiles-trios,9107/profiles-trios go test . -count=1 -timeout=25m -run '^Test(Pilgrimage|WarningClock|WarningExpired|SingleWarningPress|CounterDuringChannel)$' -v -parallel=4
KITHLANDS_PILGRIMAGE=2048/profiles-archivist,9107/profiles-archivist go test . -count=1 -timeout=25m -run '^TestPilgrimage$' -v
```

The [desktop drill](timing.webp) and [portrait drill](portrait.webp) show a different encounter, the Nameless Pilot. The F8 menu records the remaining warning time at input. It does not measure elapsed reaction time or network delay.
