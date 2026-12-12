# Expedition app signing

## Android QA on Mac

Run `scripts/expedition-android-qa.command check-editor` before a [native Android test](EXPEDITION_ANDROID.md). It checks the installed Godot bundle and an isolated copy, without opening Godot, launching Android tools or requiring an SDK. The default path is `/Applications/Godot.app`. For a custom install, set `GODOT_APP` to the real .app directory.

The earlier Trash log referenced a temporary `kithlands-android.*/app/godot` path. That tells us which file macOS tried to remove. It doesn't establish what triggered the alert. The QA runner stages a complete application, checks its signature against the official 4.7.2 developer team and bundle identifier, and asks Gatekeeper to assess both copies before use. A loose binary, symbolic link, damaged signature or rejected assessment stops the run. A future publisher change needs an independent review of the team identifier.

The private [self-contained editor directory](https://docs.godotengine.org/en/stable/tutorials/io/data_paths.html#self-contained-mode) and its marker stay beside the temporary app, outside the signed bundle. QA checks the temporary bundle again after export and cleans up on exit. If checks fail, stop and verify the official [Godot release](https://godotengine.org/download/archive/4.7.2-stable/). Leave Gatekeeper and quarantine protections in place.

## Mac local play

Run these commands at the repository root. The example assumes the default app port and installed Godot export templates.

```bash
unset KITHLANDS_DEVELOPER_ID
FIELD_PORT=18768 scripts/expedition.command app
open client/tmp/expedition-18768/Kithlands.app
```

This build uses a local ad hoc signature. The build checks the renderer and enclosing app together with `codesign --verify --deep --strict`. A successful integrity check alone gives no distribution approval. Downloaded copies may be blocked. No Apple account is needed for the local build.

## Prepare a Developer ID build

For external distribution the publisher needs Apple Developer Program access, a Developer ID Application certificate with its private key in the signing Mac's keychain, online access to Apple's timestamp service and current Xcode tools. Keep credentials out of the repository, logs and chat.

Set the public certificate name using your own team details. An explicitly empty or invalid setting fails the build. Signing failures never silently switch to local signing.

```bash
KITHLANDS_DEVELOPER_ID='Developer ID Application: Organization (TEAMID)' \
  FIELD_PORT=18768 scripts/expedition.command app
```

The script signs the nested renderer first and then the launcher bundle with hardened runtime and secure timestamps. It checks the signatures and Apple certificate requirements before preparing a fresh ZIP in a unique directory. It never uploads the archive. Keep the matching app unchanged through stapling. Rebuilding in that directory replaces the app.

## Notarize only when authorized to submit

These manual steps transmit the ZIP to Apple. Follow [Apple's notary workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow) to configure a Keychain profile named `Kithlands` using `xcrun notarytool store-credentials` interactively. Use the exact ZIP path printed by the build.

```bash
xcrun notarytool submit "/path/from/build/Kithlands.zip" --keychain-profile Kithlands --wait
```

Proceed only if the status is **Accepted**. On failure, inspect the notary log, fix the problem, rebuild and repeat submission. Never distribute the preliminary ZIP.

```bash
app=client/tmp/expedition-18768/Kithlands.app
xcrun stapler staple "$app" &&
  xcrun stapler validate "$app" &&
  codesign --verify --deep --strict "$app" &&
  spctl --assess --type execute --verbose "$app" &&
  ditto -c -k --keepParent "$app" "Kithlands-stapled-$(date +%Y%m%d-%H%M%S).zip"
```

Test a downloaded, quarantined copy on another Mac of the target architecture before distribution. Exercise launch, private loopback connection, play, save, quit and reopen. The app targets the build host architecture. Verify each architecture independently.

See [Apple's signing guidance](https://developer.apple.com/documentation/xcode/creating-distribution-signed-code-for-the-mac) and [secure timestamp requirements](https://developer.apple.com/documentation/technotes/tn3161-inside-code-signing-certificates/).
