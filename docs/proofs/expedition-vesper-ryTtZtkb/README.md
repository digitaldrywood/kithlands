# Vesper combat pacing on Android · December 12

**No demonstrated improvement in long frames.** The candidate was
discarded. Across two trials per setting, the candidate's average changed
less than the variation between repeats. Lower resolution helped average
throughput in one run but left the pooled p95 nearly unchanged.

| Build and settings | Intervals | Mean fps | Median ms | p95 ms | Worst ms | Time in >100 ms frames |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Original A · 85%, sun shadows | 376 | 17.10 | 64.45 | 133.92 | 152.19 | 37.8% |
| Original B · 85%, no sun shadows | 420 | 18.57 | 34.42 | 133.36 | 185.19 | 39.4% |
| Original C · 70%, no sun shadows | 439 | 20.00 | 32.37 | 133.91 | 171.57 | 36.1% |
| Candidate A · 85%, sun shadows | 402 | 17.75 | 36.53 | 133.45 | 266.47 | 38.6% |

Warm launch to engagement took 11.21 and 11.47 seconds on original A,
11.31 and 12.07 on candidate A. The first three sampled seconds including
Briar circle delivered 11.80 vs 10.65 fps with 149.04 vs 149.31 ms p95.
GLThread used about 96% of a guest core in both builds. Profile the main
render thread and draw submission next. This cannot isolate GPU time,
driver translation, host scheduling or physical tablet performance.

[Inspected combat comparisons](vesper-ryTtZtkb.webp) show the target badge,
party, flame pillars, red danger area and countdown. Lower panels come from
a separate candidate inspection outside all measured trials. Across 158
saved-state checks in eight timed runs Vesper remained targeted. Every
window went from 1,346 to 1,122 boss HP and one to five hits. Party HP
went from 63/55/58 to 29/35/24. The leader moved from x 343 to 344.3–345.0
before sampling and held position while fighting.

The published debug APK `mr2HtKXM` had SHA-256
`40ba2e482c2707a72b972a9e190683d08997d51338f0352adc0a30ac39eee05a`.
The discarded candidate `cwnHRm1s` had
`778584a0e12e9fba47b25fd6313cdf7ef2631787c8a3afe963f27c6cc7d3e9d6`.
The proposed countdown and shader changes were retained locally in
`client/tmp/combatperf-2QQSR3R9/candidate.patch` against `d7b6d6c3`.
Five compiled scripts differed between packages, including unrelated
display changes. These measurements compare whole builds.

## Repeat

Both ARM64 APKs passed v3 verification, 16 KiB alignment and installed
base.apk SHA-256 comparison. One fresh API 36 AVD ran both in order,
with a private ADB daemon restricted to its serial, three vCPUs, 3 GiB
RAM, 1280 × 800, density 160, GuestAngle, host GPU, no audio and no
snapshot. Godot 4.7.2 used GLES 3.1 Compatibility on an M1 Max.

1. Build the Go field server once. Generate `TestPartyFixture` once with
   `KITHLANDS_PARTY_FIXTURE` pointing to a new scratch path. In each
   disposable copy place the three members at x 343, z −44 in Heartwood
   Den. Keep Alden leading, wedge, standard party plans, unchanged Vesper
   at x 352, z −44, 1,422 HP. No boosted enemy or modified combat data.
   Seed for this series was 2606876602546881.
2. Set `qa.json.preferences.json` beside each copy of `qa.json`. Use
   `graphics=0`, `resolution=1` (85%) or 2 (70%), `shadows=0` (on) or 1
   (off). Force-stop only the disposable QA app, start the field server
   with `-field -create -port 0 -report-port`, that save and shared data.
   Check PID ownership of the loopback listener. Reverse guest port
   18772 to the new port. Launch `org.kithlands.fieldqa`. Discard a warm-up
   per package. Repeat original settings in order A, B, C, C, B, A,
   then uninstall the debug client only on this AVD and run candidate A twice.
3. Poll the fixture every 150 ms until Vesper is targeted and damaged.
   Tap the plaque (603,57), wait for HP ≤ 1,379 and capture the opening.
   Launch to engagement uses host time from the launch request to this
   check. It includes approach and network time. After 550 ms take the
   first thread snapshot. Keep screenshots out of the timed window.
4. Collect the second column of `dumpsys SurfaceFlinger --latency` for
   the game SurfaceView BLAST layer every ~0.6 s for at least 10.8 s
   of host time. Discard zero and pending timestamps, verify overlap
   and append only later presentations. Read guest uptime, process CPU
   ticks and the disposable save alongside each poll. Finish with another
   thread snapshot and screenshot. PSS is from `dumpsys meminfo`.
   CPU and GLThread estimates use user plus system ticks at 100 Hz,
   relative to guest elapsed time. Thread reads bracket the loop, so
   their sampling bounds differ slightly from those of the process.

Run `python3 report.py` here to pool the adjacent presentation intervals
in [timings.json](timings.json). The slow column measures the percentage
of presentation time spent in intervals over 100 ms. Each sample lists
elapsed guest seconds, CPU ticks since start, Vesper HP, hits, three
party HP values, leader x and z, and last persisted cast. These saved
states can lag the visual frame. The opening window includes all full
intervals within the first three guest seconds, covering the first
Briar circle. It does not identify the exact shader compile cost.
