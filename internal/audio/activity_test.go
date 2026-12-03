package audio

import "testing"

func TestMalgoPlayer_IsPlaybackActiveSmoke(t *testing.T) {
	p := NewMalgoPlayer()
	var detector PlaybackDetector = p
	active, err := detector.IsPlaybackActive("")
	if err != nil {
		t.Logf("IsPlaybackActive returned error (acceptable on headless CI): %v", err)
		return
	}
	t.Logf("IsPlaybackActive(\"\") = %v", active)
}
