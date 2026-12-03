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
	mu           sync.Mutex
	devices      []audio.Device
	playCalls    int
	lastDevice   string
	lastBytes    int
	nextErr      error
	playNotify   chan struct{}
	activeAudio  bool
	activeErr    error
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

func (p *mockPlayer) IsPlaybackActive(_ string) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.activeAudio, p.activeErr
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
	if st.PulseCount != 1 || st.Code != StatusPulseSent {
		t.Fatalf("unexpected status after pulse: %+v", st)
	}

	mgr.SetEnabled(true)
	st = mgr.Status()
	if !st.Enabled || st.Code != StatusWaiting {
		t.Fatalf("expected manager to be enabled/waiting, got %+v", st)
	}

	mgr.SetEnabled(false)
	st = mgr.Status()
	if st.Enabled || st.Code != StatusPaused {
		t.Fatalf("unexpected status after disable: %+v", st)
	}

	statusMu.Lock()
	seen := latest
	statusMu.Unlock()
	if seen.Code != StatusPaused {
		t.Fatalf("onChange callback latest = %+v, want StatusPaused", seen)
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
	if st.Code != StatusDisconnected || st.PulseCount != 0 {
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
	if st.Code != StatusPulseSent || st.PulseCount != 1 {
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

func TestIsInQuietHours(t *testing.T) {
	makeTime := func(hh, mm int) time.Time {
		return time.Date(2026, 12, 3, hh, mm, 0, 0, time.Local)
	}

	// Overnight window 23:00-08:00.
	if !IsInQuietHours(makeTime(23, 0), "23:00", "08:00") {
		t.Fatal("23:00 should be inside 23:00-08:00")
	}
	if !IsInQuietHours(makeTime(2, 30), "23:00", "08:00") {
		t.Fatal("02:30 should be inside 23:00-08:00")
	}
	if IsInQuietHours(makeTime(8, 0), "23:00", "08:00") {
		t.Fatal("08:00 should be outside 23:00-08:00 (end exclusive)")
	}
	if IsInQuietHours(makeTime(15, 0), "23:00", "08:00") {
		t.Fatal("15:00 should be outside 23:00-08:00")
	}

	// Same-day window 13:00-15:00.
	if !IsInQuietHours(makeTime(14, 0), "13:00", "15:00") {
		t.Fatal("14:00 should be inside 13:00-15:00")
	}
	if IsInQuietHours(makeTime(12, 59), "13:00", "15:00") {
		t.Fatal("12:59 should be outside 13:00-15:00")
	}

	// Equal start/end means disabled.
	if IsInQuietHours(makeTime(12, 0), "12:00", "12:00") {
		t.Fatal("equal start and end should return false")
	}
}

func TestManager_SnoozeAndResume(t *testing.T) {
	player := &mockPlayer{playNotify: make(chan struct{}, 10)}
	cfg := config.DefaultConfig()
	cfg.Enabled = false

	mgr := NewManager(player, cfg, newTestLogger(), nil)
	defer mgr.Stop()

	mgr.PauseFor(40 * time.Millisecond)
	st := mgr.Status()
	if st.Code != StatusSnoozed || st.PausedUntil.IsZero() {
		t.Fatalf("expected StatusSnoozed with PausedUntil, got %+v", st)
	}

	select {
	case <-player.playNotify:
	case <-time.After(2 * time.Second):
		t.Fatal("expected snooze expiry to fire keep-alive pulse")
	}

	// Wait briefly for recordResult to update status after PlayPulse returns.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		st = mgr.Status()
		if st.Code == StatusPulseSent && st.PausedUntil.IsZero() {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if st.Code != StatusPulseSent || !st.PausedUntil.IsZero() {
		t.Fatalf("expected StatusPulseSent after snooze expiry, got %+v", st)
	}

	// Snooze again, then Resume manually.
	mgr.PauseFor(1 * time.Hour)
	if mgr.Status().Code != StatusSnoozed {
		t.Fatalf("expected StatusSnoozed, got %+v", mgr.Status())
	}
	mgr.Resume()
	st = mgr.Status()
	if st.Code != StatusWaiting || !st.PausedUntil.IsZero() || !st.Enabled {
		t.Fatalf("expected StatusWaiting after Resume, got %+v", st)
	}
}

func TestManager_QuietHoursAndSkipWhenAudioPlaying(t *testing.T) {
	player := &mockPlayer{activeAudio: true}
	cfg := config.DefaultConfig()
	cfg.Enabled = false
	cfg.SkipWhenAudioPlaying = true
	cfg.QuietHoursEnabled = true
	cfg.QuietStart = "23:00"
	cfg.QuietEnd = "08:00"

	mgr := NewManager(player, cfg, newTestLogger(), nil)
	defer mgr.Stop()

	// 1. Inside quiet hours -> skips scheduled pulse.
	mgr.setClock(func() time.Time {
		return time.Date(2026, 12, 3, 23, 30, 0, 0, time.Local)
	})
	mgr.fireScheduledKeepAlive(context.Background())
	if st := mgr.Status(); st.Code != StatusQuietHours || player.calls() != 0 {
		t.Fatalf("expected StatusQuietHours with 0 calls, got %+v (calls=%d)", st, player.calls())
	}

	// 2. Outside quiet hours, audio playing -> skips scheduled pulse.
	mgr.setClock(func() time.Time {
		return time.Date(2026, 12, 3, 14, 0, 0, 0, time.Local)
	})
	mgr.fireScheduledKeepAlive(context.Background())
	if st := mgr.Status(); st.Code != StatusSkippedAudio || player.calls() != 0 {
		t.Fatalf("expected StatusSkippedAudio with 0 calls, got %+v (calls=%d)", st, player.calls())
	}

	// 3. Manual TriggerPulseNow bypasses skip-when-playing & quiet hours.
	if err := mgr.TriggerPulseNow(); err != nil {
		t.Fatalf("TriggerPulseNow failed: %v", err)
	}
	if player.calls() != 1 || mgr.Status().Code != StatusPulseSent {
		t.Fatalf("expected manual pulse to send, calls=%d status=%+v", player.calls(), mgr.Status())
	}

	// 4. Audio stops playing -> scheduled pulse fires.
	player.mu.Lock()
	player.activeAudio = false
	player.mu.Unlock()
	mgr.fireScheduledKeepAlive(context.Background())
	if player.calls() != 2 || mgr.Status().Code != StatusPulseSent {
		t.Fatalf("expected scheduled pulse when audio idle, calls=%d status=%+v", player.calls(), mgr.Status())
	}
}
