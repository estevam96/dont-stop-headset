//go:build !darwin && !windows

package i18n

import (
	"os"
	"strings"
)

func detectSystemLocale() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}
	return ""
}
