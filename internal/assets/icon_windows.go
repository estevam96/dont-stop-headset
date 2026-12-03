//go:build windows

package assets

import _ "embed"

//go:embed tray_active.ico
var trayActiveICO []byte

//go:embed tray_paused.ico
var trayPausedICO []byte

// TrayActiveIcon returns (templateBytes, regularBytes) for Windows tray icons.
func TrayActiveIcon() ([]byte, []byte) {
	return trayActiveICO, trayActiveICO
}

// TrayPausedIcon returns (templateBytes, regularBytes) for Windows tray icons.
func TrayPausedIcon() ([]byte, []byte) {
	return trayPausedICO, trayPausedICO
}
