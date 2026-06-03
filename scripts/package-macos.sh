#!/bin/bash
# Build a universal (arm64+amd64) macOS .app bundle for the GUI, ad-hoc codesigned
# with the debugger entitlement (required for task_for_pid). Produces dist/.
set -euo pipefail
cd "$(dirname "$0")/.."

APP="MTGA Collection.app"
VERSION="${1:-0.1.0}"
BIN="mtgacollect-gui"
DIST="dist"

rm -rf "$DIST" && mkdir -p "$DIST"

echo "==> building universal binary"
CGO_ENABLED=1 GOARCH=arm64 go build -o "$DIST/$BIN.arm64" ./gui
CGO_ENABLED=1 GOARCH=amd64 go build -o "$DIST/$BIN.amd64" ./gui
lipo -create -output "$DIST/$BIN" "$DIST/$BIN.arm64" "$DIST/$BIN.amd64"
rm -f "$DIST/$BIN.arm64" "$DIST/$BIN.amd64"
lipo -info "$DIST/$BIN"

echo "==> generating icon"
go run scripts/gen_icon.go
ICONSET="$DIST/icon.iconset"; mkdir -p "$ICONSET"
for s in 16 32 64 128 256 512; do
  sips -z $s $s scripts/icon_1024.png --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
  sips -z $((s*2)) $((s*2)) scripts/icon_1024.png --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
done
cp scripts/icon_1024.png "$ICONSET/icon_512x512@2x.png"
iconutil -c icns "$ICONSET" -o "$DIST/icon.icns"
rm -rf "$ICONSET"

echo "==> assembling $APP"
ROOT="$DIST/$APP/Contents"
mkdir -p "$ROOT/MacOS" "$ROOT/Resources"
mv "$DIST/$BIN" "$ROOT/MacOS/$BIN"
mv "$DIST/icon.icns" "$ROOT/Resources/icon.icns"
cat > "$ROOT/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>MTGA Collection</string>
  <key>CFBundleDisplayName</key><string>MTGA Collection</string>
  <key>CFBundleExecutable</key><string>$BIN</string>
  <key>CFBundleIdentifier</key><string>gg.mtgacollect.app</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>CFBundleIconFile</key><string>icon</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST

echo "==> ad-hoc codesigning with debugger entitlement"
# no hardened runtime: matches the proven-working ad-hoc config for task_for_pid
codesign --deep --force --entitlements ent.plist -s - "$DIST/$APP"
codesign -dv "$DIST/$APP" 2>&1 | grep -E "Identifier|Signature" || true

echo "==> zipping"
ditto -c -k --keepParent "$DIST/$APP" "$DIST/MTGA-Collection-macos-universal.zip"
ls -lh "$DIST"
echo "done."
