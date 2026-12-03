package keepalive

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"dont-stop-headset/internal/audio"
	"dont-stop-headset/internal/config"
	"dont-stop-headset/internal/signal"
)

// StatusCode identifies the live manager state in a language-independent way.
type StatusCode string

const (
	StatusWaiting         StatusCode = "waiting"
	StatusPaused          StatusCode = "paused"
	StatusSnoozed         StatusCode = "snoozed"
	StatusQuietHours      StatusCode = "quiet_hours"
	StatusPulseSent       StatusCode = "pulse_sent"
	StatusSkippedAudio    StatusCode = "skipped_audio"
	StatusAudibleTestSent StatusCode = "audible_test_sent"
	StatusDisconnected    StatusCode = "disconnected"
	StatusAudioError      StatusCode = "audio_error"
)

// Status represents the live state of the keep-alive manager for UI display.
type Status struct {
	Code        StatusCode
	Enabled     bool
	DeviceName  string
	LastPulseAt time.Time
	PausedUntil time.Time
	LastResult  string
	LastError   error
	PulseCount  int
}

// Manager schedules and executes periodic silent/low-amplitude pulses.
type Manager struct {
	player   audio.Player
	detector audio.PlaybackDetector
	logger   *slog.Logger
	onChange func(Status)
	now      func() time.Time

	mu          sync.Mutex
	cfg         config.Config
	status      Status
	pulseBuf    []byte
	pausedUntil time.Time
	wakeDelay   time.Duration
	wakeCh      chan struct{}
	stopOnce    sync.Once
	cancel      context.CancelFunc
	doneCh      chan struct{}
}

// NewManager creates and starts a background keep-alive manager.
func NewManager(player audio.Player, cfg config.Config, logger *slog.Logger, onChange func(Status)) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	cfg = cfg.Validate()

	var detector audio.PlaybackDetector
	if d, ok := player.(audio.PlaybackDetector); ok {
		detector = d
	}

	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		player:   player,
		detector: detector,
		logger:   logger,
		onChange: onChange,
		now:      time.Now,
		cfg:      cfg,
		status: Status{
			Code:       initialCode(cfg.Enabled),
			Enabled:    cfg.Enabled,
			DeviceName: cfg.DeviceName,
			LastResult: initialResult(cfg.Enabled),
		},
		wakeCh: make(chan struct{}, 1),
		cancel: cancel,
		doneCh: make(chan struct{}),
	}
	m.rebuildBufferLocked()

	go m.loop(ctx)
	return m
}

func initialCode(enabled bool) StatusCode {
	if enabled {
		return StatusWaiting
	}
	return StatusPaused
}

func initialResult(enabled bool) string {
	if enabled {
		return "Aguardando primeiro pulso"
	}
	return "Pausado"
}

// SetPlaybackDetector overrides the detector used for SkipWhenAudioPlaying checks.
func (m *Manager) SetPlaybackDetector(detector audio.PlaybackDetector) {
	m.mu.Lock()
	m.detector = detector
	m.mu.Unlock()
}

func (m *Manager) setClock(fn func() time.Time) {
	m.mu.Lock()
	if fn == nil {
		m.now = time.Now
	} else {
		m.now = fn
	}
	m.mu.Unlock()
}

func (m *Manager) currentTime() time.Time {
	m.mu.Lock()
	fn := m.now
	m.mu.Unlock()
	if fn == nil {
		return time.Now()
	}
	return fn()
}

func (m *Manager) currentTimeLocked() time.Time {
	if m.now == nil {
		return time.Now()
	}
	return m.now()
}

func (m *Manager) rebuildBufferLocked() {
	buf, err := signal.GeneratePulseBytes(signal.Params{
		Mode:       m.cfg.Mode,
		Frequency:  m.cfg.FrequencyHz,
		GainDB:     m.cfg.GainDB,
		SampleRate: m.cfg.SampleRate,
		Duration:   time.Duration(m.cfg.PulseDurationMs) * time.Millisecond,
		Fade:       time.Duration(m.cfg.FadeMs) * time.Millisecond,
	})
	if err != nil {
		m.logger.Error("failed to generate pulse buffer", "err", err)
		return
	}
	m.pulseBuf = buf
}

func (m *Manager) notify() {
	if m.onChange == nil {
		return
	}
	st := m.Status()
	m.onChange(st)
}

// Status returns a snapshot of the current manager status.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

// Config returns a snapshot of the current configuration.
func (m *Manager) Config() config.Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

// SetEnabled enables or pauses periodic keep-alive pulses.
func (m *Manager) SetEnabled(enabled bool) {
	m.mu.Lock()
	changed := m.cfg.Enabled != enabled || !m.pausedUntil.IsZero()
	m.cfg.Enabled = enabled
	m.pausedUntil = time.Time{}
	m.status.Enabled = enabled
	m.status.PausedUntil = time.Time{}
	if !enabled {
		m.wakeDelay = 0
		m.status.Code = StatusPaused
		m.status.LastResult = "Pausado"
	} else if changed {
		m.wakeDelay = 2 * time.Second
		m.status.Code = StatusWaiting
		m.status.LastResult = "Ativado"
	}
	m.mu.Unlock()

	if changed {
		m.signalWake()
	}
	m.notify()
}

// PauseFor pauses periodic pulses for duration d and resumes automatically afterwards.
func (m *Manager) PauseFor(d time.Duration) {
	if d <= 0 {
		m.Resume()
		return
	}

	now := m.currentTime()
	until := now.Add(d)

	m.mu.Lock()
	m.cfg.Enabled = true
	m.pausedUntil = until
	m.wakeDelay = 0
	m.status.Enabled = true
	m.status.PausedUntil = until
	m.status.Code = StatusSnoozed
	m.status.LastResult = fmt.Sprintf("Pausado até %s", until.Format("15:04"))
	m.mu.Unlock()

	m.signalWake()
	m.notify()
}

// Resume cancels any active temporary pause, enables keep-alive, and triggers a prompt pulse.
func (m *Manager) Resume() {
	m.mu.Lock()
	m.cfg.Enabled = true
	m.pausedUntil = time.Time{}
	m.wakeDelay = 2 * time.Second
	m.status.Enabled = true
	m.status.PausedUntil = time.Time{}
	m.status.Code = StatusWaiting
	m.status.LastResult = "Ativado"
	m.mu.Unlock()

	m.signalWake()
	m.notify()
}

// UpdateConfig applies new configuration and refreshes the synthesized pulse buffer.
func (m *Manager) UpdateConfig(cfg config.Config) {
	cfg = cfg.Validate()

	m.mu.Lock()
	m.cfg = cfg
	m.status.Enabled = cfg.Enabled
	m.status.DeviceName = cfg.DeviceName
	if !cfg.Enabled {
		m.pausedUntil = time.Time{}
		m.status.PausedUntil = time.Time{}
		m.status.Code = StatusPaused
		m.status.LastResult = "Pausado"
	}
	m.rebuildBufferLocked()
	m.mu.Unlock()

	m.signalWake()
	m.notify()
}

func (m *Manager) signalWake() {
	select {
	case m.wakeCh <- struct{}{}:
	default:
	}
}

// TriggerPulseNow immediately sends a keep-alive pulse using the active configuration.
func (m *Manager) TriggerPulseNow() error {
	return m.fireKeepAlive(context.Background())
}

// TriggerAudibleTest plays a brief audible 440 Hz tone on the configured device to confirm routing.
func (m *Manager) TriggerAudibleTest() error {
	m.mu.Lock()
	deviceName := m.cfg.DeviceName
	sampleRate := m.cfg.SampleRate
	m.mu.Unlock()

	pcm, err := signal.GenerateAudibleTestPulse(sampleRate)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = m.player.PlayPulse(ctx, deviceName, sampleRate, pcm)
	m.recordResult(err, StatusAudibleTestSent, "Teste audível enviado")
	return err
}

// Stop shuts down the background loop and waits for it to exit.
func (m *Manager) Stop() {
	m.stopOnce.Do(func() {
		m.cancel()
		<-m.doneCh
	})
}

func (m *Manager) loop(ctx context.Context) {
	defer close(m.doneCh)

	const startupDelay = 2 * time.Second
	timer := time.NewTimer(startupDelay)
	defer timer.Stop()

	for {
		m.mu.Lock()
		enabled := m.cfg.Enabled
		pausedUntil := m.pausedUntil
		interval := time.Duration(m.cfg.IntervalSeconds) * time.Second
		m.mu.Unlock()

		if !enabled {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-m.wakeCh:
				m.resetAfterWake(timer, startupDelay)
				continue
			}
		}

		if !pausedUntil.IsZero() {
			rem := pausedUntil.Sub(m.currentTime())
			if rem > 0 {
				m.resetTimer(timer, rem)
				select {
				case <-ctx.Done():
					return
				case <-m.wakeCh:
					m.resetAfterWake(timer, interval)
					continue
				case <-timer.C:
					m.mu.Lock()
					if !m.pausedUntil.IsZero() && !m.currentTimeLocked().Before(m.pausedUntil) {
						m.pausedUntil = time.Time{}
						m.status.PausedUntil = time.Time{}
					}
					stillSnoozed := !m.pausedUntil.IsZero()
					stillEnabled := m.cfg.Enabled
					m.mu.Unlock()

					if stillEnabled && !stillSnoozed {
						m.fireScheduledKeepAlive(ctx)
						m.resetTimer(timer, interval)
					}
					continue
				}
			}

			m.mu.Lock()
			m.pausedUntil = time.Time{}
			m.status.PausedUntil = time.Time{}
			stillEnabled := m.cfg.Enabled
			m.mu.Unlock()

			if stillEnabled {
				m.fireScheduledKeepAlive(ctx)
			}
			m.resetTimer(timer, interval)
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-m.wakeCh:
			m.resetAfterWake(timer, interval)
		case <-timer.C:
			m.mu.Lock()
			stillEnabled := m.cfg.Enabled
			snoozed := !m.pausedUntil.IsZero() && m.currentTimeLocked().Before(m.pausedUntil)
			nextInterval := time.Duration(m.cfg.IntervalSeconds) * time.Second
			m.mu.Unlock()

			if stillEnabled && !snoozed {
				m.fireScheduledKeepAlive(ctx)
			}
			m.resetTimer(timer, nextInterval)
		}
	}
}

func (m *Manager) resetAfterWake(timer *time.Timer, fallback time.Duration) {
	m.mu.Lock()
	enabled := m.cfg.Enabled
	pausedUntil := m.pausedUntil
	wakeDelay := m.wakeDelay
	m.wakeDelay = 0
	interval := time.Duration(m.cfg.IntervalSeconds) * time.Second
	m.mu.Unlock()

	if !enabled || !pausedUntil.IsZero() {
		return
	}
	if wakeDelay > 0 {
		m.resetTimer(timer, wakeDelay)
		return
	}
	if fallback > 0 {
		m.resetTimer(timer, fallback)
		return
	}
	m.resetTimer(timer, interval)
}

func (m *Manager) resetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}

func (m *Manager) fireScheduledKeepAlive(ctx context.Context) {
	m.mu.Lock()
	cfg := m.cfg
	detector := m.detector
	m.mu.Unlock()

	if cfg.QuietHoursEnabled && IsInQuietHours(m.currentTime(), cfg.QuietStart, cfg.QuietEnd) {
		m.mu.Lock()
		m.status.LastError = nil
		m.status.Code = StatusQuietHours
		m.status.LastResult = "Horário silencioso"
		m.mu.Unlock()
		m.notify()
		return
	}

	if cfg.SkipWhenAudioPlaying && detector != nil {
		active, err := detector.IsPlaybackActive(cfg.DeviceName)
		if err != nil {
			m.logger.Debug("audio activity check failed; continuing with keep-alive pulse", "err", err)
		} else if active {
			m.mu.Lock()
			m.status.LastError = nil
			m.status.Code = StatusSkippedAudio
			m.status.LastResult = "Áudio ativo (pulso ignorado)"
			m.mu.Unlock()
			m.notify()
			return
		}
	}

	_ = m.fireKeepAlive(ctx)
}

// IsInQuietHours reports whether now falls within [startHHMM, endHHMM), supporting overnight ranges.
func IsInQuietHours(now time.Time, startHHMM, endHHMM string) bool {
	startMin, ok1 := config.ParseHHMM(startHHMM)
	endMin, ok2 := config.ParseHHMM(endHHMM)
	if !ok1 || !ok2 || startMin == endMin {
		return false
	}

	curMin := now.Hour()*60 + now.Minute()
	if startMin < endMin {
		return curMin >= startMin && curMin < endMin
	}
	return curMin >= startMin || curMin < endMin
}

func (m *Manager) fireKeepAlive(parent context.Context) error {
	m.mu.Lock()
	deviceName := m.cfg.DeviceName
	sampleRate := m.cfg.SampleRate
	pcm := m.pulseBuf
	m.mu.Unlock()

	if len(pcm) == 0 {
		return fmt.Errorf("empty pulse buffer")
	}

	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()

	err := m.player.PlayPulse(ctx, deviceName, sampleRate, pcm)
	m.recordResult(err, StatusPulseSent, "Pulso enviado")
	return err
}

func (m *Manager) recordResult(err error, okCode StatusCode, okLabel string) {
	m.mu.Lock()
	m.status.LastError = err
	if err == nil {
		m.status.LastPulseAt = m.now()
		m.status.PulseCount++
		m.status.Code = okCode
		m.status.LastResult = okLabel
	} else if errors.Is(err, audio.ErrDeviceNotFound) {
		m.status.Code = StatusDisconnected
		m.status.LastResult = "Headset desconectado"
		m.logger.Warn("configured headset not found, waiting for reconnection", "device", m.cfg.DeviceName)
	} else {
		m.status.Code = StatusAudioError
		m.status.LastResult = "Erro no áudio"
		m.logger.Error("audio playback failed", "err", err)
	}
	m.mu.Unlock()

	m.notify()
}
