#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
APP_SRC="${ROOT_DIR}/dist/DontStopHeadset.app"
TARGET_DIR="/Applications"

if [[ ! -d "${APP_SRC}" ]]; then
  echo "App bundle not found at ${APP_SRC}. Building first..."
  "${ROOT_DIR}/packaging/macos/build_macos.sh"
fi

if [[ ! -w "${TARGET_DIR}" ]]; then
  TARGET_DIR="${HOME}/Applications"
  mkdir -p "${TARGET_DIR}"
fi

echo "==> Installing DontStopHeadset.app to ${TARGET_DIR}..."
rm -rf "${TARGET_DIR}/DontStopHeadset.app"
cp -R "${APP_SRC}" "${TARGET_DIR}/DontStopHeadset.app"

echo "==> Launching DontStopHeadset..."
open "${TARGET_DIR}/DontStopHeadset.app"
echo "Installed at ${TARGET_DIR}/DontStopHeadset.app"
