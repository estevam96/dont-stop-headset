package autostart

import (
	"os"
	"path/filepath"
)

const (
	AppName     = "DontStopHeadset"
	BundleID    = "com.dontstopheadset.app"
	DesktopName = "dont-stop-headset.desktop"
)

func resolveExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err == nil {
		return resolved, nil
	}
	return exe, nil
}
