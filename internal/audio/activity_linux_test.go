//go:build linux

package audio

import "testing"

func TestLinuxAudioActivityParsers(t *testing.T) {
	if !isAlsaStatusRunning("state: RUNNING\nowner_pid   : 1234\n") {
		t.Fatal("expected RUNNING ALSA status to be active")
	}
	if isAlsaStatusRunning("closed\n") {
		t.Fatal("expected closed ALSA status to be inactive")
	}
	if !isPactlSinkInputActive("Sink Input #42\n\tCorked: no\n") {
		t.Fatal("expected Corked: no sink input to be active")
	}
	if isPactlSinkInputActive("Sink Input #42\n\tCorked: yes\n") {
		t.Fatal("expected Corked: yes sink input to be inactive")
	}
}
