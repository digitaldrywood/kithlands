# Between the Reeds

Kithlands uses original synthesized audio. Rebuild the regional beds with `uv run art/soundscapes.py` and the music, weather and effects with `uv run art/score.py`. Keep the Godot import files alongside the output. No sample library, network service or subscription is needed. The two additional movements and fifteen new mono effects together add 1,036,687 source bytes or 803,937 bytes of imported Godot resources before archive compression.

## Score

The three movements use D Aeolian, 96 BPM and a shared 24-bar harmony. Each runs for 60 seconds at 24 kHz. Wet tails wrap across the loop boundary. Godot plays all five parts on a single synchronized clock.

* **Between the Reeds** opens in the valley with plucked strings, bowed accompaniment and a reed melody.
* **Saltglass** opens along the reef, in the frost and fen and in temperate regions at twilight. Hammered bowls answer synthesized vowel tones across the stereo field.
* **Basalt** opens in the caldera, quarry and underground regions. Stopped brass and a bowed melody answer the 3+3+2 work rhythm.

Exploration cycles through all three movements. The biome and weather choose their order. Equal-power crossfades preserve the chord progression through a change of region. **Pursuit** adds drum and pizzicato patterns in battle. **Crown** adds low drums and horns when an engaged boss is near or selected. A 1.5-second hold and smooth gain changes protect against rapid target switching. The menu, dialogue and save overlay lower music by 4.5 dB. The harmonic cycle remains audible after repeated play.

## World and controls

Terrain and weather beds fade independently. The nine starting regions have distinct accents, from the falcon call on Kest's cliffs to bubbles in Fenn's reef. Settlement sounds follow the nearest inhabited site. Open-air wildlife gives way to hearth accents indoors, where the weather drops by 14 dB and the outdoor bed by 8 dB. Region interiors report shelter through `region.indoors()`.

The 3D listener follows the leader and camera azimuth, independent of camera height and zoom. Wildlife, smithing, passing carts, alternating footfalls, gathering, creature cries and combat impacts use positional voices. The bridge and interior floors sound like timber, the frost like snow and the reef like water. Teleports reset the step counter. Class cues distinguish ranged shots, ice, heavy impacts, vines, spellwork and other abilities. Go events confirm successful trading, crafting, gathering and equipment changes. Button taps and page turns stay centered. Per-sound cooldowns and a twelve-voice cap bound busy fights. The master limiter has a −1.2 dB ceiling.

Settings control Master, Music, Ambience and Effects. V toggles Master while the audio clock continues. A browser may need a user gesture to start sound.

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
