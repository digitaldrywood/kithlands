# Learning party control in camp

Start with companions on presets. The [camp lesson](gC9Nd0-start.webp) occupies the journal hint area for up to 14 seconds of visible, eligible play per HUD session. Tapping it opens the [leader’s orders](gC9Nd0-orders.webp) without changing any setting. Opening Orders or handing off control dismisses the lesson. It can appear on a later launch if everyone is still on presets. Folding the journal, hiding objectives, entering combat or leaving camp hides it. Solo journeys, active escort duties, existing tutorials and custom profiles take priority.

Choose **Auto for all** to let each companion switch between their own Normal and Boss profiles. Return to the field and tap the healer’s portrait. [Mira now leads](gC9Nd0-switch.webp), Alden and Rook show Auto, and the lesson is gone. [Landscape Orders](gC9Nd0-tabletlead.webp) explains which fights use Boss. The [keyboard version](pJocEw-orders.webp) shows the available function keys.

Chrome on macOS used the existing disposable TestPartyFixture save with touch emulation at 840×1020 and 1024×768 and mouse input at 1280×720. The checks included folding and reopening the journal, tapping the lesson, changing the party mode, switching to Mira and opening Settings. No account preferences changed. Physical tablet performance remains unverified. The separate [live encounter exercise](README.md) covers boss handoffs.

Run the visibility and dismissal test against a staged build, adjusting the port in the path to match the export.

```sh
godot --headless --path "$PWD/client/tmp/expedition-19621/game" --quit-after 10 --script "$PWD/scripts/party_lesson_test.gd"
```
