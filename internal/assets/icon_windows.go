//go:build windows

package assets

// TrayActiveIcon returns (templateBytes, regularBytes) for Windows tray icons.
func TrayActiveIcon() ([]byte, []byte) {
	return trayActiveICO, trayActiveICO
}

// TrayPausedIcon returns (templateBytes, regularBytes) for Windows tray icons.
func TrayPausedIcon() ([]byte, []byte) {
	return trayPausedICO, trayPausedICO
}
