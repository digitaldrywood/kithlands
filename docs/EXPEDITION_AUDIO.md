# Between the Reeds

All audio is synthesized for Kithlands. No sample library, recording of another work, network audio API or subscription is needed. Rebuild the original regional beds with `uv run art/soundscapes.py`. Rebuild the score, weather and Foley with `uv run art/score.py`. Keep imports alongside the output. The six new stereo loops and 24 mono effects add 2,788,598 bytes before packing.

The score runs at 96 BPM in D Aeolian. Each part is exactly 24 bars (60 seconds at 24 kHz). The generator wraps overlapping notes and convolves a circular room response to preserve decays across the loop boundary. Godot uses a single synchronized stream. The melody and bowed strings remain audible through combat. A drum and pizzicato ostinato joins in combat. Low drums and horn chords swell when the party engages the Belfry Queen or Archivist. A 1.5 second hold and exponential gain changes protect against rapid target switching. There is one theme with three layers. Long play sessions will hear that theme recur.

Weather and terrain beds crossfade independently of the score. The nine starting regions have distinct accents, from the falcon call on Kest's cliffs to bubbles in Fenn's reef. Village bells and distant smithing play near inhabited sites. Footfalls follow the leader's distance. Moving the camera and teleporting do not cause a burst of steps. Go events confirm successful crafting, gathering and equipment actions before a cue plays. A short per-sound cooldown and twelve-voice cap bound busy encounters.

The settings panel controls Music, Ambience and Effects. V toggles Master. The audio clock continues while muted. In browsers a click or key gesture may be needed to start sound.

## Verification

Run from the checkout root.

```sh
godot --headless --path godot --import
godot --headless --path godot --script "$PWD/scripts/field_audio_test.gd"
uvx ruff check art/score.py
uvx --from gdtoolkit gdlint godot/{feedback,field_score,field_climate}.gd scripts/field_audio_test.gd
```

The headless test checks the bus layout, equal loop lengths, exploration, distant boss exclusion, targeted boss transition, release delay, effect routing, cooldown, mute and cleanup.

On an M1 Max with Godot 4.7.2 Metal, the live field scene at the mill workbench measured −27.7 dBFS RMS on Master, −28.2 on Music and −37.4 on Ambience. Opening the equipment page produced −39.0 dBFS RMS on Effects. Injecting combat and boss snapshots into the same running scene produced Music readings of −26.9 and −25.4. These are short sample windows from AudioEffectCapture before bus faders. They do not measure speaker output or long-term loudness.

On a separate Chrome profile with the WebGL export at 1280×720, an AnalyserNode immediately before the Web Audio destination measured −27.0 dBFS during equipment inspection, silence with V and −26.4 after unmuting. Local evidence is in `client/tmp/audio-1797042329135-mac.log` and `client/tmp/audio-1797042329135-grid-1797042377580.jpg`. The boss transition was a controlled test using a live scene, not a full boss playthrough.
