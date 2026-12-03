//go:build darwin

package autostart

import (
	"strings"
	"testing"
)

func TestBuildLaunchAgentPlist(t *testing.T) {
	got := buildLaunchAgentPlist("/Applications/DontStopHeadset.app/Contents/MacOS/dont-stop-headset")
	for _, want := range []string{
		BundleID,
		"/Applications/DontStopHeadset.app/Contents/MacOS/dont-stop-headset",
		"<key>RunAtLoad</key>",
		"<true/>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plist missing %q:\n%s", want, got)
		}
	}
}
