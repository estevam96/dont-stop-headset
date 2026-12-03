package opener

import "testing"

func TestOpenValidation(t *testing.T) {
	if err := OpenPath(""); err == nil {
		t.Fatal("expected error for empty path")
	}
	if err := OpenPath("   "); err == nil {
		t.Fatal("expected error for whitespace path")
	}
	if err := OpenURL(""); err == nil {
		t.Fatal("expected error for empty URL")
	}
	if err := OpenURL("file:///etc/passwd"); err == nil {
		t.Fatal("expected error for file:// URL")
	}
	if err := OpenURL("javascript:alert(1)"); err == nil {
		t.Fatal("expected error for javascript: URL")
	}
	if err := OpenURL("https://"); err == nil {
		t.Fatal("expected error for URL without host")
	}
}
