#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
VERSION="${VERSION:-1.0.0}"
RAW_ARCH="${ARCH:-$(dpkg --print-architecture 2>/dev/null || uname -m)}"

case "${RAW_ARCH}" in
  amd64|x86_64)
    DEB_ARCH="amd64"
    APPIMAGE_ARCH="x86_64"
    ;;
  arm64|aarch64)
    DEB_ARCH="arm64"
    APPIMAGE_ARCH="aarch64"
    ;;
  *)
    echo "Unsupported architecture: ${RAW_ARCH}" >&2
    exit 1
    ;;
esac

APPDIR="${ROOT_DIR}/dist/AppDir"
OUT_APPIMAGE="${ROOT_DIR}/dist/DontStopHeadset-${VERSION}-linux-${DEB_ARCH}.AppImage"
PREBUILT_BIN="${ROOT_DIR}/dist/deb/dont-stop-headset_${VERSION}_${DEB_ARCH}/usr/bin/dont-stop-headset"

cd "${ROOT_DIR}"

rm -rf "${APPDIR}" "${OUT_APPIMAGE}"
mkdir -p \
  "${APPDIR}/usr/bin" \
  "${APPDIR}/usr/share/applications" \
  "${APPDIR}/usr/share/icons/hicolor/512x512/apps"

if [[ -x "${PREBUILT_BIN}" ]]; then
  echo "==> Reusing prebuilt binary from ${PREBUILT_BIN}..."
  cp "${PREBUILT_BIN}" "${APPDIR}/usr/bin/dont-stop-headset"
else
  echo "==> Building binary for AppImage (${DEB_ARCH})..."
  CGO_ENABLED=1 go build -ldflags="-s -w -X dont-stop-headset/internal/version.Version=${VERSION}" \
    -o "${APPDIR}/usr/bin/dont-stop-headset" ./cmd/dont-stop-headset
fi
chmod 0755 "${APPDIR}/usr/bin/dont-stop-headset"

cat > "${APPDIR}/AppRun" <<'EOF'
#!/usr/bin/env bash
HERE="$(dirname "$(readlink -f "$0")")"
exec "${HERE}/usr/bin/dont-stop-headset" "$@"
EOF
chmod 0755 "${APPDIR}/AppRun"

cp "${ROOT_DIR}/packaging/linux/dont-stop-headset.desktop" "${APPDIR}/dont-stop-headset.desktop"
cp "${ROOT_DIR}/packaging/linux/dont-stop-headset.desktop" "${APPDIR}/usr/share/applications/dont-stop-headset.desktop"
cp "${ROOT_DIR}/internal/assets/app_icon_512.png" "${APPDIR}/dont-stop-headset.png"
cp "${ROOT_DIR}/internal/assets/app_icon_512.png" "${APPDIR}/.DirIcon"
cp "${ROOT_DIR}/internal/assets/app_icon_512.png" "${APPDIR}/usr/share/icons/hicolor/512x512/apps/dont-stop-headset.png"

APPIMAGETOOL_BIN="${APPIMAGETOOL:-}"
if [[ -z "${APPIMAGETOOL_BIN}" ]]; then
  if command -v appimagetool >/dev/null 2>&1; then
    APPIMAGETOOL_BIN="$(command -v appimagetool)"
  else
    mkdir -p "${ROOT_DIR}/dist/tools"
    APPIMAGETOOL_BIN="${ROOT_DIR}/dist/tools/appimagetool-${APPIMAGE_ARCH}.AppImage"
    if [[ ! -x "${APPIMAGETOOL_BIN}" ]]; then
      echo "==> Downloading appimagetool (${APPIMAGE_ARCH})..."
      curl -fsSL "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-${APPIMAGE_ARCH}.AppImage" \
        -o "${APPIMAGETOOL_BIN}"
      chmod +x "${APPIMAGETOOL_BIN}"
    fi
  fi
fi

echo "==> Packaging ${OUT_APPIMAGE}..."
APPIMAGE_EXTRACT_AND_RUN=1 ARCH="${APPIMAGE_ARCH}" "${APPIMAGETOOL_BIN}" "${APPDIR}" "${OUT_APPIMAGE}"
echo "==> Built ${OUT_APPIMAGE}"
