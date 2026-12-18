#!/bin/sh
# Build "Seqnum Tray.app": cgo builds for arm64 and amd64, one universal binary (lipo), an .icns from the generated
# icon, and an ad-hoc signature. macOS only (needs Xcode's command line tools).
# LEGACY=1: the build for macOS 10.13+ (Intel only), with Go 1.20 and go.legacy.mod; newer Go needs macOS 12.
set -eu
version="$1"
out="$2"
here=$(cd "$(dirname "$0")" && pwd)
clients=$(dirname "$here")
bundle_id="${BUNDLE_ID:-io.github.seqnum-dispenser.tray}"
short=$(echo "$version" | sed -n 's/^v\{0,1\}\([0-9]*\.[0-9]*\.[0-9]*\).*/\1/p')
short="${short:-0.0.0}"
work="$here/build"
app="$out/Seqnum Tray.app"

rm -rf "$work" "$app"
mkdir -p "$work" "$app/Contents/MacOS" "$app/Contents/Resources"
cd "$clients"
if [ "${LEGACY:-}" = 1 ]; then
    archs=amd64 min_system=10.13 gotool="env GO_VERSION=1.20 GOFLAGS=-modfile=go.legacy.mod ./scripts/go.sh"
else
    archs="arm64 amd64" min_system=12.0 gotool="./scripts/go.sh"
fi
for arch in $archs; do
    CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" MACOSX_DEPLOYMENT_TARGET="$min_system" \
        $gotool build -trimpath -ldflags "-s -w -X main.version=$version" -o "$work/seqnum-tray-$arch" \
        ./cmd/seqnum-tray
done
# shellcheck disable=SC2046 # one path per architecture
lipo -create -output "$app/Contents/MacOS/seqnum-tray" $(for a in $archs; do echo "$work/seqnum-tray-$a"; done)
if [ "${LEGACY:-}" = 1 ]; then
    # macOS 10.13 has no UserNotifications: the framework must be a weak load, or the app does not start
    if otool -l "$app/Contents/MacOS/seqnum-tray" | grep -B1 -A3 'LC_LOAD_DYLIB$' | grep -q UserNotifications; then
        echo "UserNotifications is not weak-linked" >&2
        exit 1
    fi
fi

$gotool run ./cmd/genicons "$work/png"
iconset="$work/AppIcon.iconset"
mkdir -p "$iconset"
for s in 16 32 128 256 512; do
    cp "$work/png/icon$s.png" "$iconset/icon_${s}x${s}.png"
    cp "$work/png/icon$((s * 2)).png" "$iconset/icon_${s}x${s}@2x.png"
done
iconutil -c icns -o "$app/Contents/Resources/AppIcon.icns" "$iconset"

sed -e "s/@BUNDLE_ID@/$bundle_id/" -e "s/@SHORT_VERSION@/$short/" -e "s/@VERSION@/$version/" \
    -e "s/@MIN_SYSTEM@/$min_system/" \
    "$here/Info.plist.in" > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --strict "$app"
lipo -archs "$app/Contents/MacOS/seqnum-tray"
echo "built: $app"
