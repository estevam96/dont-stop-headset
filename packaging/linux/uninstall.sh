#!/usr/bin/env bash
set -euo pipefail

rm -f "${HOME}/.local/bin/dont-stop-headset"
rm -f "${HOME}/.local/share/icons/hicolor/512x512/apps/dont-stop-headset.png"
rm -f "${HOME}/.local/share/applications/dont-stop-headset.desktop"
rm -f "${HOME}/.config/autostart/dont-stop-headset.desktop"

echo "DontStopHeadset removed."
