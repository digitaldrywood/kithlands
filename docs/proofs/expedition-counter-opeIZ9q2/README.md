# Comparing two counters

Open Black Flood drill.command from a browser package. Use Wildfire on the opening Borrowed breath, then Daze. Open Drill or press F8. Retry and use Daze immediately. Compare the two readings for the same enemy warning.

[Keyboard first attempt](desktop-retry.webp) and [retry](desktop-comparison.webp) show Daze 1.1 seconds into Borrowed breath and then within the first tenth. [Touch first attempt](touch-retry.webp) and [retry](touch-comparison.webp) show 1.2 seconds and 0.1 seconds. Elapsed time counts completed tenths of the simulated attack. Remaining time rounds up like the HUD. Neither measures wall time or confirms success.

Ran scripts/expedition_browser.sh 21048 on the build-only export, then node client/e2e/expedition-flood.mjs with the package path, once with keyboard and once with --touch. Inspected both attempts in headless Chrome. Both trials observed actual interrupt events, uninterrupted allied damage, restored health on retry and an unchanged drill save. The separate headless scripts/expedition_clock.sh test verified pause and resume, the warning name, input timing and shield coverage. No native window or physical tablet was used.
