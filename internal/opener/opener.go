package opener

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

// OpenPath opens a local directory or file in the OS file manager without blocking.
func OpenPath(path string) error {
	p := strings.TrimSpace(path)
	if p == "" {
		return fmt.Errorf("path cannot be empty")
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", p)
	case "windows":
		cmd = exec.Command("explorer.exe", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	return cmd.Start()
}

// OpenURL opens an HTTP(S) URL in the default browser without blocking.
func OpenURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("unsupported URL scheme or host: %q", rawURL)
	}

	target := u.String()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
