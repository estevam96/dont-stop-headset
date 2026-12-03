//go:build linux

package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func desktopEntryPath() (string, error) {
	cfgDir := os.Getenv("XDG_CONFIG_HOME")
	if cfgDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cfgDir = filepath.Join(home, ".config")
	}
	return filepath.Join(cfgDir, "autostart", DesktopName), nil
}

// IsEnabled reports whether the XDG autostart .desktop entry exists.
func IsEnabled() bool {
	p, err := desktopEntryPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// SetEnabled creates or removes the XDG autostart .desktop entry.
func SetEnabled(enabled bool) error {
	p, err := desktopEntryPath()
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
	return os.WriteFile(p, []byte(buildDesktopEntry(exe)), 0o644)
}

func buildDesktopEntry(exePath string) string {
	quoted := exePath
	if strings.ContainsAny(exePath, " \t\"\\") {
		escaped := strings.ReplaceAll(exePath, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		quoted = `"` + escaped + `"`
	}
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=DontStopHeadset
Comment=Mantém headsets sem fio ativos evitando desligamento automático
Exec=%s
Terminal=false
Categories=AudioVideo;Utility;
X-GNOME-Autostart-enabled=true
`, quoted)
}
