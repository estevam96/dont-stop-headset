//go:build !windows

package assets

// TrayActiveIcon returns (templateBytes, regularBytes) for macOS/Linux tray icons.
func TrayActiveIcon() ([]byte, []byte) {
	return trayActiveTemplatePNG, trayActiveColorPNG
}

// TrayPausedIcon returns (templateBytes, regularBytes) for macOS/Linux tray icons.
func TrayPausedIcon() ([]byte, []byte) {
	return trayPausedTemplatePNG, trayPausedColorPNG
}
