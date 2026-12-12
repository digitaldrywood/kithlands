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
