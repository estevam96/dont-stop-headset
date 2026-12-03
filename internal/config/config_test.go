package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfigValid(t *testing.T) {
	def := DefaultConfig()
	if !def.SkipWhenAudioPlaying {
		t.Fatal("expected SkipWhenAudioPlaying to default to true")
	}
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
		QuietStart:      "25:99",
		QuietEnd:        "bad",
		Language:        "fr-FR",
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
	if got.QuietStart != "23:00" {
		t.Errorf("QuietStart = %q, want 23:00", got.QuietStart)
	}
	if got.QuietEnd != "08:00" {
		t.Errorf("QuietEnd = %q, want 08:00", got.QuietEnd)
	}
	if got.Language != "auto" {
		t.Errorf("Language = %q, want auto", got.Language)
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
		Enabled:              false,
		DeviceName:           "Zeus Pro",
		IntervalSeconds:      360,
		PulseDurationMs:      400,
		FadeMs:               40,
		Mode:                 ModeNoise,
		FrequencyHz:          35,
		GainDB:               -55,
		SampleRate:           44100,
		SkipWhenAudioPlaying: false,
		QuietHoursEnabled:    true,
		QuietStart:           "22:30",
		QuietEnd:             "07:15",
		Language:             "en",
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

	// Legacy config JSON missing new fields should keep defaults (including SkipWhenAudioPlaying=true).
	legacyPath := filepath.Join(t.TempDir(), "legacy.json")
	if err := os.WriteFile(legacyPath, []byte(`{"enabled":true,"interval_seconds":240}`), 0o644); err != nil {
		t.Fatalf("write legacy config: %v", err)
	}
	legacy, err := LoadFromPath(legacyPath)
	if err != nil {
		t.Fatalf("LoadFromPath legacy failed: %v", err)
	}
	if !legacy.SkipWhenAudioPlaying || legacy.QuietStart != "23:00" || legacy.QuietEnd != "08:00" || legacy.Language != "auto" {
		t.Fatalf("unexpected legacy defaults: %+v", legacy)
	}
}
