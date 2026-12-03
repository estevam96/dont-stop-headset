package config

import (
	"path/filepath"
	"testing"
)

func TestDefaultConfigValid(t *testing.T) {
	def := DefaultConfig()
	got := def.Validate()
	if got != def {
		t.Fatalf("DefaultConfig().Validate() = %+v, want %+v", got, def)
	}
}

func TestValidateClamping(t *testing.T) {
	raw := Config{
		Enabled:         false,
		DeviceName:      "Redragon",
		IntervalSeconds: 1,
		PulseDurationMs: 40,
		FadeMs:          100,
		Mode:            "unknown",
		FrequencyHz:     2,
		GainDB:          0,
		SampleRate:      12345,
	}

	got := raw.Validate()
	if got.IntervalSeconds != 10 {
		t.Errorf("IntervalSeconds = %d, want 10", got.IntervalSeconds)
	}
	if got.PulseDurationMs != 50 {
		t.Errorf("PulseDurationMs = %d, want 50", got.PulseDurationMs)
	}
	if got.FadeMs != 25 {
		t.Errorf("FadeMs = %d, want 25 (half of 50ms pulse)", got.FadeMs)
	}
	if got.Mode != ModeSine {
		t.Errorf("Mode = %q, want %q", got.Mode, ModeSine)
	}
	if got.FrequencyHz != 15.0 {
		t.Errorf("FrequencyHz = %v, want 15.0", got.FrequencyHz)
	}
	if got.GainDB != -10.0 {
		t.Errorf("GainDB = %v, want -10.0", got.GainDB)
	}
	if got.SampleRate != 48000 {
		t.Errorf("SampleRate = %d, want 48000", got.SampleRate)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")

	// Missing file returns DefaultConfig without error.
	missing, err := LoadFromPath(path)
	if err != nil {
		t.Fatalf("LoadFromPath missing returned error: %v", err)
	}
	if missing != DefaultConfig() {
		t.Fatalf("LoadFromPath missing = %+v, want DefaultConfig", missing)
	}

	want := Config{
		Enabled:         false,
		DeviceName:      "Zeus Pro",
		IntervalSeconds: 360,
		PulseDurationMs: 400,
		FadeMs:          40,
		Mode:            ModeNoise,
		FrequencyHz:     35,
		GainDB:          -55,
		SampleRate:      44100,
	}
	if err := SaveToPath(path, want); err != nil {
		t.Fatalf("SaveToPath failed: %v", err)
	}

	got, err := LoadFromPath(path)
	if err != nil {
		t.Fatalf("LoadFromPath failed: %v", err)
	}
	if got != want {
		t.Fatalf("round trip got %+v, want %+v", got, want)
	}
}
