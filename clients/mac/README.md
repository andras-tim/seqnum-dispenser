# macOS packaging

- `make dist-mac` (on a Mac with Xcode's command line tools) builds `Seqnum Tray.app`: a universal binary
  (arm64 + x86_64, cgo for AppKit and UserNotifications), `LSUIElement` (menu bar only, no Dock icon), an ad-hoc
  signature, zipped with `ditto`. It needs macOS 13 or later (Go's minimum).
- `make dist-mac-legacy` builds the same app for macOS 10.13 and later, Intel only
  (`seqnum-tray-macos-legacy-x86_64.zip`): Go 1.20, the last release for macOS 10.13, with `go.legacy.mod`.
  Notifications fall back to `NSUserNotification` before macOS 10.14; the build fails if UserNotifications is not
  weak-linked. `make check-legacy` keeps the shared code building and tested with Go 1.20 (Docker when the local Go
  is another version).
- `BUNDLE_ID` overrides the bundle identifier (default `io.github.seqnum-dispenser.tray`); notification permission is
  tied to it.
- Notifications need the app bundle: macOS asks the user once at the first start. While the user has them denied
  (macOS 10.14+), the menu shows "Turn on notifications...", which opens the app's page of the Notifications settings.
- Config: `/Library/Application Support/seqnum-dispenser/config.json`. Start at login: a LaunchAgent or a login
  item, created by whatever installs the app.
- macOS 15 and later ask each user for Local Network access the first time the app reaches a server on the local
  network.
