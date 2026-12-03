package audio

import (
	"testing"
)

func TestMalgoPlayer_ListDevicesSmoke(t *testing.T) {
	p := NewMalgoPlayer()
	devices, err := p.ListDevices()
	// Headless CI environments may return an error or an empty slice; ensure no panic and valid entries.
	if err != nil {
		t.Logf("ListDevices returned error (expected on headless systems without audio): %v", err)
		return
	}
	for _, d := range devices {
		if d.Name == "" {
			t.Errorf("got playback device with empty name: %+v", d)
		}
	}
	t.Logf("detected %d playback device(s)", len(devices))
}
