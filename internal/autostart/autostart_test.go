package autostart

import (
	"runtime"
	"strings"
	"testing"
)

func TestResolveExecutablePath(t *testing.T) {
	p, err := resolveExecutablePath()
	if err != nil {
		t.Fatalf("resolveExecutablePath failed: %v", err)
	}
	if strings.TrimSpace(p) == "" {
		t.Fatal("resolveExecutablePath returned empty string")
	}
	t.Logf("GOOS=%s executable=%s", runtime.GOOS, p)
}
