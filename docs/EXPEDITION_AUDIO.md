# Between the Reeds

Kithlands uses original synthesized audio. Rebuild the regional beds with `uv run art/soundscapes.py` and the music, weather and effects with `uv run art/score.py`. Keep the Godot import files alongside the output. No sample library, network service or subscription is needed. The two additional movements and fifteen new mono effects together add 1,036,687 source bytes or 803,937 bytes of imported Godot resources before archive compression.

## Score

The six movements use D Aeolian, 96 BPM and a shared 24-bar harmony. Each runs for 60 seconds at 24 kHz. Wet tails wrap across the loop boundary. Godot plays all eight parts on a single synchronized clock.

* **Between the Reeds** opens in the valley with plucked strings, bowed accompaniment and a reed melody.
* **Saltglass** opens along the reef and in the fen. Hammered bowls answer synthesized vowel tones across the stereo field.
* **Basalt** opens in the caldera, quarry and underground regions. Stopped brass and a bowed melody answer the 3+3+2 work rhythm.
* **Lamplighter’s Round** opens indoors with a swung duet for two fretted instruments.
* **Long Land** opens on the cliffs and in the frost. Horn calls carry over the bar line and receive a nearer string reply.
* **Watchfires** opens at twilight outdoors. Low vowel harmonies leave space for struck bowls and wildlife.

Exploration cycles through all six movements. The biome and weather choose their order. Equal-power crossfades preserve the chord progression through a change of region. **Pursuit** adds drum and pizzicato patterns in battle. **Crown** adds low drums and horns when a boss, multi-phase guardian or active elite in a rescue or contract attacks the party. A 1.5-second hold and smooth gain changes protect against rapid target switching. The menu, dialogue and save overlay lower music by 4.5 dB. The harmonic cycle remains audible after repeated play.

## World and controls

Terrain and weather beds fade independently. The nine starting regions have distinct accents, from the falcon call on Kest's cliffs to bubbles in Fenn's reef. Settlement sounds follow the nearest inhabited site. Open-air wildlife gives way to hearth accents indoors, where the weather drops by 14 dB and the outdoor bed by 8 dB. Region interiors report shelter through `region.indoors()`.

The 3D listener follows the leader and camera azimuth, independent of camera height and zoom. Wildlife, smithing, passing carts, alternating footfalls, gathering, creature cries and combat impacts use positional voices. The bridge and interior floors sound like timber, the frost like snow and the reef like water. Teleports reset the step counter. Class cues distinguish ranged shots, ice, heavy impacts, vines, spellwork and other abilities. Go events confirm successful trading, crafting, gathering and equipment changes. Button taps and page turns stay centered. Per-sound cooldowns and a twelve-voice cap bound busy fights. The master limiter has a −1.2 dB ceiling.

F9 opens four volume sliders. Drag or tap a track to set its level from 0 to 100 percent. Select Master, Music, Ambience or Effects to silence that channel or restore its previous level. Changes fade over 90 ms. Save & return stores the mix for all nine adventures on this server. V toggles Master while the audio clock continues. A browser may need a user gesture to start sound.

## Verification

Run from the checkout root.

```sh
godot --headless --path godot --import
godot --headless --path godot --script "$PWD/scripts/field_audio_test.gd"
uvx ruff check art/score.py
uvx --from gdtoolkit gdlint godot/{feedback,field_score,field_climate}.gd scripts/field_audio_test.gd
```

The isolated test checks routing, the limiter, equal loop lengths, region and night movement changes, combat, distant boss exclusion, boss engagement, release delay, positional voices, step materials, muted playback, cleanup, shelter and dialogue gain changes.

A live Metal run on an M1 Max with Godot 4.7.2 recorded two-channel RMS levels on Master of −28.8/−27.1 dBFS at camp. Playing a test cue to the left yielded Effects levels of −33.6/−38.4 dBFS. To the right they were −38.6/−33.8 dBFS. Controlled combat and boss snapshots in the same running world produced Master peaks of −12.5 and −10.4 dBFS. These are short windows measured with AudioEffectCapture before bus faders. The snapshots exercise transitions without requiring a full boss playthrough.

A separate live Chrome profile at 1280×720 measured −27.8 dBFS RMS in the field, silence with V and −28.0 after unmuting. An AnalyserNode measured the signal immediately before the Web Audio destination. These signal measurements do not estimate speaker loudness. Local QA used `client/tmp/remix-1797045546190-mac.log` and `client/tmp/remix-1797045546190-grid-1797045639677.jpg`.

The second set of three movements added 1,057,630 bytes to the compressed browser pack (37,825,086 to 38,882,716). Chrome at 1280×720 measured −27.4 dBFS in the field, silence on V and −26.7 on resume in `client/tmp/cantata-1797049295851/soundQA-1797049329420.log`. On a Mac, six consecutive changes of scene on the Music bus measured −29.6, −28.5, −26.4, −25.1, −28.8 and −27.9 dBFS respectively in score order. See `client/tmp/highlands-1797049093257/six-check.log`. Each window was about a third of a second, 2.9 seconds after changing location. These are samples of actual playback, not integrated loudness measurements.
