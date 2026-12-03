//go:build !windows

package assets

import _ "embed"

//go:embed tray_active.png
var trayActiveTemplatePNG []byte

//go:embed tray_paused.png
var trayPausedTemplatePNG []byte

//go:embed tray_active_color.png
var trayActiveColorPNG []byte

//go:embed tray_paused_color.png
var trayPausedColorPNG []byte

// TrayActiveIcon returns (templateBytes, regularBytes) for macOS/Linux tray icons.
func TrayActiveIcon() ([]byte, []byte) {
	return trayActiveTemplatePNG, trayActiveColorPNG
}

// TrayPausedIcon returns (templateBytes, regularBytes) for macOS/Linux tray icons.
func TrayPausedIcon() ([]byte, []byte) {
	return trayPausedTemplatePNG, trayPausedColorPNG
}
