package i18n

import "strings"

const (
	LangAuto = "auto"
	LangPTBR = "pt-BR"
	LangEN   = "en"
)

// Catalog holds all localized strings displayed in the system tray UI.
type Catalog struct {
	TooltipActive string
	TooltipPaused string

	StatusInitializing   string
	StatusWaiting        string
	StatusPaused         string
	StatusSnoozedFmt     string // expects HH:MM
	StatusQuietHoursFmt  string // expects HH:MM-HH:MM
	StatusActivePulseFmt string // expects HH:MM
	StatusActive         string
	StatusSkippedAudio   string
	StatusDisconnected   string
	StatusAudioError     string

	StatusTooltip string

	ToggleTitle   string
	ToggleTooltip string

	SnoozeMenuTitle    string
	SnoozeMenuTooltip  string
	Snooze1Hour        string
	Snooze2Hours       string
	SnoozeResume       string

	DevicesMenuTitle      string
	DevicesMenuTooltip    string
	SystemDefaultTitle    string
	SystemDefaultTooltip  string
	DeviceDefaultSuffix   string
	DeviceSpecificTooltip string
	RefreshDevicesTitle   string
	RefreshDevicesTooltip string

	CalibMenuTitle     string
	CalibMenuTooltip   string
	PulseNowTitle      string
	PulseNowTooltip    string
	TestAudibleTitle   string
	TestAudibleTooltip string

	SkipAudioPlayingTitle   string
	SkipAudioPlayingTooltip string
	QuietHoursTitleFmt      string // expects start, end
	QuietHoursTooltip       string

	ModeMenuTitle    string
	ModeMenuTooltip  string
	ModeSineLabel    string
	ModeNoiseLabel   string
	ModeSilenceLabel string

	GainMenuTitle    string
	GainMenuTooltip  string
	Gain75Label      string
	Gain65Label      string
	Gain55Label      string
	Gain45Label      string

	IntervalMenuTitle  string
	IntervalMenuTooltip string
	Interval2MinLabel  string
	Interval4MinLabel  string
	Interval6MinLabel  string
	Interval8MinLabel  string

	LanguageMenuTitle   string
	LanguageMenuTooltip string
	LanguageAutoLabel   string
	LanguagePTBRLabel   string
	LanguageENLabel     string

	AutostartTitle   string
	AutostartTooltip string

	OpenLogsTitle   string
	OpenLogsTooltip string

	CheckUpdatesTitle     string
	CheckUpdatesTooltip   string
	CheckingUpdatesTitle  string
	UpdateAvailableFmt    string // expects version string
	UpToDateFmt           string // expects version string
	UpdateCheckErrorTitle string

	VersionFmt  string // expects version string
	QuitTitle   string
	QuitTooltip string
}

var ptBRCatalog = Catalog{
	TooltipActive: "DontStopHeadset — Ativo",
	TooltipPaused: "DontStopHeadset — Pausado",

	StatusInitializing:   "Status: Inicializando...",
	StatusWaiting:        "Status: Aguardando primeiro pulso",
	StatusPaused:         "Status: Pausado",
	StatusSnoozedFmt:     "Status: Pausado até %s",
	StatusQuietHoursFmt:  "Status: Horário silencioso (%s–%s)",
	StatusActivePulseFmt: "Status: Ativo • Último pulso: %s",
	StatusActive:         "Status: Ativo",
	StatusSkippedAudio:   "Status: Ativo (áudio em reprodução)",
	StatusDisconnected:   "Status: Headset desconectado",
	StatusAudioError:     "Status: Erro no áudio",

	StatusTooltip: "Estado atual do aplicativo",

	ToggleTitle:   "Manter headset ativo",
	ToggleTooltip: "Habilitar ou pausar pulsos de manutenção",

	SnoozeMenuTitle:   "Pausar temporariamente",
	SnoozeMenuTooltip: "Pausa os pulsos e retoma automaticamente",
	Snooze1Hour:       "Por 1 hora",
	Snooze2Hours:      "Por 2 horas",
	SnoozeResume:      "Retomar agora",

	DevicesMenuTitle:      "Dispositivo de saída",
	DevicesMenuTooltip:    "Escolher o fone ou saída de áudio",
	SystemDefaultTitle:    "Padrão do sistema",
	SystemDefaultTooltip:  "Usar a saída padrão atual do sistema operacional",
	DeviceDefaultSuffix:   "(padrão)",
	DeviceSpecificTooltip: "Selecionar dispositivo específico",
	RefreshDevicesTitle:   "Atualizar dispositivos",
	RefreshDevicesTooltip: "Buscar headsets conectados novamente",

	CalibMenuTitle:     "Calibração e Sinal",
	CalibMenuTooltip:   "Ajustar sinal inaudível e testar áudio",
	PulseNowTitle:      "Disparar pulso agora (inaudível)",
	PulseNowTooltip:    "Envia um pulso de manutenção imediatamente",
	TestAudibleTitle:   "Testar áudio no fone (audível)",
	TestAudibleTooltip: "Toca um tom suave de 440 Hz para confirmar o dispositivo",

	SkipAudioPlayingTitle:   "Pular se houver áudio tocando",
	SkipAudioPlayingTooltip: "Evita enviar pulso enquanto você ouve música ou está em chamada",
	QuietHoursTitleFmt:      "Horário silencioso (%s–%s)",
	QuietHoursTooltip:       "Não envia pulsos automáticos durante este intervalo",

	ModeMenuTitle:    "Modo do sinal",
	ModeMenuTooltip:  "Tipo de onda gerada",
	ModeSineLabel:    "Senoide 30 Hz (padrão)",
	ModeNoiseLabel:   "Ruído suave",
	ModeSilenceLabel: "Silêncio ativo",

	GainMenuTitle:   "Intensidade",
	GainMenuTooltip: "Volume do pulso inaudível",
	Gain75Label:     "-75 dB (muito baixo)",
	Gain65Label:     "-65 dB (padrão)",
	Gain55Label:     "-55 dB (médio)",
	Gain45Label:     "-45 dB (forte)",

	IntervalMenuTitle:   "Intervalo",
	IntervalMenuTooltip: "Frequência de envio dos pulsos",
	Interval2MinLabel:   "2 minutos",
	Interval4MinLabel:   "4 minutos (padrão)",
	Interval6MinLabel:   "6 minutos",
	Interval8MinLabel:   "8 minutos",

	LanguageMenuTitle:   "Idioma / Language",
	LanguageMenuTooltip: "Selecionar idioma da interface",
	LanguageAutoLabel:   "Automático (SO)",
	LanguagePTBRLabel:   "Português (BR)",
	LanguageENLabel:     "English",

	AutostartTitle:   "Iniciar com o sistema",
	AutostartTooltip: "Abrir automaticamente ao iniciar o computador",

	OpenLogsTitle:   "Abrir pasta de logs",
	OpenLogsTooltip: "Abre o diretório com app.log e config.json",

	CheckUpdatesTitle:     "Verificar atualizações",
	CheckUpdatesTooltip:   "Consultar nova versão no GitHub Releases",
	CheckingUpdatesTitle:  "Verificando atualizações...",
	UpdateAvailableFmt:    "Nova versão: %s — abrir download",
	UpToDateFmt:           "Atualizado (%s)",
	UpdateCheckErrorTitle: "Falha ao verificar atualizações",

	VersionFmt:  "Versão %s",
	QuitTitle:   "Sair",
	QuitTooltip: "Encerrar o DontStopHeadset",
}

var enCatalog = Catalog{
	TooltipActive: "DontStopHeadset — Active",
	TooltipPaused: "DontStopHeadset — Paused",

	StatusInitializing:   "Status: Initializing...",
	StatusWaiting:        "Status: Waiting for first pulse",
	StatusPaused:         "Status: Paused",
	StatusSnoozedFmt:     "Status: Paused until %s",
	StatusQuietHoursFmt:  "Status: Quiet hours (%s–%s)",
	StatusActivePulseFmt: "Status: Active • Last pulse: %s",
	StatusActive:         "Status: Active",
	StatusSkippedAudio:   "Status: Active (audio playing)",
	StatusDisconnected:   "Status: Headset disconnected",
	StatusAudioError:     "Status: Audio error",

	StatusTooltip: "Current application state",

	ToggleTitle:   "Keep headset awake",
	ToggleTooltip: "Enable or pause keep-alive pulses",

	SnoozeMenuTitle:   "Pause temporarily",
	SnoozeMenuTooltip: "Pause pulses and resume automatically",
	Snooze1Hour:       "For 1 hour",
	Snooze2Hours:      "For 2 hours",
	SnoozeResume:      "Resume now",

	DevicesMenuTitle:      "Output device",
	DevicesMenuTooltip:    "Choose headset or audio output",
	SystemDefaultTitle:    "System default",
	SystemDefaultTooltip:  "Use the operating system's default output device",
	DeviceDefaultSuffix:   "(default)",
	DeviceSpecificTooltip: "Select specific device",
	RefreshDevicesTitle:   "Refresh devices",
	RefreshDevicesTooltip: "Scan for connected headsets again",

	CalibMenuTitle:     "Calibration & Signal",
	CalibMenuTooltip:   "Adjust inaudible signal and test audio",
	PulseNowTitle:      "Trigger pulse now (inaudible)",
	PulseNowTooltip:    "Send a keep-alive pulse immediately",
	TestAudibleTitle:   "Test headset audio (audible)",
	TestAudibleTooltip: "Play a gentle 440 Hz tone to confirm routing",

	SkipAudioPlayingTitle:   "Skip when audio is playing",
	SkipAudioPlayingTooltip: "Skip pulses while music, games, or calls are playing",
	QuietHoursTitleFmt:      "Quiet hours (%s–%s)",
	QuietHoursTooltip:       "Pause automatic pulses during this window",

	ModeMenuTitle:    "Signal mode",
	ModeMenuTooltip:  "Generated waveform type",
	ModeSineLabel:    "30 Hz sine (default)",
	ModeNoiseLabel:   "Soft noise",
	ModeSilenceLabel: "Active silence",

	GainMenuTitle:   "Intensity",
	GainMenuTooltip: "Inaudible pulse level",
	Gain75Label:     "-75 dB (very low)",
	Gain65Label:     "-65 dB (default)",
	Gain55Label:     "-55 dB (medium)",
	Gain45Label:     "-45 dB (strong)",

	IntervalMenuTitle:   "Interval",
	IntervalMenuTooltip: "How often pulses are sent",
	Interval2MinLabel:   "2 minutes",
	Interval4MinLabel:   "4 minutes (default)",
	Interval6MinLabel:   "6 minutes",
	Interval8MinLabel:   "8 minutes",

	LanguageMenuTitle:   "Idioma / Language",
	LanguageMenuTooltip: "Choose interface language",
	LanguageAutoLabel:   "Automatic (OS)",
	LanguagePTBRLabel:   "Português (BR)",
	LanguageENLabel:     "English",

	AutostartTitle:   "Start with system",
	AutostartTooltip: "Launch automatically on login",

	OpenLogsTitle:   "Open logs folder",
	OpenLogsTooltip: "Open directory containing app.log and config.json",

	CheckUpdatesTitle:     "Check for updates",
	CheckUpdatesTooltip:   "Check GitHub Releases for a newer version",
	CheckingUpdatesTitle:  "Checking for updates...",
	UpdateAvailableFmt:    "New version: %s — open download",
	UpToDateFmt:           "Up to date (%s)",
	UpdateCheckErrorTitle: "Update check failed",

	VersionFmt:  "Version %s",
	QuitTitle:   "Quit",
	QuitTooltip: "Exit DontStopHeadset",
}

// NormalizeLanguage normalizes a configured language setting into a supported value.
func NormalizeLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "pt-br", "pt_br", "pt":
		return LangPTBR
	case "en", "en-us", "en_us", "en-gb", "en_gb":
		return LangEN
	default:
		return LangAuto
	}
}

// ResolveLanguage resolves LangAuto to either LangPTBR or LangEN using OS locale detection.
func ResolveLanguage(setting string) string {
	norm := NormalizeLanguage(setting)
	if norm == LangPTBR || norm == LangEN {
		return norm
	}
	return resolveFromLocale(detectSystemLocale())
}

func resolveFromLocale(locale string) string {
	loc := strings.ToLower(strings.TrimSpace(locale))
	if strings.HasPrefix(loc, "pt") {
		return LangPTBR
	}
	return LangEN
}

// Get returns the localized Catalog for the configured language setting.
func Get(setting string) Catalog {
	if ResolveLanguage(setting) == LangPTBR {
		return ptBRCatalog
	}
	return enCatalog
}
