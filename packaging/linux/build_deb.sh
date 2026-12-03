#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
VERSION="${VERSION:-1.0.0}"
ARCH="${ARCH:-$(dpkg --print-architecture 2>/dev/null || echo amd64)}"
PKG_NAME="dont-stop-headset_${VERSION}_${ARCH}"
STAGE_DIR="${ROOT_DIR}/dist/deb/${PKG_NAME}"

cd "${ROOT_DIR}"

rm -rf "${STAGE_DIR}"
mkdir -p \
  "${STAGE_DIR}/DEBIAN" \
  "${STAGE_DIR}/usr/bin" \
  "${STAGE_DIR}/usr/share/applications" \
  "${STAGE_DIR}/usr/share/icons/hicolor/512x512/apps"

echo "==> Building binary..."
CGO_ENABLED=1 go build -ldflags="-s -w -X dont-stop-headset/internal/version.Version=${VERSION}" -o "${STAGE_DIR}/usr/bin/dont-stop-headset" ./cmd/dont-stop-headset
chmod 0755 "${STAGE_DIR}/usr/bin/dont-stop-headset"

install -m 0644 "${ROOT_DIR}/internal/assets/app_icon_512.png" \
  "${STAGE_DIR}/usr/share/icons/hicolor/512x512/apps/dont-stop-headset.png"
sed "s|^Exec=.*|Exec=/usr/bin/dont-stop-headset|" \
  "${ROOT_DIR}/packaging/linux/dont-stop-headset.desktop" > "${STAGE_DIR}/usr/share/applications/dont-stop-headset.desktop"
chmod 0644 "${STAGE_DIR}/usr/share/applications/dont-stop-headset.desktop"

cat > "${STAGE_DIR}/DEBIAN/control" <<EOF
Package: dont-stop-headset
Version: ${VERSION}
Section: sound
Priority: optional
Architecture: ${ARCH}
Depends: libayatana-appindicator3-1 | libappindicator3-1, libasound2 | libasound2t64 | libpulse0
Maintainer: DontStopHeadset Contributors
Description: System tray utility to keep wireless headsets awake
 Emits periodic inaudible audio pulses to prevent wireless headsets such as
 Redragon Zeus Pro (H510-PRO) from powering off due to inactivity.
EOF

mkdir -p "${ROOT_DIR}/dist"
dpkg-deb --build "${STAGE_DIR}" "${ROOT_DIR}/dist/${PKG_NAME}.deb"
echo "==> Built ${ROOT_DIR}/dist/${PKG_NAME}.deb"
