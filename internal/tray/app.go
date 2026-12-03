package tray

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"fyne.io/systray"

	"dont-stop-headset/internal/assets"
	"dont-stop-headset/internal/audio"
	"dont-stop-headset/internal/autostart"
	"dont-stop-headset/internal/config"
	"dont-stop-headset/internal/i18n"
	"dont-stop-headset/internal/keepalive"
	"dont-stop-headset/internal/opener"
	"dont-stop-headset/internal/updater"
	"dont-stop-headset/internal/version"
)

const (
	deviceSlotCount     = 16
	deviceRefreshPeriod = 20 * time.Second
)

type modeOption struct {
	mode string
	item *systray.MenuItem
}

type gainOption struct {
	gainDB float64
	item   *systray.MenuItem
}

type intervalOption struct {
	seconds int
	item    *systray.MenuItem
}

type languageOption struct {
	lang string
	item *systray.MenuItem
}

type updateState int

const (
	updateIdle updateState = iota
	updateChecking
	updateAvailable
	updateUpToDate
	updateError
)

// App manages the system tray icon, menu items, and interactions with keepalive.Manager.
type App struct {
	player  audio.Player
	manager *keepalive.Manager
	logger  *slog.Logger
	cfgDir  string
	updater *updater.Checker

	mu               sync.Mutex
	ready            bool
	cfg              config.Config
	lastStatus       keepalive.Status
	lastDevices      []audio.Device
	deviceNames      [deviceSlotCount]string
	updateStatus     updateState
	latestVersion    string
	latestReleaseURL string
	quitCh           chan struct{}
	quitOnce         sync.Once

	mStatus         *systray.MenuItem
	mToggle         *systray.MenuItem
	mSnoozeMenu     *systray.MenuItem
	mSnooze1h       *systray.MenuItem
	mSnooze2h       *systray.MenuItem
	mSnoozeResume   *systray.MenuItem
	mDevicesMenu    *systray.MenuItem
	mSystemDefault  *systray.MenuItem
	mDeviceSlots    [deviceSlotCount]*systray.MenuItem
	mRefreshDevices *systray.MenuItem
	mCalibMenu      *systray.MenuItem
	mPulseNow       *systray.MenuItem
	mTestAudible    *systray.MenuItem
	mSkipAudio      *systray.MenuItem
	mQuietHours     *systray.MenuItem
	mModeMenu       *systray.MenuItem
	mGainMenu       *systray.MenuItem
	mIntervalMenu   *systray.MenuItem
	mLanguageMenu   *systray.MenuItem
	mAutostart      *systray.MenuItem
	mOpenLogs       *systray.MenuItem
	mCheckUpdates   *systray.MenuItem
	mVersion        *systray.MenuItem
	mQuit           *systray.MenuItem

	modeOptions     []modeOption
	gainOptions     []gainOption
	intervalOptions []intervalOption
	languageOptions []languageOption
}

// NewApp constructs a tray controller.
func NewApp(
	player audio.Player,
	manager *keepalive.Manager,
	cfg config.Config,
	logger *slog.Logger,
	cfgDir string,
	upd *updater.Checker,
) *App {
	if logger == nil {
		logger = slog.Default()
	}
	if upd == nil {
		upd = updater.NewChecker()
	}
	validated := cfg.Validate()
	return &App{
		player:  player,
		manager: manager,
		logger:  logger,
		cfgDir:  cfgDir,
		updater: upd,
		cfg:     validated,
		quitCh:  make(chan struct{}),
	}
}

// OnReady initializes the system tray icon and menu structure.
func (a *App) OnReady() {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	cat := i18n.Get(cfg.Language)

	a.applyIconAndTooltip(cfg.Enabled, cat)

	a.mStatus = systray.AddMenuItem(cat.StatusInitializing, cat.StatusTooltip)
	a.mStatus.Disable()

	a.mToggle = systray.AddMenuItemCheckbox(cat.ToggleTitle, cat.ToggleTooltip, cfg.Enabled)

	a.mSnoozeMenu = systray.AddMenuItem(cat.SnoozeMenuTitle, cat.SnoozeMenuTooltip)
	a.mSnooze1h = a.mSnoozeMenu.AddSubMenuItem(cat.Snooze1Hour, "")
	a.mSnooze2h = a.mSnoozeMenu.AddSubMenuItem(cat.Snooze2Hours, "")
	a.mSnoozeResume = a.mSnoozeMenu.AddSubMenuItem(cat.SnoozeResume, "")

	systray.AddSeparator()

	// Output device selection submenu.
	a.mDevicesMenu = systray.AddMenuItem(cat.DevicesMenuTitle, cat.DevicesMenuTooltip)
	a.mSystemDefault = a.mDevicesMenu.AddSubMenuItemCheckbox(cat.SystemDefaultTitle, cat.SystemDefaultTooltip, false)
	for i := 0; i < deviceSlotCount; i++ {
		slot := a.mDevicesMenu.AddSubMenuItemCheckbox("", cat.DeviceSpecificTooltip, false)
		slot.Hide()
		a.mDeviceSlots[i] = slot
	}
	a.mDevicesMenu.AddSeparator()
	a.mRefreshDevices = a.mDevicesMenu.AddSubMenuItem(cat.RefreshDevicesTitle, cat.RefreshDevicesTooltip)

	// Calibration and signal tuning submenu.
	a.mCalibMenu = systray.AddMenuItem(cat.CalibMenuTitle, cat.CalibMenuTooltip)
	a.mPulseNow = a.mCalibMenu.AddSubMenuItem(cat.PulseNowTitle, cat.PulseNowTooltip)
	a.mTestAudible = a.mCalibMenu.AddSubMenuItem(cat.TestAudibleTitle, cat.TestAudibleTooltip)
	a.mCalibMenu.AddSeparator()
	a.mSkipAudio = a.mCalibMenu.AddSubMenuItemCheckbox(cat.SkipAudioPlayingTitle, cat.SkipAudioPlayingTooltip, cfg.SkipWhenAudioPlaying)
	a.mQuietHours = a.mCalibMenu.AddSubMenuItemCheckbox(
		fmt.Sprintf(cat.QuietHoursTitleFmt, cfg.QuietStart, cfg.QuietEnd),
		cat.QuietHoursTooltip,
		cfg.QuietHoursEnabled,
	)

	a.mModeMenu = a.mCalibMenu.AddSubMenuItem(cat.ModeMenuTitle, cat.ModeMenuTooltip)
	a.modeOptions = []modeOption{
		{mode: config.ModeSine, item: a.mModeMenu.AddSubMenuItemCheckbox(cat.ModeSineLabel, "", false)},
		{mode: config.ModeNoise, item: a.mModeMenu.AddSubMenuItemCheckbox(cat.ModeNoiseLabel, "", false)},
		{mode: config.ModeSilence, item: a.mModeMenu.AddSubMenuItemCheckbox(cat.ModeSilenceLabel, "", false)},
	}

	a.mGainMenu = a.mCalibMenu.AddSubMenuItem(cat.GainMenuTitle, cat.GainMenuTooltip)
	a.gainOptions = []gainOption{
		{gainDB: -75, item: a.mGainMenu.AddSubMenuItemCheckbox(cat.Gain75Label, "", false)},
		{gainDB: -65, item: a.mGainMenu.AddSubMenuItemCheckbox(cat.Gain65Label, "", false)},
		{gainDB: -55, item: a.mGainMenu.AddSubMenuItemCheckbox(cat.Gain55Label, "", false)},
		{gainDB: -45, item: a.mGainMenu.AddSubMenuItemCheckbox(cat.Gain45Label, "", false)},
	}

	a.mIntervalMenu = a.mCalibMenu.AddSubMenuItem(cat.IntervalMenuTitle, cat.IntervalMenuTooltip)
	a.intervalOptions = []intervalOption{
		{seconds: 120, item: a.mIntervalMenu.AddSubMenuItemCheckbox(cat.Interval2MinLabel, "", false)},
		{seconds: 240, item: a.mIntervalMenu.AddSubMenuItemCheckbox(cat.Interval4MinLabel, "", false)},
		{seconds: 360, item: a.mIntervalMenu.AddSubMenuItemCheckbox(cat.Interval6MinLabel, "", false)},
		{seconds: 480, item: a.mIntervalMenu.AddSubMenuItemCheckbox(cat.Interval8MinLabel, "", false)},
	}

	// Language selection submenu.
	a.mLanguageMenu = systray.AddMenuItem(cat.LanguageMenuTitle, cat.LanguageMenuTooltip)
	a.languageOptions = []languageOption{
		{lang: i18n.LangAuto, item: a.mLanguageMenu.AddSubMenuItemCheckbox(cat.LanguageAutoLabel, "", false)},
		{lang: i18n.LangPTBR, item: a.mLanguageMenu.AddSubMenuItemCheckbox(cat.LanguagePTBRLabel, "", false)},
		{lang: i18n.LangEN, item: a.mLanguageMenu.AddSubMenuItemCheckbox(cat.LanguageENLabel, "", false)},
	}

	a.mAutostart = systray.AddMenuItemCheckbox(cat.AutostartTitle, cat.AutostartTooltip, autostart.IsEnabled())
	systray.AddSeparator()

	a.mOpenLogs = systray.AddMenuItem(cat.OpenLogsTitle, cat.OpenLogsTooltip)
	a.mCheckUpdates = systray.AddMenuItem(cat.CheckUpdatesTitle, cat.CheckUpdatesTooltip)
	a.mVersion = systray.AddMenuItem(fmt.Sprintf(cat.VersionFmt, version.Display()), "")
	a.mVersion.Disable()
	a.mQuit = systray.AddMenuItem(cat.QuitTitle, cat.QuitTooltip)

	a.syncCalibrationChecks()
	a.syncLanguageChecks()
	a.refreshDevices(true)

	a.mu.Lock()
	a.ready = true
	a.mu.Unlock()

	a.UpdateStatus(a.manager.Status())
	go a.deviceRefreshLoop()

	// Wire click handlers.
	a.onClick(a.mToggle, a.handleToggle)
	a.onClick(a.mSnooze1h, func() { a.manager.PauseFor(1 * time.Hour) })
	a.onClick(a.mSnooze2h, func() { a.manager.PauseFor(2 * time.Hour) })
	a.onClick(a.mSnoozeResume, a.handleResume)
	a.onClick(a.mRefreshDevices, func() { a.refreshDevices(true) })
	a.onClick(a.mPulseNow, func() {
		if err := a.manager.TriggerPulseNow(); err != nil {
			a.logger.Warn("manual pulse failed", "err", err)
		}
	})
	a.onClick(a.mTestAudible, func() {
		if err := a.manager.TriggerAudibleTest(); err != nil {
			a.logger.Warn("audible test failed", "err", err)
		}
	})
	a.onClick(a.mSkipAudio, a.handleToggleSkipAudio)
	a.onClick(a.mQuietHours, a.handleToggleQuietHours)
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
	for i := range a.languageOptions {
		opt := a.languageOptions[i]
		a.onClick(opt.item, func() { a.selectLanguage(opt.lang) })
	}

	a.onClick(a.mAutostart, a.handleAutostartToggle)
	a.onClick(a.mOpenLogs, a.handleOpenLogs)
	a.onClick(a.mCheckUpdates, a.handleCheckUpdates)
	a.onClick(a.mQuit, func() { systray.Quit() })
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
	a.lastStatus = st
	ready := a.ready
	mStatus := a.mStatus
	mToggle := a.mToggle
	cfg := a.cfg
	a.mu.Unlock()
	if !ready || mStatus == nil {
		return
	}

	cat := i18n.Get(cfg.Language)
	activeIcon := isTrayActive(st)
	a.applyIconAndTooltip(activeIcon, cat)

	if mToggle != nil {
		if st.Enabled && st.Code != keepalive.StatusSnoozed {
			mToggle.Check()
		} else {
			mToggle.Uncheck()
		}
	}

	mStatus.SetTitle(formatStatusText(st, cfg, cat))
}

func isTrayActive(st keepalive.Status) bool {
	if !st.Enabled {
		return false
	}
	switch st.Code {
	case keepalive.StatusPaused, keepalive.StatusSnoozed, keepalive.StatusQuietHours:
		return false
	default:
		return true
	}
}

func formatStatusText(st keepalive.Status, cfg config.Config, cat i18n.Catalog) string {
	switch st.Code {
	case keepalive.StatusPaused:
		return cat.StatusPaused
	case keepalive.StatusSnoozed:
		if !st.PausedUntil.IsZero() {
			return fmt.Sprintf(cat.StatusSnoozedFmt, st.PausedUntil.Local().Format("15:04"))
		}
		return cat.StatusPaused
	case keepalive.StatusQuietHours:
		return fmt.Sprintf(cat.StatusQuietHoursFmt, cfg.QuietStart, cfg.QuietEnd)
	case keepalive.StatusDisconnected:
		return cat.StatusDisconnected
	case keepalive.StatusAudioError:
		return cat.StatusAudioError
	case keepalive.StatusSkippedAudio:
		return cat.StatusSkippedAudio
	case keepalive.StatusPulseSent, keepalive.StatusAudibleTestSent:
		if !st.LastPulseAt.IsZero() {
			return fmt.Sprintf(cat.StatusActivePulseFmt, st.LastPulseAt.Local().Format("15:04"))
		}
		return cat.StatusActive
	default:
		if !st.Enabled {
			return cat.StatusPaused
		}
		return cat.StatusWaiting
	}
}

func (a *App) applyIconAndTooltip(active bool, cat i18n.Catalog) {
	if active {
		tmpl, reg := assets.TrayActiveIcon()
		systray.SetTemplateIcon(tmpl, reg)
		systray.SetTooltip(cat.TooltipActive)
	} else {
		tmpl, reg := assets.TrayPausedIcon()
		systray.SetTemplateIcon(tmpl, reg)
		systray.SetTooltip(cat.TooltipPaused)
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

func (a *App) deviceRefreshLoop() {
	ticker := time.NewTicker(deviceRefreshPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-a.quitCh:
			return
		case <-ticker.C:
			a.refreshDevices(false)
		}
	}
}

func (a *App) handleToggle() {
	a.mu.Lock()
	next := !a.cfg.Enabled || a.lastStatus.Code == keepalive.StatusSnoozed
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

func (a *App) handleResume() {
	a.mu.Lock()
	a.cfg.Enabled = true
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.Resume()
	a.persistConfig(cfgCopy)
}

func (a *App) handleToggleSkipAudio() {
	a.mu.Lock()
	next := !a.cfg.SkipWhenAudioPlaying
	a.cfg.SkipWhenAudioPlaying = next
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncCalibrationChecks()
}

func (a *App) handleToggleQuietHours() {
	a.mu.Lock()
	next := !a.cfg.QuietHoursEnabled
	a.cfg.QuietHoursEnabled = next
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncCalibrationChecks()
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

func (a *App) handleOpenLogs() {
	if a.cfgDir == "" {
		return
	}
	if err := opener.OpenPath(a.cfgDir); err != nil {
		a.logger.Warn("failed to open logs directory", "dir", a.cfgDir, "err", err)
	}
}

func (a *App) handleCheckUpdates() {
	a.mu.Lock()
	if a.updateStatus == updateAvailable && a.latestReleaseURL != "" {
		releaseURL := a.latestReleaseURL
		a.mu.Unlock()
		if err := opener.OpenURL(releaseURL); err != nil {
			a.logger.Warn("failed to open release URL", "url", releaseURL, "err", err)
		}
		return
	}
	if a.updateStatus == updateChecking {
		a.mu.Unlock()
		return
	}
	a.updateStatus = updateChecking
	lang := a.cfg.Language
	a.mu.Unlock()

	cat := i18n.Get(lang)
	a.mCheckUpdates.SetTitle(cat.CheckingUpdatesTitle)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		res, err := a.updater.Check(ctx, version.Version)

		a.mu.Lock()
		currentLang := a.cfg.Language
		if err != nil {
			a.logger.Warn("update check failed", "err", err)
			a.updateStatus = updateError
		} else if res.UpdateAvailable {
			a.updateStatus = updateAvailable
			a.latestVersion = res.LatestVersion
			a.latestReleaseURL = res.ReleaseURL
		} else {
			a.updateStatus = updateUpToDate
			a.latestVersion = res.LatestVersion
			a.latestReleaseURL = ""
		}
		a.mu.Unlock()

		a.refreshUpdateItem(i18n.Get(currentLang))
	}()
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

func (a *App) selectLanguage(lang string) {
	norm := i18n.NormalizeLanguage(lang)
	a.mu.Lock()
	a.cfg.Language = norm
	cfgCopy := a.cfg
	a.mu.Unlock()

	a.manager.UpdateConfig(cfgCopy)
	a.persistConfig(cfgCopy)
	a.syncLanguageChecks()
	a.applyTranslations()
}

func (a *App) refreshDevices(force bool) {
	devices, err := a.player.ListDevices()
	if err != nil {
		a.logger.Warn("failed to list audio devices", "err", err)
		return
	}

	a.mu.Lock()
	if !force && slices.Equal(a.lastDevices, devices) {
		a.mu.Unlock()
		return
	}
	a.lastDevices = slices.Clone(devices)
	lang := a.cfg.Language
	a.mu.Unlock()

	a.renderDeviceSlots(devices, i18n.Get(lang))
	a.syncDeviceChecks()
}

func (a *App) renderDeviceSlots(devices []audio.Device, cat i18n.Catalog) {
	a.mu.Lock()
	for i := 0; i < deviceSlotCount; i++ {
		if i < len(devices) {
			d := devices[i]
			a.deviceNames[i] = d.Name
			title := d.Name
			if d.IsDefault {
				title += " " + cat.DeviceDefaultSuffix
			}
			a.mDeviceSlots[i].SetTitle(title)
			a.mDeviceSlots[i].SetTooltip(cat.DeviceSpecificTooltip)
			a.mDeviceSlots[i].Show()
		} else {
			a.deviceNames[i] = ""
			a.mDeviceSlots[i].Hide()
		}
	}
	a.mu.Unlock()
}

func (a *App) applyTranslations() {
	a.mu.Lock()
	cfg := a.cfg
	devices := slices.Clone(a.lastDevices)
	st := a.lastStatus
	a.mu.Unlock()

	cat := i18n.Get(cfg.Language)

	a.mStatus.SetTooltip(cat.StatusTooltip)
	a.mToggle.SetTitle(cat.ToggleTitle)
	a.mToggle.SetTooltip(cat.ToggleTooltip)

	a.mSnoozeMenu.SetTitle(cat.SnoozeMenuTitle)
	a.mSnoozeMenu.SetTooltip(cat.SnoozeMenuTooltip)
	a.mSnooze1h.SetTitle(cat.Snooze1Hour)
	a.mSnooze2h.SetTitle(cat.Snooze2Hours)
	a.mSnoozeResume.SetTitle(cat.SnoozeResume)

	a.mDevicesMenu.SetTitle(cat.DevicesMenuTitle)
	a.mDevicesMenu.SetTooltip(cat.DevicesMenuTooltip)
	a.mSystemDefault.SetTitle(cat.SystemDefaultTitle)
	a.mSystemDefault.SetTooltip(cat.SystemDefaultTooltip)
	a.mRefreshDevices.SetTitle(cat.RefreshDevicesTitle)
	a.mRefreshDevices.SetTooltip(cat.RefreshDevicesTooltip)
	a.renderDeviceSlots(devices, cat)

	a.mCalibMenu.SetTitle(cat.CalibMenuTitle)
	a.mCalibMenu.SetTooltip(cat.CalibMenuTooltip)
	a.mPulseNow.SetTitle(cat.PulseNowTitle)
	a.mPulseNow.SetTooltip(cat.PulseNowTooltip)
	a.mTestAudible.SetTitle(cat.TestAudibleTitle)
	a.mTestAudible.SetTooltip(cat.TestAudibleTooltip)
	a.mSkipAudio.SetTitle(cat.SkipAudioPlayingTitle)
	a.mSkipAudio.SetTooltip(cat.SkipAudioPlayingTooltip)
	a.mQuietHours.SetTitle(fmt.Sprintf(cat.QuietHoursTitleFmt, cfg.QuietStart, cfg.QuietEnd))
	a.mQuietHours.SetTooltip(cat.QuietHoursTooltip)

	a.mModeMenu.SetTitle(cat.ModeMenuTitle)
	a.mModeMenu.SetTooltip(cat.ModeMenuTooltip)
	for _, opt := range a.modeOptions {
		switch opt.mode {
		case config.ModeSine:
			opt.item.SetTitle(cat.ModeSineLabel)
		case config.ModeNoise:
			opt.item.SetTitle(cat.ModeNoiseLabel)
		case config.ModeSilence:
			opt.item.SetTitle(cat.ModeSilenceLabel)
		}
	}

	a.mGainMenu.SetTitle(cat.GainMenuTitle)
	a.mGainMenu.SetTooltip(cat.GainMenuTooltip)
	for _, opt := range a.gainOptions {
		switch opt.gainDB {
		case -75:
			opt.item.SetTitle(cat.Gain75Label)
		case -65:
			opt.item.SetTitle(cat.Gain65Label)
		case -55:
			opt.item.SetTitle(cat.Gain55Label)
		case -45:
			opt.item.SetTitle(cat.Gain45Label)
		}
	}

	a.mIntervalMenu.SetTitle(cat.IntervalMenuTitle)
	a.mIntervalMenu.SetTooltip(cat.IntervalMenuTooltip)
	for _, opt := range a.intervalOptions {
		switch opt.seconds {
		case 120:
			opt.item.SetTitle(cat.Interval2MinLabel)
		case 240:
			opt.item.SetTitle(cat.Interval4MinLabel)
		case 360:
			opt.item.SetTitle(cat.Interval6MinLabel)
		case 480:
			opt.item.SetTitle(cat.Interval8MinLabel)
		}
	}

	a.mLanguageMenu.SetTitle(cat.LanguageMenuTitle)
	a.mLanguageMenu.SetTooltip(cat.LanguageMenuTooltip)
	for _, opt := range a.languageOptions {
		switch opt.lang {
		case i18n.LangAuto:
			opt.item.SetTitle(cat.LanguageAutoLabel)
		case i18n.LangPTBR:
			opt.item.SetTitle(cat.LanguagePTBRLabel)
		case i18n.LangEN:
			opt.item.SetTitle(cat.LanguageENLabel)
		}
	}

	a.mAutostart.SetTitle(cat.AutostartTitle)
	a.mAutostart.SetTooltip(cat.AutostartTooltip)
	a.mOpenLogs.SetTitle(cat.OpenLogsTitle)
	a.mOpenLogs.SetTooltip(cat.OpenLogsTooltip)
	a.mCheckUpdates.SetTooltip(cat.CheckUpdatesTooltip)
	a.refreshUpdateItem(cat)
	a.mVersion.SetTitle(fmt.Sprintf(cat.VersionFmt, version.Display()))
	a.mQuit.SetTitle(cat.QuitTitle)
	a.mQuit.SetTooltip(cat.QuitTooltip)

	a.UpdateStatus(st)
}

func (a *App) refreshUpdateItem(cat i18n.Catalog) {
	a.mu.Lock()
	st := a.updateStatus
	latest := a.latestVersion
	a.mu.Unlock()

	switch st {
	case updateChecking:
		a.mCheckUpdates.SetTitle(cat.CheckingUpdatesTitle)
	case updateAvailable:
		a.mCheckUpdates.SetTitle(fmt.Sprintf(cat.UpdateAvailableFmt, latest))
	case updateUpToDate:
		a.mCheckUpdates.SetTitle(fmt.Sprintf(cat.UpToDateFmt, latest))
	case updateError:
		a.mCheckUpdates.SetTitle(cat.UpdateCheckErrorTitle)
	default:
		a.mCheckUpdates.SetTitle(cat.CheckUpdatesTitle)
	}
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

	if cfg.SkipWhenAudioPlaying {
		a.mSkipAudio.Check()
	} else {
		a.mSkipAudio.Uncheck()
	}
	if cfg.QuietHoursEnabled {
		a.mQuietHours.Check()
	} else {
		a.mQuietHours.Uncheck()
	}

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

func (a *App) syncLanguageChecks() {
	a.mu.Lock()
	lang := a.cfg.Language
	a.mu.Unlock()

	for _, opt := range a.languageOptions {
		if opt.lang == lang {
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
