#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
APP_NAME="DontStopHeadset"
APP_BUNDLE="${DIST_DIR}/${APP_NAME}.app"
DMG_PATH="${DIST_DIR}/${APP_NAME}-macOS.dmg"
ICONSET_DIR="${DIST_DIR}/AppIcon.iconset"
DMG_STAGE="${DIST_DIR}/dmg-stage"
SRC_ICON="${ROOT_DIR}/internal/assets/app_icon_512.png"

cd "${ROOT_DIR}"

if [[ -z "${DEVELOPER_DIR:-}" && -d "/Library/Developer/CommandLineTools" ]]; then
  export DEVELOPER_DIR="/Library/Developer/CommandLineTools"
fi

echo "==> Generating icons if missing..."
if [[ ! -f "${SRC_ICON}" ]]; then
  go run ./cmd/genicons
fi

rm -rf "${APP_BUNDLE}" "${ICONSET_DIR}" "${DMG_STAGE}" "${DMG_PATH}"
mkdir -p "${APP_BUNDLE}/Contents/MacOS" "${APP_BUNDLE}/Contents/Resources" "${ICONSET_DIR}"

APP_VERSION="${VERSION:-dev}"
LDFLAGS="-s -w -X dont-stop-headset/internal/version.Version=${APP_VERSION}"

if [[ "${UNIVERSAL:-0}" == "1" ]]; then
  echo "==> Building macOS universal binary (arm64 + amd64, CGO_ENABLED=1)..."
  CGO_ENABLED=1 GOARCH=arm64 CGO_CFLAGS="-arch arm64" CGO_LDFLAGS="-arch arm64" \
    go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/dont-stop-headset-arm64" ./cmd/dont-stop-headset
  CGO_ENABLED=1 GOARCH=amd64 CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" \
    go build -ldflags="${LDFLAGS}" -o "${DIST_DIR}/dont-stop-headset-amd64" ./cmd/dont-stop-headset
  lipo -create -output "${APP_BUNDLE}/Contents/MacOS/dont-stop-headset" \
    "${DIST_DIR}/dont-stop-headset-arm64" "${DIST_DIR}/dont-stop-headset-amd64"
  rm -f "${DIST_DIR}/dont-stop-headset-arm64" "${DIST_DIR}/dont-stop-headset-amd64"
  lipo -info "${APP_BUNDLE}/Contents/MacOS/dont-stop-headset"
else
  echo "==> Building macOS binary (CGO_ENABLED=1)..."
  CGO_ENABLED=1 go build -ldflags="${LDFLAGS}" -o "${APP_BUNDLE}/Contents/MacOS/dont-stop-headset" ./cmd/dont-stop-headset
fi

echo "==> Building AppIcon.icns..."
sips -z 16 16     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_16x16.png" >/dev/null
sips -z 32 32     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_16x16@2x.png" >/dev/null
sips -z 32 32     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_32x32.png" >/dev/null
sips -z 64 64     "${SRC_ICON}" --out "${ICONSET_DIR}/icon_32x32@2x.png" >/dev/null
sips -z 128 128   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_128x128.png" >/dev/null
sips -z 256 256   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_128x128@2x.png" >/dev/null
sips -z 256 256   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_256x256.png" >/dev/null
sips -z 512 512   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_256x256@2x.png" >/dev/null
sips -z 512 512   "${SRC_ICON}" --out "${ICONSET_DIR}/icon_512x512.png" >/dev/null
sips -z 1024 1024 "${SRC_ICON}" --out "${ICONSET_DIR}/icon_512x512@2x.png" >/dev/null

iconutil -c icns "${ICONSET_DIR}" -o "${APP_BUNDLE}/Contents/Resources/AppIcon.icns"
rm -rf "${ICONSET_DIR}"

cp "${ROOT_DIR}/packaging/macos/Info.plist" "${APP_BUNDLE}/Contents/Info.plist"
if [[ -n "${VERSION:-}" ]]; then
  /usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString ${VERSION}" "${APP_BUNDLE}/Contents/Info.plist"
fi
chmod +x "${APP_BUNDLE}/Contents/MacOS/dont-stop-headset"

# Ad-hoc sign so macOS Gatekeeper/LaunchServices handles the local bundle cleanly.
if command -v codesign >/dev/null 2>&1; then
  codesign --force --deep --sign - "${APP_BUNDLE}" || true
fi

echo "==> Creating DMG installer..."
mkdir -p "${DMG_STAGE}"
cp -R "${APP_BUNDLE}" "${DMG_STAGE}/"
ln -s /Applications "${DMG_STAGE}/Applications"

hdiutil create \
  -volname "${APP_NAME}" \
  -srcfolder "${DMG_STAGE}" \
  -ov \
  -format UDZO \
  "${DMG_PATH}"

rm -rf "${DMG_STAGE}"

echo "==> Done:"
echo "  App bundle: ${APP_BUNDLE}"
echo "  DMG installer: ${DMG_PATH}"
