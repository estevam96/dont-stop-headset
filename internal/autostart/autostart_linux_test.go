//go:build linux

package autostart

import (
	"strings"
	"testing"
)

func TestBuildDesktopEntry(t *testing.T) {
	got := buildDesktopEntry("/home/user/.local/bin/dont-stop-headset")
	if !strings.Contains(got, "Exec=/home/user/.local/bin/dont-stop-headset") {
		t.Fatalf("unexpected desktop entry:\n%s", got)
	}
	quoted := buildDesktopEntry("/opt/My App/dont-stop-headset")
	if !strings.Contains(quoted, `Exec="/opt/My App/dont-stop-headset"`) {
		t.Fatalf("expected quoted Exec path:\n%s", quoted)
	}
}
