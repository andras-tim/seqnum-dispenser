#!/bin/sh
# Build the installer package of a built "Seqnum Tray.app": the app under /Applications/Utilities, its LaunchAgent
# (every GUI login), and a postinstall that restarts it in the console session. macOS only (pkgbuild).
#   build-pkg.sh <app dir> <output .pkg>
set -eu
app="$1"
out="$2"
here=$(cd "$(dirname "$0")" && pwd)
bundle_id=$(/usr/libexec/PlistBuddy -c 'Print CFBundleIdentifier' "$app/Contents/Info.plist")
short=$(/usr/libexec/PlistBuddy -c 'Print CFBundleShortVersionString' "$app/Contents/Info.plist")
work="$here/build/pkg"

rm -rf "$work"
mkdir -p "$work/root/Applications/Utilities" "$work/root/Library/LaunchAgents" "$work/scripts"
ditto "$app" "$work/root/Applications/Utilities/Seqnum Tray.app"
sed "s/@BUNDLE_ID@/$bundle_id/g" "$here/launch-agent.plist.in" > "$work/root/Library/LaunchAgents/$bundle_id.plist"
plutil -lint "$work/root/Library/LaunchAgents/$bundle_id.plist"
sed "s/@BUNDLE_ID@/$bundle_id/g" "$here/postinstall.in" > "$work/scripts/postinstall"
chmod 755 "$work/scripts/postinstall"

# Installer moves a bundle to wherever it finds one with the same id ("relocation"): keep it at its own path.
pkgbuild --analyze --root "$work/root" "$work/component.plist"
plutil -replace 0.BundleIsRelocatable -bool NO "$work/component.plist"
# Installer also skips a bundle whose installed copy has a higher CFBundleShortVersionString (a stray local
# build): the package always installs its own version.
plutil -replace 0.BundleIsVersionChecked -bool NO "$work/component.plist"
pkgbuild --root "$work/root" --component-plist "$work/component.plist" --scripts "$work/scripts" \
    --identifier "$bundle_id" --version "$short" --install-location / "$out"
for f in './Applications/Utilities/Seqnum Tray.app' "./Library/LaunchAgents/$bundle_id.plist"; do
    pkgutil --payload-files "$out" | grep -qxF "$f" || { echo "$out: $f is missing" >&2; exit 1; }
done
rm -rf "$work"
echo "built: $out"
