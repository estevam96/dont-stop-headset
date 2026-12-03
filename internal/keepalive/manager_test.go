package keepalive

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"dont-stop-headset/internal/audio"
	"dont-stop-headset/internal/config"
)

type mockPlayer struct {
	mu          sync.Mutex
	devices     []audio.Device
	playCalls   int
	lastDevice  string
	lastBytes   int
	nextErr     error
	playNotify  chan struct{}
}

func (p *mockPlayer) ListDevices() ([]audio.Device, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]audio.Device(nil), p.devices...), nil
}

func (p *mockPlayer) PlayPulse(_ context.Context, deviceName string, _ uint32, pcmBytes []byte) error {
	p.mu.Lock()
	p.playCalls++
	p.lastDevice = deviceName
	p.lastBytes = len(pcmBytes)
	err := p.nextErr
	notify := p.playNotify
	p.mu.Unlock()

	if notify != nil {
		select {
		case notify <- struct{}{}:
		default:
		}
	}
	return err
}

func (p *mockPlayer) calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playCalls
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestManager_TriggerAndToggle(t *testing.T) {
	player := &mockPlayer{playNotify: make(chan struct{}, 10)}
	cfg := config.DefaultConfig()
	cfg.Enabled = false // Disable automatic timer so test controls triggers deterministically.
	cfg.DeviceName = "Redragon Zeus Pro"

	var statusMu sync.Mutex
	var latest Status
	mgr := NewManager(player, cfg, newTestLogger(), func(s Status) {
		statusMu.Lock()
		latest = s
		statusMu.Unlock()
	})
	defer mgr.Stop()

	if err := mgr.TriggerPulseNow(); err != nil {
		t.Fatalf("TriggerPulseNow failed: %v", err)
	}
	if player.calls() != 1 {
		t.Fatalf("playCalls = %d, want 1", player.calls())
	}

	st := mgr.Status()
	if st.PulseCount != 1 || st.LastResult != "Pulso enviado" {
		t.Fatalf("unexpected status after pulse: %+v", st)
	}

	mgr.SetEnabled(true)
	st = mgr.Status()
	if !st.Enabled {
		t.Fatal("expected manager to be enabled")
	}

	mgr.SetEnabled(false)
	st = mgr.Status()
	if st.Enabled || st.LastResult != "Pausado" {
		t.Fatalf("unexpected status after disable: %+v", st)
	}

	statusMu.Lock()
	seen := latest
	statusMu.Unlock()
	if seen.LastResult != "Pausado" {
		t.Fatalf("onChange callback latest = %+v, want Pausado", seen)
	}
}

func TestManager_DisconnectedResilience(t *testing.T) {
	player := &mockPlayer{nextErr: audio.ErrDeviceNotFound}
	cfg := config.DefaultConfig()
	cfg.Enabled = false
	cfg.DeviceName = "Redragon Zeus Pro"

	mgr := NewManager(player, cfg, newTestLogger(), nil)
	defer mgr.Stop()

	err := mgr.TriggerPulseNow()
	if !errors.Is(err, audio.ErrDeviceNotFound) {
		t.Fatalf("TriggerPulseNow err = %v, want ErrDeviceNotFound", err)
	}
	st := mgr.Status()
	if st.LastResult != "Headset desconectado" || st.PulseCount != 0 {
		t.Fatalf("unexpected status on missing device: %+v", st)
	}

	// Simulate headset reconnected.
	player.mu.Lock()
	player.nextErr = nil
	player.mu.Unlock()

	if err := mgr.TriggerPulseNow(); err != nil {
		t.Fatalf("reconnected TriggerPulseNow failed: %v", err)
	}
	st = mgr.Status()
	if st.LastResult != "Pulso enviado" || st.PulseCount != 1 {
		t.Fatalf("unexpected status after reconnect: %+v", st)
	}
}

func TestManager_AudibleTestAndUpdateConfig(t *testing.T) {
	player := &mockPlayer{}
	cfg := config.DefaultConfig()
	cfg.Enabled = false

	mgr := NewManager(player, cfg, newTestLogger(), nil)
	defer mgr.Stop()

	cfg.DeviceName = "Zeus Pro"
	cfg.GainDB = -55
	mgr.UpdateConfig(cfg)

	if err := mgr.TriggerAudibleTest(); err != nil {
		t.Fatalf("TriggerAudibleTest failed: %v", err)
	}
	player.mu.Lock()
	gotDev := player.lastDevice
	gotBytes := player.lastBytes
	player.mu.Unlock()

	if gotDev != "Zeus Pro" {
		t.Fatalf("lastDevice = %q, want %q", gotDev, "Zeus Pro")
	}
	if gotBytes == 0 {
		t.Fatal("expected non-empty audible test PCM bytes")
	}

	// Ensure Stop completes promptly.
	done := make(chan struct{})
	go func() {
		mgr.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop timed out")
	}
}
