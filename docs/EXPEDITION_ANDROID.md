# Android playtesting on Apple silicon

The [short swipe fix](EXPEDITION_PROGRESS.md#december-26--short-swipes-during-a-delayed-response) passed in the API 36 emulator under a delayed server response. The [December 26 Godot 4.8 run](EXPEDITION_PROGRESS.md#december-26--aftershock-on-android-with-godot-48) installed and reached combat. Startup and combat stalled on the emulator. The older measurements below use different builds and scenes.

The [native settings comparison](EXPEDITION_PROGRESS.md#december-27--sun-shadows-on-android) on December 27 measured 10–12 FPS in Sol’s plaza on the emulator. The [cotton wick run](EXPEDITION_PROGRESS.md#december-27--a-cotton-wick-on-android) covers portrait pickup and rotating during a swipe.

## Measure the browser game on a tablet

Connect one USB-authorized Android tablet with Chrome. From the repository root, build a fresh browser export or skip the first command if that export already exists. Use the same build number in both commands. The runner starts its own server and temporary party. It does not install an APK or touch an existing character.

```sh
FIELD_PORT=26504 FIELD_SHADER_SEED=1 bash scripts/expedition.command build
node scripts/expedition_android_metrics.mjs 26504 15
```

Open the printed localhost address in tablet Chrome. The timer starts at the first game-ready signal. Move with the stick, change the party leader, fight, rotate the tablet and try a two-finger gesture. Switch apps while moving. On return check for unwanted movement, then steer again. Repeat the route and reload once before the timer ends. For a manual check, try interrupting a seated pose, approaching a workshop near a slope and tapping it in portrait. Record what you saw separately.

The terminal prints the location of metrics.jsonl. Compare ready times and transferred bytes across the two visits. A zero WASM transfer can mean Chrome already had the file cached. The frames samples measure visible animation callbacks and callbacks with WebGL draws. They cannot establish how many images reached the display. A gap between reporting windows counts in the later window. Switching away resets the gap measurement. Compare p95 gaps, late frames and Chrome memory early and late in the same route. Other Chrome tabs contribute to the memory totals. The end record flags missing samples. Verify visual comfort, workshop visibility, controls and successful combat in person. USB timing does not measure cellular download speed.

## Test the native client

The emulator or tablet runs the ARM64 Godot client. The Mac runs the Go host, stores the party and evaluates every command. The APK needs that host throughout play. Run the commands below from the repository root and keep the checkout unchanged until the session ends.

## Prerequisites

- Install [Godot 4.8 stable](https://godotengine.org/download/archive/4.8-stable/) and download its standard non-Mono export template archive. Keep the archive intact. For a 4.7.2 build use the corresponding 4.7.2 archive and Build Tools 36.0.0. The launcher checks the [release digest](https://github.com/godotengine/godot-builds/releases/tag/4.8-stable) and extracts only `templates/android_debug.apk`.
- Extract [Temurin OpenJDK 17 for macOS ARM64](https://adoptium.net/temurin/releases/?version=17&os=mac&arch=aarch64). Point `JAVA_HOME` at the directory containing `bin/keytool`.
- Use an existing [Android SDK](https://developer.android.com/studio) with Command-line Tools in `cmdline-tools/latest`, platform tools, Android SDK Platform 36, Build Tools 36.1.0, Android Emulator and the default API 36 ARM64 system image. The [Godot Android export guide](https://docs.godotengine.org/en/4.8/tutorials/export/exporting_for_android.html) describes the SDK setup. This workflow uses the prebuilt APK template directly, without a Gradle build.
- Use the project's normal Python 3 and Go toolchain. Keep several GiB of temporary space available for asset imports and the emulator.

## Run

Set these paths in your terminal. Adjust them to match the installed tools. The launcher looks for the SDK tools, emulator and system image under one `ANDROID_HOME`. For Godot 4.8, confirm that the same SDK contains `build-tools/36.1.0`, `emulator/emulator` and `system-images/android-36/default/arm64-v8a`. Only emulator play needs the last two.

```bash
export ANDROID_HOME="$HOME/Android/Sdk"
export JAVA_HOME="$HOME/Downloads/jdk-17.0.21.1+2/Contents/Home"
export GODOT_TPZ="$HOME/Downloads/Godot_v4.8-stable_export_templates.tpz"
export PATH="$ANDROID_HOME/platform-tools:$PATH"
```

With the private Kithlands toolchain, the archive can also be found at `$HOME/Library/Application Support/Kithlands/Tools/current/Godot_v4.8-stable_export_templates.tpz`. The launcher checks the installed Godot app and its isolated copy with Gatekeeper and verifies the template digest. Keep macOS protections enabled.

For a fresh emulator session, use one of these commands. Both build the APK and host from the current checkout, start the host with its matching shared data and install the client into a disposable emulator.

```bash
QA_HEADLESS=1 scripts/expedition-android-qa.command play
```

To play with a visible emulator window, run this instead.

```bash
scripts/expedition-android-qa.command play
```

Use `build` instead of `play` to export and verify the debug signature without launching an emulator. The launcher checks the private Kithlands tool folder for `Godot.app` and falls back to `/Applications/Godot.app`. Set `GODOT_APP` to select an editor explicitly. The command prints a fresh output folder under `client/tmp/expedition-android-*`. Both commands retain the APK, matching Go host, shared JSON and logs. Only `play` starts the host and creates a local QA save. Each invocation uses its own temporary debug signing key. The APK includes the full native assets.

`play` starts a clean 1280 × 800 emulated tablet. Dismiss Android's fullscreen introduction if shown. Select a class, begin the adventure and try dragging the lower-left movement stick. Follow the journal to the first quest giver. The headless command hides the emulator window. The launcher prints the emulator serial and its private adb server port.

For a ready-made control test, run `QA_PARTY=1 scripts/expedition-android-qa.command play` with the same SDK settings. It places a disposable level-six party in the fresh output directory. Tap the upper-left party frames to switch among Alden, Rook and Mira. Tap Orders to change formation, hold a companion in place, or edit the companion's normal and boss plans. The standard launcher still begins with a new level-one founder. The party option changes the test host's save only.

Close the emulator or press Ctrl+C to end the session. The launcher removes the temporary editor copy, isolated Android settings, AVD and debug key. It checks the emulator identity before installing, uses a separate adb daemon and forwards Android's loopback port 18772 to the fresh Go server's random loopback port using [adb reverse](https://developer.android.com/tools/adb). It does not require a physical device or LAN access. The separate `scripts/expedition-android.command` opens the browser version over USB.


## Compare the Mobile renderer

Use the same SDK settings as above. The default remains gl_compatibility. To build a separate test package, run the following command.

```bash
QA_RENDERER=mobile scripts/expedition-android-qa.command build
```

Check renderer.txt in the printed output folder for the requested mode. Verify the actual renderer in the Godot startup line with `adb logcat -s godot`. Each build uses a separate temporary signing key. Use a fresh test environment for each package and keep its host and shared data together.

The [Vulkan comparison](EXPEDITION_PROGRESS.md#december-27--vulkan-on-the-tablet-emulator) reached 30 FPS on some visits but also dropped to 15 FPS after a restart. It used more memory than Compatibility. The optional build on this Mac is `client/tmp/expedition-android-lJFXtx47` with APK SHA-256 `12a8a197c3800442c01d1d1e50f0d4838174571587d4f8a0a06af9f293c5b127`. The USB instructions below use the standard build.

## Install the current build over USB

The December 27 development package on this Mac is `client/tmp/expedition-android-si6gBrd6`. Its ARM64 debug APK targets Android API 36 and requires API 24 or newer. The APK is 103,024,419 bytes with SHA-256 `3e26ce630dc408240942cbb296f796594df5f45a447d6440d68701bd56487418`. Android Build Tools 36.1.0 verified the v2 and v3 signatures and 16 KiB page alignment.

The bundled Apple silicon host passed signature verification. All 207 shared JSON files matched the checkout at `8261b4d3e`. The [Android rotation test](EXPEDITION_PROGRESS.md#december-27--android-portrait-play) used a disposable three-hero save on API 36. Physical USB installation, touch response and tablet performance remain unverified.

Connect one USB-authorized ARM64 Android device. Open two terminals at the repository root with Android platform tools (`adb`) on your PATH. If a different build of `org.kithlands.fieldqa` is installed, use a fresh device or [play in Chrome](#measure-the-browser-game-on-a-tablet). Each export uses a different signing key.

In the first terminal, start the bundled host. Leave it running and note the port number it prints.

```bash
pair="$PWD/client/tmp/expedition-android-si6gBrd6"
"$pair/field" -field -create -shared "$pair/shared" -port 0 -report-port -save "$pair/qa.json"
```

In the second terminal, use the same folder and replace HOST_PORT with the printed number. The tablet reaches the host through the USB connection.

```bash
pair="$PWD/client/tmp/expedition-android-si6gBrd6"
adb -d install --no-incremental -t "$pair/field.apk" &&
  adb -d reverse --no-rebind tcp:18772 tcp:HOST_PORT &&
  adb -d shell am start -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -p org.kithlands.fieldqa
```

After closing the client, remove only the mapping you successfully created with `adb -d reverse --remove tcp:18772`. Stop the host with Control-C. Your test party stays in the package’s `qa.json`. To resume, restart the host and repeat the reverse and launch commands with the new port. Skip the install command.

If the local package has been cleaned up or you need newer changes, follow [the build setup](#prerequisites) and run `scripts/expedition-android-qa.command build`. Use the printed output folder for `pair` in both terminals. Keep the APK, host and shared data together.

## December 13 · Aftershock on Android

With the SDK settings above, run `QA_AFTERSHOCK=1 scripts/expedition-android-qa.command play` to start directly at the Nameless Pilot. Use this option separately from `QA_PARTY`. The launcher creates an isolated emulator and a fresh Go save. For an unattended render add `QA_HEADLESS=1`.

[Native Android frames](proofs/expedition-wounds-xnB84o82/android.webp) show the warning after the first blast, a joystick dodge and normal healing returning. The initial unattended run ended in defeat and the company reappeared at camp. For the second run we cold-started the app in the same emulator against a new server with a fresh copy of the packaged Aftershock save. At the first change from green to red on Alden's HP bar, we sent a 1,560 ms swipe from (106,675) to (210,675) in the 1280 × 800 guest. The party cleared the second circle. This used Godot 4.7.2 Compatibility, API 36 ARM64 and Guest ANGLE on Apple silicon. No script errors appeared in the captured log.

The local debug export `client/tmp/expedition-android-a6Ow3xJt/field.apk` was 89,381,599 bytes, SHA-256 `9edd71b2cada7dc745a16bba3d2e09e1e43cd9ef53674c88051b682038a3e108`. This is an emulator check. Physical tablet performance and touch comfort remain open.

## Install the December 19 build over USB

The archived ARM64 debug build was 94,960,429 bytes. Its SHA-256 was `9dc3001c50586ad0fc072483cf9e76ac22cc52097ab7898d63b911dd765af64a`. Back steps out of Compare or Explore Homeland. From the main character picker, Back opens Your Adventures. Use Home to leave the app.

The December 19 emulator used `client/tmp/expedition-android-4UN5fwn9/field.apk` and the host beside it. For a new USB session, use the [current build instructions](#install-the-current-build-over-usb).

## December 12 package verification

The action card build passed Android APK v3 debug signature verification. Its ZIP index includes the imported creature portrait texture, battle focus, field HUD, homeland farms and field skeleton. It predates the subsequent action bar code extraction. The build does not establish touch behavior or performance on hardware.

These local files are debug clients for disposable QA, excluded from Git.
No emulator, tablet, player save or host session was opened for these
packaging checks.

| Godot client revision | File under `client/tmp/` | Bytes | SHA-256 |
| --- | --- | ---: | --- |
| Target portraits, action cards and regional farms | `expedition-android-Y70JKgRL/field.apk` | 88,290,630 | `67c8dd50990143ce4fdff29503b50d1d408d2ca53fa3d958bab0e81bc0d07ddc` |
| `2ddee8d4` sleeves and vault bats | `expedition-android-e2WO81nw/field.apk` | 87,822,310 | `e63c74cd8bfa04e210182dcc5ec96724202af70749ed3bde23eecb418474517c` |
| `bf7bf03d` restored icon | `expedition-android-1lkEhumD/field.apk` | 87,781,140 | `c869edbe6a7ebe41afff8b45759def3fa701308035ac2504bf14c2312cc2f207` |
| `bf7bf03d` original packaging | `expedition-android-KZReJ3jG/field.apk` | 87,770,268 | `eec9a75d7ceb320afe171950e51470aa1e72c6b678bc0d654dfc32e13bd28a81` |
| `1a13e36c` fallback | `expedition-android-Wu7L2qKu/field.apk` | 87,770,268 | `e0c8b756228aeae7cf53ef453407238ef1f057c18d637f7b43ffddbe5c7d36c3` |

The sleeve and vault bat build used a clean archive of `2ddee8d4` to match the Mac
and web source while other art was in progress. Its 1,096 entries include
the compiled sleeve insert (`field_gusset.gdc`, 5,119 bytes) and updated
attire script. Both script remaps resolve. The APK grew 41,170 bytes
from the restored-icon build. The themed icon still matches the template.

The offline geometry check extracted the two imported Godot scenes for
`sentinels` and `bat` from this APK. Headless Godot loaded them and
measured each tail pivot against the nearest Flitter torso vertex.
All six passed the 55 mm threshold from `scripts/field_motion_test.gd`,
with distances of 29.13–29.70 mm. See `verification.log` beside the APK
for hashes, scene names and individual measurements. This checks the
exported meshes. It does not exercise animation or shader rendering
on Android.

The restored-icon build uses the Godot source archived at `bf7bf03d`
with the updated QA launcher. It includes the calf coverage correction,
per-profile targeting and camera-relative fog. The original build was
staged at `dcb24338` with four pending fog files. SHA-256 checks against
`bf7bf03d` matched all four. Nine compiled movement, targeting and fog
scripts changed between the fallback and that original package. The two
restoration scripts remained identical. Distinguish those equal-length
packages by digest. Each folder has a `verification.log`.

Run `scripts/expedition-android-qa.command build` with the prerequisites
above. The launcher verifies the official template hash and checks the
editor and isolated copy with macOS signing and Gatekeeper tools.
To inspect a fresh Godot 4.8 APK offline, set `pair` to its QA output folder as in the [USB instructions](#install-the-current-build-over-usb).

```bash
apk="$pair/field.apk"
tools="$ANDROID_HOME/build-tools/36.1.0"
"$tools/apksigner" verify --verbose "$apk"
"$tools/zipalign" -c -P 16 4 "$apk"
"$tools/aapt2" dump badging "$apk"
"$tools/aapt2" dump resources "$apk" >/dev/null
"$tools/aapt2" dump xmltree "$apk" --file res/mipmap-anydpi-v26/themed_icon.xml
unzip -tq "$apk"
shasum -a 256 "$apk"
```

All four builds passed the single-signer APK v2 and v3 checks, alignment,
ZIP checksums and a byte comparison of the Cinzel license. The restored-icon
build has 1,093 entries, including 27 additional template metadata files
under `META-INF` and the restored icon. The two oldest builds each have 1,065.
AAPT2 reports `org.kithlands.fieldqa`, debuggable, ARM64 only, minimum API
24, target API 36 and INTERNET permission.

The earlier packages produced a missing-resource warning because the
[Godot exporter](https://github.com/godotengine/godot/blob/4.7-stable/platform/android/export/export_plugin.cpp#L3870-L3880)
skips `themed_icon.xml` while the template resource table still references it.
The QA launcher now restores the compiled XML from the verified template
when absent, then [aligns and signs](https://developer.android.com/tools/apksigner)
the staged APK. It rejects missing paths reported by AAPT2 before publishing.
The new build passed both resource and badging dumps without warnings.
The XML matches the 548-byte template file and parses with background,
foreground and monochrome layers. The active `icon.xml` is byte-identical
to the previous build. Launcher appearance on a device remains unverified.

The exported assets include `orchard_renewal.gdc`, `reef_dispensary.gdc`,
`field_costume.gdc` and `field_attire.gdc`. Decoding the Zstandard blocks
in the packaged Godot wardrobe scene confirmed Glade, Ashfall, Highland,
Foundry, Falconer, Icewing and Reedwing by name. This checks packaging only.
The Go host supplies the restoration stages and saved progression.

**Release limits.** Each export uses a fresh temporary debug key. A new
build will have a different hash and cannot be assumed to update an
installed QA copy in place. This workflow does not provide a release
keystore, store bundle or standalone game. Use `play` for a new isolated
host and emulator pair. It rebuilds from the current checkout. The earlier
party, arrival and frame-time evidence below belongs to those earlier
builds, particularly `expedition-android-P0VDBnlb`. It cannot establish that
the new outfits, restored sites or controls work on Android hardware.

## Native renderer and first frame

The launcher uses the emulator's GuestAngle feature to run Godot Compatibility with OpenGL ES 3.1 on top of ANGLE. The guest image must include ANGLE. The Apple host's direct GLES emulation rejected binary shader-cache reads, so the QA export disables that cache. The experimental Godot Mobile Vulkan path failed to present reliably and exceeded the emulator's Metal sampler limit. The verified build keeps the standard debug template.

When Android receives its first field snapshot, the client waits until the camera follows the party before enabling the world viewport. This avoids compiling and drawing an unrelated valley. The client waits for the first rendered frame before sending the next command, so driver compilation cannot consume the request timeout. A homeland panorama covers the controls during loading. The server still owns party state.

## Measurements

Both runs used an Apple M1 Max, Godot 4.7.2, Temurin 17, Build Tools 36.0.0, emulator 37.2.12 and a fresh API 36 ARM64 AVD at 1280 × 800. The final 85,706,784 byte debug APK passed Android v2 and v3 signature verification. On Alden, switching from Mill Warden to Springkeeper, entering the field, moving and advancing Elin's objective worked with the separate loopback Go host. The final run had no network retry or Godot script errors.

| Measurement | Original GLES 3.0 | Guest ANGLE and camera fix |
|---|---:|---:|
| Creator visible after engine startup | About 47 s | Within 15 s |
| Two longest observed presentation gaps entering world | 79.45 s, 44.91 s | 2.35 s, 2.10 s |
| Final field sample, frames/s | 15.9 | 34.8 |
| Median and p95 interval | 55 ms, 116 ms | 23 ms, 65 ms |
| Proportional set size | 431,804 KiB | 405,047 KiB |

The field samples use 126 consecutive presentation intervals from the game's BLAST surface in Android SurfaceFlinger. Memory comes from `dumpsys meminfo org.kithlands.fieldqa`. These short exploratory samples include concurrent desktop work. The AVD starts fresh each time but the host graphics driver can reuse compiled shaders. An earlier ANGLE trial took 22 seconds on its longest field frame. The final view appeared within 10 seconds of tapping Begin. Treat these results as emulator observations. Sustained frame rates, physical tablet performance and audio remain unverified.

## December 12 follow-up

The earlier timing table describes a smaller build and an Alden introduction. A later fresh API 36 emulator run on Apple silicon covered Fenn's level-one Field Alchemist in Glasshouse Hollow. The 87,265,644-byte debug build presented its creator within 17 seconds of Godot startup. After Begin the creator showed “Entering…” for a 33.48-second presentation gap before the underwater panorama appeared. The field was visible by 41 seconds. Using the touch joystick and the nearby action advanced the objective from sorting the discarded vials to escaping the nymph. A 126-interval walking sample recorded 22.9 frames/s with a 37.9 ms median and 82.5 ms p95. PSS was 415,701 KiB.

A separate disposable party save tested the three role frames. The display moved from Alden to Vara and Oren and returned to Alden through Take lead. Column, Hold here and the normal plan editor responded. The hold action changed the control to Follow. Changing the mana reserve from 12 to 17 persisted in the QA file. Direct party entry produced a 47.07-second presentation gap on the preparation card. A camp sample under concurrent desktop work fell to 4.5 frames/s. These measurements show that an idle valley sample does not establish a sustained tablet frame rate.

To avoid leaving a stale creator or generic preparation screen over loading, Android now pauses the network link and presents the selected destination before constructing the world. It resumes the link after the first rendered party view, as before. The display change alone does not remove driver compilation time.

### Retest with the arrival change

The ARM64 QA build in `client/tmp/expedition-android-P0VDBnlb/field.apk` occupied 87,269,740 bytes and passed the v2 and v3 signature checks. Its SHA-256 digest was `c2fb264c5132a107edc49c597ed0e2fa63983c9fc91ced1aa37b0c5efd17e6db`. Builds use fresh debug keys, so another export will have a different digest. The folder is local QA output. The APK needs the host and emulator port mapping supplied by the launcher.

With `QA_HEADLESS=1 QA_PARTY=1`, the Kingfisher Vale destination was visible about 10 seconds after launch. Alden, Rook and Mira took turns leading via the party frames and Take lead. The special ability changed with the leader. Both Hold here and Follow worked and the joystick moved the party. After reconnecting the disposable emulator to a separate fresh creator on the same build, selecting Fenn and starting as a Field Alchemist showed the correct Glasshouse Hollow card in the capture requested 1.23 seconds after Begin. Touch movement and the interaction button advanced the first objective again.

| Scenario | Longest arrival gap | Sampled frames/s | Median interval | p95 interval | PSS |
|---|---:|---:|---:|---:|---:|
| Level-six trio at camp | 67.01 s | 6.1 | 150.2 ms | 386.4 ms | 423,391 KiB |
| Fenn on the first objective | 56.30 s | 5.4 | 172.0 ms | 474.5 ms | 414,606 KiB |

These are 126-interval field samples from SurfaceFlinger under heavy concurrent host load. The changed order improved feedback during loading. It did not establish a speedup. The remaining long frames and variable performance are open issues. No Godot errors or connection retries appeared in the captured logs. All five new audio samples were present in the APK. The emulator runs with audio disabled, so this pass did not assess Android playback or volume.

Local evidence in the output directory includes `entry-12.png`, `arrival-probe.png`, `rook-1797097053274.png`, `mira-1797097056729.png`, `follow-1797097068708.png`, `tank-1797097071025.png`, `arrival-fenn-1797097151627.png`, `glasslive-probe.png`, `taskdone-1797097236143.png`, `arrival-probe.txt`, `glasslive-probe.txt` and `game.log`.
