# macOS packaging

- `make dist-mac` (on a Mac with Xcode's command line tools) builds `Seqnum Tray.app`: a universal binary
  (arm64 + x86_64, cgo for AppKit and UserNotifications), `LSUIElement` (menu bar only, no Dock icon), an ad-hoc
  signature, zipped with `ditto`.
- `BUNDLE_ID` overrides the bundle identifier (default `io.github.seqnum-dispenser.tray`); notification permission is
  tied to it.
- Notifications need the app bundle: macOS asks the user once at the first start.
- Config: `/Library/Application Support/seqnum-dispenser/config.json`. Start at login: a LaunchAgent or a login
  item, created by whatever installs the app.
- macOS 15 and later ask each user for Local Network access the first time the app reaches a server on the local
  network.
