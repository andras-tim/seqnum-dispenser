#!/bin/sh
# Build "Seqnum Tray.app": cgo builds for arm64 and amd64, one universal binary (lipo), an .icns from the generated
# icon, and an ad-hoc signature. macOS only (needs Xcode's command line tools).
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
for arch in arm64 amd64; do
    CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" MACOSX_DEPLOYMENT_TARGET=12.0 \
        go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$work/seqnum-tray-$arch" ./cmd/seqnum-tray
done
lipo -create -output "$app/Contents/MacOS/seqnum-tray" "$work/seqnum-tray-arm64" "$work/seqnum-tray-amd64"

go run ./cmd/genicons "$work/png"
iconset="$work/AppIcon.iconset"
mkdir -p "$iconset"
for s in 16 32 128 256 512; do
    cp "$work/png/icon$s.png" "$iconset/icon_${s}x${s}.png"
    cp "$work/png/icon$((s * 2)).png" "$iconset/icon_${s}x${s}@2x.png"
done
iconutil -c icns -o "$app/Contents/Resources/AppIcon.icns" "$iconset"

sed -e "s/@BUNDLE_ID@/$bundle_id/" -e "s/@SHORT_VERSION@/$short/" -e "s/@VERSION@/$version/" \
    "$here/Info.plist.in" > "$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --strict "$app"
lipo -archs "$app/Contents/MacOS/seqnum-tray"
echo "built: $app"
