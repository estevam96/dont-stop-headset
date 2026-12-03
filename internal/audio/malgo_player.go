package audio

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// MalgoPlayer plays PCM pulses and lists audio devices using miniaudio via malgo.
type MalgoPlayer struct {
	mu sync.Mutex
}

// NewMalgoPlayer returns a new MalgoPlayer instance.
func NewMalgoPlayer() *MalgoPlayer {
	return &MalgoPlayer{}
}

// IsPlaybackActive reports whether OS audio playback is currently running on deviceName (or default output).
func (p *MalgoPlayer) IsPlaybackActive(deviceName string) (bool, error) {
	return isPlaybackActive(deviceName)
}

// ListDevices enumerates available audio playback devices from the OS audio backend.
func (p *MalgoPlayer) ListDevices() ([]Device, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("malgo init context: %w", err)
	}
	defer func() {
		_ = ctx.Uninit()
		ctx.Free()
	}()

	rawDevices, err := ctx.Devices(malgo.Playback)
	if err != nil {
		return nil, fmt.Errorf("malgo list playback devices: %w", err)
	}

	out := make([]Device, 0, len(rawDevices))
	for _, d := range rawDevices {
		out = append(out, Device{
			Name:      d.Name(),
			IsDefault: d.IsDefault != 0,
		})
	}
	return out, nil
}

// PlayPulse initializes a playback stream (targeting deviceName if non-empty),
// plays pcmBytes (interleaved stereo float32 LE), drains briefly, and cleans up.
func (p *MalgoPlayer) PlayPulse(ctx context.Context, deviceName string, sampleRate uint32, pcmBytes []byte) error {
	if len(pcmBytes) == 0 {
		return fmt.Errorf("empty pcm buffer")
	}
	if sampleRate == 0 {
		sampleRate = 48000
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	mctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return fmt.Errorf("malgo init context: %w", err)
	}
	defer func() {
		_ = mctx.Uninit()
		mctx.Free()
	}()

	devCfg := malgo.DefaultDeviceConfig(malgo.Playback)
	devCfg.Playback.Format = malgo.FormatF32
	devCfg.Playback.Channels = 2
	devCfg.SampleRate = sampleRate
	devCfg.Alsa.NoMMap = 1

	var matched malgo.DeviceInfo
	if deviceName != "" {
		rawDevices, err := mctx.Devices(malgo.Playback)
		if err != nil {
			return fmt.Errorf("malgo list playback devices: %w", err)
		}
		var ok bool
		matched, ok = findMatchingDevice(rawDevices, deviceName)
		if !ok {
			return fmt.Errorf("%w: %q", ErrDeviceNotFound, deviceName)
		}
		devCfg.Playback.DeviceID = unsafe.Pointer(&matched.ID[0])
	}

	var offset int
	var doneOnce sync.Once
	doneCh := make(chan struct{})

	callbacks := malgo.DeviceCallbacks{
		Data: func(pOutputSample, _ []byte, _ uint32) {
			if offset < len(pcmBytes) {
				n := copy(pOutputSample, pcmBytes[offset:])
				offset += n
				if n < len(pOutputSample) {
					clear(pOutputSample[n:])
				}
			} else {
				clear(pOutputSample)
			}

			if offset >= len(pcmBytes) {
				doneOnce.Do(func() {
					close(doneCh)
				})
			}
		},
	}

	device, err := malgo.InitDevice(mctx.Context, devCfg, callbacks)
	runtime.KeepAlive(matched)
	if err != nil {
		return fmt.Errorf("malgo init device: %w", err)
	}
	defer device.Uninit()

	if err := device.Start(); err != nil {
		return fmt.Errorf("malgo start device: %w", err)
	}
	defer func() {
		_ = device.Stop()
	}()

	safetyTimer := time.NewTimer(5 * time.Second)
	defer safetyTimer.Stop()

	select {
	case <-doneCh:
		// Wait briefly so the OS/hardware audio ring buffer finishes draining the fade-out tail.
		drainTimer := time.NewTimer(80 * time.Millisecond)
		defer drainTimer.Stop()
		select {
		case <-drainTimer.C:
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-safetyTimer.C:
		return fmt.Errorf("playback timed out waiting for audio callback")
	}
}

func findMatchingDevice(devices []malgo.DeviceInfo, target string) (malgo.DeviceInfo, bool) {
	for _, d := range devices {
		if d.Name() == target {
			return d, true
		}
	}
	lowerTarget := strings.ToLower(strings.TrimSpace(target))
	if lowerTarget == "" {
		return malgo.DeviceInfo{}, false
	}
	for _, d := range devices {
		if strings.Contains(strings.ToLower(d.Name()), lowerTarget) {
			return d, true
		}
	}
	return malgo.DeviceInfo{}, false
}
