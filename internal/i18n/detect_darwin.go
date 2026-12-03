//go:build darwin

package i18n

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

func detectSystemLocale() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "defaults", "read", "-g", "AppleLocale").Output()
	if err == nil {
		if loc := strings.TrimSpace(string(out)); loc != "" {
			return loc
		}
	}
	return ""
}
