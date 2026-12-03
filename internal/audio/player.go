package audio

import (
	"context"
	"errors"
)

// ErrDeviceNotFound is returned when the configured target output device is not currently connected.
var ErrDeviceNotFound = errors.New("audio output device not found")

// Device describes an available audio playback device.
type Device struct {
	Name      string
	IsDefault bool
}

// Player lists audio playback devices and plays PCM pulse buffers.
type Player interface {
	ListDevices() ([]Device, error)
	PlayPulse(ctx context.Context, deviceName string, sampleRate uint32, pcmBytes []byte) error
}

// PlaybackDetector reports whether audio playback is currently active on the target or default output device.
type PlaybackDetector interface {
	IsPlaybackActive(deviceName string) (bool, error)
}
