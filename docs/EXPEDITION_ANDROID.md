# Android native QA on Apple silicon

The emulator runs the Godot ARM64 client. Go runs on the Mac, stores the party and evaluates every command. The debug APK relies on that host. It cannot play offline on its own.

## Prerequisites

- Install [Godot 4.7.2 stable](https://godotengine.org/download/archive/4.7.2-stable/) and download its standard non-Mono export template archive. Keep the archive intact. The launcher checks the [release digest](https://github.com/godotengine/godot-builds/releases/tag/4.7.2-stable) and extracts only `templates/android_debug.apk`.
- Extract [Temurin OpenJDK 17 for macOS ARM64](https://adoptium.net/temurin/releases/?version=17&os=mac&arch=aarch64). Point `JAVA_HOME` at the directory containing `bin/keytool`.
- Use an existing [Android SDK](https://developer.android.com/studio) with platform tools, Build Tools 36.0.0, Android Emulator and the default API 36 ARM64 system image. The [Godot Android export guide](https://docs.godotengine.org/en/4.7/tutorials/export/exporting_for_android.html) describes the SDK setup. This workflow uses the prebuilt APK template directly, without a Gradle build.
- Use the project's normal Python 3 and Go toolchain. Keep several GiB of temporary space available for asset imports and the emulator.

## Run

Set paths for the current terminal. Adjust the two example download paths to match the installed files.

```bash
export ANDROID_HOME="$HOME/Android/Sdk"
export JAVA_HOME="$HOME/Downloads/jdk-17.0.21.1+2/Contents/Home"
export GODOT_TPZ="$HOME/Downloads/Godot_v4.7.2-stable_export_templates.tpz"
scripts/expedition-android-qa.command play
```

Use `build` instead of `play` to export and verify the debug signature without launching an emulator. The default editor is `/Applications/Godot.app`, overridable with `GODOT_APP`. The command prints a fresh output folder under `client/tmp/expedition-android-*`. It retains the APK, logs and local QA save. Each invocation uses its own temporary debug signing key. The APK includes the full native assets.

`play` starts a clean 1280 × 800 emulated tablet. Dismiss Android's fullscreen introduction if shown. Select a class, begin the adventure and try dragging the lower-left movement stick. Follow the journal to the first quest giver. For automated captures, `QA_HEADLESS=1` hides the emulator window. The launcher prints the emulator serial and its private adb server port.

Close the emulator or press Ctrl+C to end the session. The launcher removes the temporary editor copy, isolated Android settings, AVD and debug key. It checks the emulator identity before installing, uses a separate adb daemon and forwards Android's loopback port 18772 to the fresh Go server's random loopback port using [adb reverse](https://developer.android.com/tools/adb). It does not require a physical device or LAN access. The separate `scripts/expedition-android.command` opens the browser version over USB.

## Interpretation

Device driver behavior and performance can differ substantially from the emulator. The host GLES emulator on Apple silicon rejected cached shader binaries. The QA export disables binary caching to avoid corrupt reads. The first view of a scene can still pause for shader compilation. The emulated tablet runs without audio.

### Recorded test

The Apple M1 Max run used Godot 4.7.2, Temurin 17, Build Tools 36.0.0 and emulator 37.2.12 with GLES 3.0 compatibility. The final 85,640,779 byte APK passed Android v2 and v3 signature verification. Creation, switching Alden from Mill Warden to Springkeeper, entering the field, walking and advancing Elin's first objective persisted on the Go host. The earlier Pine Hunter run also advanced Elin's objective.

The debug emulator has significant stalls on cold startup. In one run, the creator appeared about 47 seconds after engine startup. Android SurfaceFlinger recorded consecutive frame gaps of 79 and 45 seconds entering the world. The client reconnected automatically after a request timed out. The final field sample of 126 presentation intervals averaged 15.9 frames per second, with 55 ms median and 116 ms p95. App proportional memory was 431,804 KiB. These measurements are useful for reproducing problems in emulation. Android hardware performance, audio and longer play remain unverified.
