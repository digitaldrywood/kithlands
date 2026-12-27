# Between the Reeds

Kithlands uses original synthesized audio. Rebuild the regional beds with `uv run art/soundscapes.py` and the music, weather and effects with `uv run art/score.py`. Keep the Godot import files alongside the output. No sample library, network service or subscription is needed. The two additional movements and fifteen new mono effects together add 1,036,687 source bytes or 803,937 bytes of imported Godot resources before archive compression.

## Writing for a voice

Before recording a quest, read the offer, the reminder and the return aloud in order. Then read the return alone, as a player who came back a week later might hear it. Give the speaker something to do while they talk. Tess can be threading a needle while she tells you what the ferryman said about his leaking awning. Let her answer his excuse when the player brings the patch.

Keep instructions players need in the objective and journal. The speaker can explain why a choice matters. [Kit and Elin in the game](proofs/expedition-dialogue-7LN9PqNc/offers.webp) show how the request reads alongside the exact targets and rewards. Check the parchment with the longest list of offers, the reward choices and any optional evidence. Read the alternate branch without the clue and make sure the speaker only knows what happened in that branch.

Start with the speaker’s work, family and place. Evre, a Cinderkin glassworker, knows the kiln has gone quiet because she can hear her glass cooling. Inne learned a diving call from her grandmother. A second Tideglass diver might have learned the same call from a deckhand. Give them different memories and rhythms. Avoid spelling an accent into every line.

For a new region, write one exchange between two residents about the same event before casting them. Cover the names and check whether their concerns and choice of words tell you who is speaking. Revise any line that sounds like a list when spoken. Keep a pause where someone genuinely needs a moment to answer. Audition only after checking the lines against the quest state.

[Blizzard’s account of revising Stay a While](https://news.blizzard.com/en-us/article/23896793/stay-a-while-a-look-inside-the-quest) describes how the team moved from a monologue to a conversation. [Josh Sawyer’s dialogue principles](https://forums.obsidian.net/blogs/entry/128-high-level-writing-principles/) explain how to keep an NPC grounded in the world while giving the player useful choices.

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

The 3D listener follows the leader and camera azimuth, independent of camera height and zoom. Wildlife, smithing, passing carts, alternating footfalls, gathering, creature cries and combat impacts use positional voices. The bridge and interior floors sound like timber, the frost like snow and the reef like water. The leader's boot sounds at the supporting ankle as it plants. Fenn makes a water sound on each moving half sweep, even above a deck. Teleports and idle tail motion produce no step. See [turn and contact checks](proofs/expedition-turn-GiQJiIiw/README.md). Class cues distinguish ranged shots, ice, heavy impacts, vines, spellwork and other abilities. Go events confirm successful trading, crafting, gathering and equipment changes. Button taps and page turns stay centered. Per-sound cooldowns and a twelve-voice cap bound busy fights. The master limiter has a −1.2 dB ceiling.

F9 opens four volume sliders. Drag or tap a track to set its level from 0 to 100 percent. Select Master, Music, Ambience or Effects to silence that channel or restore its previous level. Changes fade over 90 ms. Save & return stores the mix for all nine adventures on this server. V toggles Master while the audio clock continues. A browser may need a user gesture to start sound.

See the [Section 12 audit](EXPEDITION_AUDIO_AUDIT.md) for recent weather, trade and navigation changes and the isolated mixer test.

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

## Web music delivery

With world packs enabled, the opening movement ships in the base pack.
The other seven Ogg files share a content-addressed ZIP. The first
field snapshot starts the opening loop and requests the remaining parts.
A failed fetch leaves movement and the opening loop running. Retries back
off from three seconds to one minute. Only a matching SHA-256 permits
decoding through [ZIPReader](https://docs.godotengine.org/en/stable/classes/class_zipreader.html)
and [AudioStreamOggVorbis](https://docs.godotengine.org/en/stable/classes/class_audiostreamoggvorbis.html).
Packed web builds keep the opening loop running and register one [browser audio sample](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_web.html) per frame. Each layer joins at the current position. The browser continues playback while Godot waits for the next frame. Mac and unpacked web builds use bundled imports.

When changing PARTS in field_score.gd, update the exclude_filter in
scripts/expedition.command for the seven deferred tracks. On a fresh
browser profile, block the first request to the score hash in
world_index.json. Confirm field controls still work, audio returns on
retry, and a reload uses the local score with no second transfer.

Chrome test on 12 December 2026 measured −27.2 dBFS after a simulated
503, −31.1 in the field and −30.0 after reloading. The Web Audio analyser
measured the combined output. No music request occurred in the creator.
Both field loads reported eight ready layers. The seven-track ZIP was
2,470,190 bytes. The compressed base PCK fell from 33,503,661 to 31,222,586
bytes between the landmark and concerto builds. Other changes between
builds include the expanded civilian rig. The total transfer includes
the score when entering the field.

### Warning sounds

Run `uv run art/field_foley.py` to rebuild the twelve original equipment, movement and environmental effects, including the new creature warnings. A reef mantis snaps its shell twice as it marks the ground. Listen for escaping air before its rush. A kiln newt hisses at the start of the warning and crackles as it switches to a second burst around itself. Both creatures use the Effects bus and pan relative to the current leader. Moving out of the warning avoids damage without canceling the audible cue.

The mixer tracks each creature’s previous cast so continuing snapshots stay silent. Silence or an interruption clears that cue. A first observation already inside a second attack can play the initial warning instead. The danger ring, party alert and cast timer remain authoritative for timing. Verify with `godot --headless --path godot --script "$PWD/scripts/field_audio_test.gd"`.
