#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BIN_DIR="${HOME}/.local/bin"
ICON_DIR="${HOME}/.local/share/icons/hicolor/512x512/apps"
APP_DIR="${HOME}/.local/share/applications"

cd "${ROOT_DIR}"

echo "==> Building Linux binary (CGO_ENABLED=1)..."
CGO_ENABLED=1 go build -ldflags="-s -w" -o "${ROOT_DIR}/dist/dont-stop-headset" ./cmd/dont-stop-headset

mkdir -p "${BIN_DIR}" "${ICON_DIR}" "${APP_DIR}"
install -m 0755 "${ROOT_DIR}/dist/dont-stop-headset" "${BIN_DIR}/dont-stop-headset"
install -m 0644 "${ROOT_DIR}/internal/assets/app_icon_512.png" "${ICON_DIR}/dont-stop-headset.png"

sed "s|^Exec=.*|Exec=${BIN_DIR}/dont-stop-headset|" \
  "${ROOT_DIR}/packaging/linux/dont-stop-headset.desktop" > "${APP_DIR}/dont-stop-headset.desktop"
chmod 0644 "${APP_DIR}/dont-stop-headset.desktop"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "${APP_DIR}" || true
fi

echo "==> Installed DontStopHeadset!"
echo "    Binary: ${BIN_DIR}/dont-stop-headset"
echo "    Desktop entry: ${APP_DIR}/dont-stop-headset.desktop"
