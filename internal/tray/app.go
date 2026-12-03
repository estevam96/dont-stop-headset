package tray

import (
	"fmt"
	"log/slog"
	"sync"

	"fyne.io/systray"

	"dont-stop-headset/internal/assets"
	"dont-stop-headset/internal/audio"
	"dont-stop-headset/internal/autostart"
	"dont-stop-headset/internal/config"
	"dont-stop-headset/internal/keepalive"
)

const deviceSlotCount = 16

type modeOption struct {
	mode  string
	label string
	item  *systray.MenuItem
}

type gainOption struct {
	gainDB float64
	label  string
	item   *systray.MenuItem
}

type intervalOption struct {
	seconds int
	label   string
	item    *systray.MenuItem
}

// App manages the system tray icon, menu items, and interactions with keepalive.Manager.
type App struct {
	player  audio.Player
	manager *keepalive.Manager
	logger  *slog.Logger

	mu          sync.Mutex
	ready       bool
	cfg         config.Config
	deviceNames [deviceSlotCount]string
	quitCh      chan struct{}
	quitOnce    sync.Once

	mStatus        *systray.MenuItem
	mToggle        *systray.MenuItem
	mSystemDefault *systray.MenuItem
	mDeviceSlots   [deviceSlotCount]*systray.MenuItem
	mAutostart     *systray.MenuItem

	modeOptions     []modeOption
	gainOptions     []gainOption
	intervalOptions []intervalOption
}

// NewApp constructs a tray controller.
func NewApp(player audio.Player, manager *keepalive.Manager, cfg config.Config, logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.Default()
	}
	return &App{
		player:  player,
		manager: manager,
		logger:  logger,
		cfg:     cfg.Validate(),
		quitCh:  make(chan struct{}),
	}
}

// OnReady initializes the system tray icon and menu structure.
func (a *App) OnReady() {
	a.mu.Lock()
	enabled := a.cfg.Enabled
	a.mu.Unlock()

	a.applyIconAndTooltip(enabled)

	a.mStatus = systray.AddMenuItem("Status: Inicializando...", "Estado atual do aplicativo")
	a.mStatus.Disable()

	a.mToggle = systray.AddMenuItemCheckbox("Manter headset ativo", "Habilitar ou pausar pulsos de manutenção", enabled)
	systray.AddSeparator()

	// Output device selection submenu.
	mDevices := systray.AddMenuItem("Dispositivo de saída", "Escolher o fone ou saída de áudio")
	a.mSystemDefault = mDevices.AddSubMenuItemCheckbox("Padrão do sistema", "Usar a saída padrão atual do sistema operacional", false)
	for i := 0; i < deviceSlotCount; i++ {
		slot := mDevices.AddSubMenuItemCheckbox("", "Selecionar dispositivo específico", false)
		slot.Hide()
		a.mDeviceSlots[i] = slot
	}
	mDevices.AddSeparator()
	mRefreshDevices := mDevices.AddSubMenuItem("Atualizar dispositivos", "Buscar headsets conectados novamente")

	// Calibration and signal tuning submenu.
	mCalib := systray.AddMenuItem("Calibração e Sinal", "Ajustar sinal inaudível e testar áudio")
	mPulseNow := mCalib.AddSubMenuItem("Disparar pulso agora (inaudível)", "Envia um pulso de manutenção imediatamente")
	mTestAudible := mCalib.AddSubMenuItem("Testar áudio no fone (audível)", "Toca um tom suave de 440 Hz para confirmar o dispositivo")
	mCalib.AddSeparator()

	mModeMenu := mCalib.AddSubMenuItem("Modo do sinal", "Tipo de onda gerada")
	a.modeOptions = []modeOption{
		{mode: config.ModeSine, label: "Senoide 30 Hz (padrão)"},
		{mode: config.ModeNoise, label: "Ruído suave"},
		{mode: config.ModeSilence, label: "Silêncio ativo"},
	}
	for i := range a.modeOptions {
		a.modeOptions[i].item = mModeMenu.AddSubMenuItemCheckbox(a.modeOptions[i].label, "", false)
	}

	mGainMenu := mCalib.AddSubMenuItem("Intensidade", "Volume do pulso inaudível")
	a.gainOptions = []gainOption{
		{gainDB: -75, label: "-75 dB (muito baixo)"},
		{gainDB: -65, label: "-65 dB (padrão)"},
		{gainDB: -55, label: "-55 dB (médio)"},
		{gainDB: -45, label: "-45 dB (forte)"},
	}
	for i := range a.gainOptions {
		a.gainOptions[i].item = mGainMenu.AddSubMenuItemCheckbox(a.gainOptions[i].label, "", false)
	}

	mIntervalMenu := mCalib.AddSubMenuItem("Intervalo", "Frequência de envio dos pulsos")
	a.intervalOptions = []intervalOption{
		{seconds: 120, label: "2 minutos"},
		{seconds: 240, label: "4 minutos (padrão)"},
		{seconds: 360, label: "6 minutos"},
		{seconds: 480, label: "8 minutos"},
	}
	for i := range a.intervalOptions {
		a.intervalOptions[i].item = mIntervalMenu.AddSubMenuItemCheckbox(a.intervalOptions[i].label, "", false)
	}

	a.mAutostart = systray.AddMenuItemCheckbox("Iniciar com o sistema", "Abrir automaticamente ao iniciar o computador", autostart.IsEnabled())
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Sair", "Encerrar o DontStopHeadset")

	a.syncCalibrationChecks()
	a.refreshDevices()

	a.mu.Lock()
	a.ready = true
	a.mu.Unlock()

	a.UpdateStatus(a.manager.Status())

	// Wire click handlers.
	a.onClick(a.mToggle, a.handleToggle)
	a.onClick(mRefreshDevices, a.refreshDevices)
	a.onClick(mPulseNow, func() {
		if err := a.manager.TriggerPulseNow(); err != nil {
			a.logger.Warn("manual pulse failed", "err", err)
		}
	})
	a.onClick(mTestAudible, func() {
		if err := a.manager.TriggerAudibleTest(); err != nil {
			a.logger.Warn("audible test failed", "err", err)
		}
	})
	a.onClick(a.mSystemDefault, func() { a.selectDevice("") })

	for i := 0; i < deviceSlotCount; i++ {
		idx := i
		a.onClick(a.mDeviceSlots[idx], func() {
			a.mu.Lock()
			name := a.deviceNames[idx]
			a.mu.Unlock()
			if name != "" {
				a.selectDevice(name)
			}
		})
	}

	for i := range a.modeOptions {
		opt := a.modeOptions[i]
		a.onClick(opt.item, func() { a.selectMode(opt.mode) })
	}
	for i := range a.gainOptions {
		opt := a.gainOptions[i]
		a.onClick(opt.item, func() { a.selectGain(opt.gainDB) })
	}
	for i := range a.intervalOptions {
		opt := a.intervalOptions[i]
		a.onClick(opt.item, func() { a.selectInterval(opt.seconds) })
	}

	a.onClick(a.mAutostart, a.handleAutostartToggle)
	a.onClick(mQuit, func() { systray.Quit() })
}

// OnExit cleans up background workers on application quit.
func (a *App) OnExit() {
	a.quitOnce.Do(func() {
		close(a.quitCh)
	})
	a.manager.Stop()
}

// UpdateStatus refreshes the tray status line, icon, and tooltip from keepalive.Status.
func (a *App) UpdateStatus(st keepalive.Status) {
	a.mu.Lock()
	ready := a.ready
	mStatus := a.mStatus
	a.mu.Unlock()
	if !ready || mStatus == nil {
		return
	}

	a.applyIconAndTooltip(st.Enabled)

	var text string
	switch {
	case !st.Enabled:
		text = "Status: Pausado"
	case st.LastResult == "Headset desconectado":
		text = "Status: Headset desconectado"
	case !st.LastPulseAt.IsZero():
		text = fmt.Sprintf("Status: Ativo • Último pulso: %s", st.LastPulseAt.Format("15:04"))
	default:
		text = fmt.Sprintf("Status: %s", st.LastResult)
	}
	mStatus.SetTitle(text)
}

func (a *App) applyIconAndTooltip(enabled bool) {
	if enabled {
		tmpl, reg := assets.TrayActiveIcon()
		systray.SetTemplateIcon(tmpl, reg)
		systray.SetTooltip("DontStopHeadset — Ativo")
	} else {
		tmpl, reg := assets.TrayPausedIcon()
		systray.SetTemplateIcon(tmpl, reg)
		systray.SetTooltip("DontStopHeadset — Pausado")
	}
}

func (a *App) onClick(item *systray.MenuItem, fn func()) {
	go func() {
		for {
			select {
			case <-a.quitCh:
				return
			case _, ok := <-item.ClickedCh:
				if !ok {
					return
				}
				fn()
			}
		}
	}()
}

func (a *App) handleToggle() {
	a.mu.Lock()
	next := !a.cfg.Enabled
	a.cfg.Enabled = next
	cfgCopy := a.cfg
	a.mu.Unlock()

	if next {
		a.mToggle.Check()
	} else {
		a.mToggle.Uncheck()
	}

	a.manager.SetEnabled(next)
	a.persistConfig(cfgCopy)
}

func (a *App) handleAutostartToggle() {
	next := !autostart.IsEnabled()
	if err := autostart.SetEnabled(next); err != nil {
		a.logger.Error("failed to toggle autostart", "enabled", next, "err", err)
		return
	}
	if next {
		a.mAutostart.Check()
	} else {
		a.mAutostart.Uncheck()
	}
}

func (a *App) selectDevice(name string) {
	a.mu.Lock()
	a.cfg.DeviceName = name
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncDeviceChecks()
}

func (a *App) selectMode(mode string) {
	a.mu.Lock()
	a.cfg.Mode = mode
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncCalibrationChecks()
}

func (a *App) selectGain(gainDB float64) {
	a.mu.Lock()
	a.cfg.GainDB = gainDB
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncCalibrationChecks()
}

func (a *App) selectInterval(seconds int) {
	a.mu.Lock()
	a.cfg.IntervalSeconds = seconds
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncCalibrationChecks()
}

func (a *App) refreshDevices() {
	devices, err := a.player.ListDevices()
	if err != nil {
		a.logger.Warn("failed to list audio devices", "err", err)
		return
	}

	a.mu.Lock()
	for i := 0; i < deviceSlotCount; i++ {
		if i < len(devices) {
			d := devices[i]
			a.deviceNames[i] = d.Name
			title := d.Name
			if d.IsDefault {
				title += " (padrão)"
			}
			a.mDeviceSlots[i].SetTitle(title)
			a.mDeviceSlots[i].Show()
		} else {
			a.deviceNames[i] = ""
			a.mDeviceSlots[i].Hide()
		}
	}
	a.mu.Unlock()

	a.syncDeviceChecks()
}

func (a *App) syncDeviceChecks() {
	a.mu.Lock()
	selected := a.cfg.DeviceName
	names := a.deviceNames
	a.mu.Unlock()

	if selected == "" {
		a.mSystemDefault.Check()
	} else {
		a.mSystemDefault.Uncheck()
	}

	for i := 0; i < deviceSlotCount; i++ {
		if names[i] != "" && names[i] == selected {
			a.mDeviceSlots[i].Check()
		} else {
			a.mDeviceSlots[i].Uncheck()
		}
	}
}

func (a *App) syncCalibrationChecks() {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()

	for _, opt := range a.modeOptions {
		if opt.mode == cfg.Mode {
			opt.item.Check()
		} else {
			opt.item.Uncheck()
		}
	}
	for _, opt := range a.gainOptions {
		if opt.gainDB == cfg.GainDB {
			opt.item.Check()
		} else {
			opt.item.Uncheck()
		}
	}
	for _, opt := range a.intervalOptions {
		if opt.seconds == cfg.IntervalSeconds {
			opt.item.Check()
		} else {
			opt.item.Uncheck()
		}
	}
}

func (a *App) persistConfig(cfg config.Config) {
	if err := config.Save(cfg); err != nil {
		a.logger.Error("failed to save config", "err", err)
	}
}
