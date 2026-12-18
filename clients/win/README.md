# Windows packaging

- `winres/winres.json`: the exe's resources (icon, version info, a manifest with per-monitor DPI awareness and common
  controls v6, so the tray menu is drawn like any current Windows app). Its icon is `../../appicon/*.png` (from
  `assets/logo`); `make build-windows` turns it into `cmd/seqnum-tray/rsrc_windows_amd64.syso`, which `go build` embeds.
- The exe is a GUI subsystem binary (`-H windowsgui`): no console window.
- Notifications are WinRT toasts; the app registers its AppUserModelID under `HKCU\Software\Classes\AppUserModelId`
  at start, so no Start menu shortcut is needed. While the user has them off in Settings (for all apps or this one),
  the app offers once per version, at a start, to open Settings, Notifications; a user who keeps them off is not
  asked again until the next version.
- Config: `%ProgramData%\seqnum-dispenser\config.json`. Start at login: a shortcut in the Startup folder or a `Run`
  registry value, created by whatever installs the exe.
