package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"dont-stop-headset/internal/i18n"
)

const (
	AppDirName     = "dont-stop-headset"
	ConfigFileName = "config.json"

	ModeSine    = "sine"
	ModeNoise   = "noise"
	ModeSilence = "silence"
)

// Config holds persisted user settings for the headset keep-alive app.
type Config struct {
	Enabled              bool    `json:"enabled"`
	DeviceName           string  `json:"device_name"`
	IntervalSeconds      int     `json:"interval_seconds"`
	PulseDurationMs      int     `json:"pulse_duration_ms"`
	FadeMs               int     `json:"fade_ms"`
	Mode                 string  `json:"mode"`
	FrequencyHz          float64 `json:"frequency_hz"`
	GainDB               float64 `json:"gain_db"`
	SampleRate           uint32  `json:"sample_rate"`
	SkipWhenAudioPlaying bool    `json:"skip_when_audio_playing"`
	QuietHoursEnabled    bool    `json:"quiet_hours_enabled"`
	QuietStart           string  `json:"quiet_start"`
	QuietEnd             string  `json:"quiet_end"`
	Language             string  `json:"language"`
}

// DefaultConfig returns safe defaults tuned for the Redragon Zeus Pro (~10m auto-sleep).
func DefaultConfig() Config {
	return Config{
		Enabled:              true,
		DeviceName:           "",
		IntervalSeconds:      240,
		PulseDurationMs:      300,
		FadeMs:               30,
		Mode:                 ModeSine,
		FrequencyHz:          30.0,
		GainDB:               -65.0,
		SampleRate:           48000,
		SkipWhenAudioPlaying: true,
		QuietHoursEnabled:    false,
		QuietStart:           "23:00",
		QuietEnd:             "08:00",
		Language:             i18n.LangAuto,
	}
}

// Validate clamps and normalizes configuration values into safe bounds.
func (c Config) Validate() Config {
	def := DefaultConfig()

	if c.IntervalSeconds < 10 {
		c.IntervalSeconds = 10
	} else if c.IntervalSeconds > 540 {
		c.IntervalSeconds = 540
	}

	if c.PulseDurationMs < 50 {
		c.PulseDurationMs = 50
	} else if c.PulseDurationMs > 3000 {
		c.PulseDurationMs = 3000
	}

	if c.FadeMs < 5 {
		c.FadeMs = 5
	}
	if maxFade := c.PulseDurationMs / 2; c.FadeMs > maxFade {
		c.FadeMs = maxFade
	}

	switch c.Mode {
	case ModeSine, ModeNoise, ModeSilence:
	default:
		c.Mode = def.Mode
	}

	if c.FrequencyHz < 15.0 {
		c.FrequencyHz = 15.0
	} else if c.FrequencyHz > 20000.0 {
		c.FrequencyHz = 20000.0
	}

	if c.GainDB < -100.0 {
		c.GainDB = -100.0
	} else if c.GainDB > -10.0 {
		// Prevent accidentally blasting full-scale audio through headphones.
		c.GainDB = -10.0
	}

	if c.SampleRate != 44100 && c.SampleRate != 48000 {
		c.SampleRate = def.SampleRate
	}

	if !IsValidHHMM(c.QuietStart) {
		c.QuietStart = def.QuietStart
	} else {
		c.QuietStart = strings.TrimSpace(c.QuietStart)
	}
	if !IsValidHHMM(c.QuietEnd) {
		c.QuietEnd = def.QuietEnd
	} else {
		c.QuietEnd = strings.TrimSpace(c.QuietEnd)
	}
	c.Language = i18n.NormalizeLanguage(c.Language)

	return c
}

// IsValidHHMM reports whether s is a valid 24-hour "HH:MM" timestamp.
func IsValidHHMM(s string) bool {
	_, ok := ParseHHMM(s)
	return ok
}

// ParseHHMM parses a "HH:MM" 24-hour string into minutes since midnight.
func ParseHHMM(s string) (int, bool) {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) != 5 || trimmed[2] != ':' {
		return 0, false
	}
	hh, err := strconv.Atoi(trimmed[:2])
	if err != nil || hh < 0 || hh > 23 {
		return 0, false
	}
	mm, err := strconv.Atoi(trimmed[3:])
	if err != nil || mm < 0 || mm > 59 {
		return 0, false
	}
	return hh*60 + mm, true
}

// ConfigDir returns the OS-specific configuration directory for DontStopHeadset.
func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppDirName), nil
}

// ConfigPath returns the default full path to config.json.
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ConfigFileName), nil
}

// Load reads config from the default path, falling back to DefaultConfig if not present.
func Load() (Config, error) {
	p, err := ConfigPath()
	if err != nil {
		return DefaultConfig(), err
	}
	return LoadFromPath(p)
}

// LoadFromPath reads config from a specific file path, returning DefaultConfig if missing.
func LoadFromPath(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return DefaultConfig(), err
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}
	return cfg.Validate(), nil
}

// Save persists config to the default path atomically.
func Save(cfg Config) error {
	p, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveToPath(p, cfg)
}

// SaveToPath persists config to a specific file path using atomic temp-file rename.
func SaveToPath(path string, cfg Config) error {
	cfg = cfg.Validate()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
