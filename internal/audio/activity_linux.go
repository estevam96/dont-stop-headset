//go:build linux

package audio

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func isPlaybackActive(_ string) (bool, error) {
	matches, err := filepath.Glob("/proc/asound/card*/pcm*p/sub*/status")
	if err == nil {
		for _, p := range matches {
			data, readErr := os.ReadFile(p)
			if readErr != nil {
				continue
			}
			if isAlsaStatusRunning(string(data)) {
				return true, nil
			}
		}
	}

	pactlPath, err := exec.LookPath("pactl")
	if err != nil {
		return false, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, pactlPath, "list", "sink-inputs").Output()
	if err != nil {
		return false, nil
	}
	return isPactlSinkInputActive(string(out)), nil
}

func isAlsaStatusRunning(content string) bool {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "state:") {
			state := strings.TrimSpace(strings.TrimPrefix(trimmed, "state:"))
			if strings.EqualFold(state, "RUNNING") {
				return true
			}
		}
	}
	return false
}

func isPactlSinkInputActive(output string) bool {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Corked:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "Corked:"))
			if strings.EqualFold(val, "no") {
				return true
			}
		}
	}
	return false
}
