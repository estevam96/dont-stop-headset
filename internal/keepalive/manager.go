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

// Status represents the live state of the keep-alive manager for UI display.
type Status struct {
	Enabled     bool
	DeviceName  string
	LastPulseAt time.Time
	LastResult  string
	LastError   error
	PulseCount  int
}

// Manager schedules and executes periodic silent/low-amplitude pulses.
type Manager struct {
	player   audio.Player
	logger   *slog.Logger
	onChange func(Status)

	mu        sync.Mutex
	cfg       config.Config
	status    Status
	pulseBuf  []byte
	wakeCh    chan struct{}
	stopOnce  sync.Once
	cancel    context.CancelFunc
	doneCh    chan struct{}
}

// NewManager creates and starts a background keep-alive manager.
func NewManager(player audio.Player, cfg config.Config, logger *slog.Logger, onChange func(Status)) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	cfg = cfg.Validate()

	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		player:   player,
		logger:   logger,
		onChange: onChange,
		cfg:      cfg,
		status: Status{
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

func initialResult(enabled bool) string {
	if enabled {
		return "Aguardando primeiro pulso"
	}
	return "Pausado"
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
	changed := m.cfg.Enabled != enabled
	m.cfg.Enabled = enabled
	m.status.Enabled = enabled
	if !enabled {
		m.status.LastResult = "Pausado"
	} else if changed {
		m.status.LastResult = "Ativado"
	}
	m.mu.Unlock()

	if changed {
		m.signalWake()
	}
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
	m.recordResult(err, "Teste audível enviado")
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

	// Fire an initial pulse shortly after startup if enabled.
	const startupDelay = 2 * time.Second
	timer := time.NewTimer(startupDelay)
	defer timer.Stop()

	for {
		m.mu.Lock()
		enabled := m.cfg.Enabled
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
				m.resetTimer(timer, startupDelay)
				continue
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-m.wakeCh:
			m.resetTimer(timer, interval)
		case <-timer.C:
			m.mu.Lock()
			stillEnabled := m.cfg.Enabled
			nextInterval := time.Duration(m.cfg.IntervalSeconds) * time.Second
			m.mu.Unlock()

			if stillEnabled {
				_ = m.fireKeepAlive(ctx)
			}
			m.resetTimer(timer, nextInterval)
		}
	}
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
	m.recordResult(err, "Pulso enviado")
	return err
}

func (m *Manager) recordResult(err error, okLabel string) {
	m.mu.Lock()
	m.status.LastError = err
	if err == nil {
		m.status.LastPulseAt = time.Now()
		m.status.PulseCount++
		m.status.LastResult = okLabel
	} else if errors.Is(err, audio.ErrDeviceNotFound) {
		m.status.LastResult = "Headset desconectado"
		m.logger.Warn("configured headset not found, waiting for reconnection", "device", m.cfg.DeviceName)
	} else {
		m.status.LastResult = "Erro no áudio"
		m.logger.Error("audio playback failed", "err", err)
	}
	m.mu.Unlock()

	m.notify()
}
