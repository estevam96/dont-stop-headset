//go:build darwin

package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func launchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", BundleID+".plist"), nil
}

// IsEnabled reports whether the macOS LaunchAgent plist exists.
func IsEnabled() bool {
	p, err := launchAgentPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// SetEnabled installs or removes the macOS LaunchAgent plist for login autostart.
func SetEnabled(enabled bool) error {
	p, err := launchAgentPath()
	if err != nil {
		return err
	}
	if !enabled {
		err := os.Remove(p)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	exe, err := resolveExecutablePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	content := buildLaunchAgentPlist(exe)
	return os.WriteFile(p, []byte(content), 0o644)
}

func buildLaunchAgentPlist(exePath string) string {
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(exePath))
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<false/>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`, BundleID, escaped.String())
}
