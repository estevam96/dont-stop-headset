package assets

import _ "embed"

//go:embed tray_active.png
var trayActiveTemplatePNG []byte

//go:embed tray_paused.png
var trayPausedTemplatePNG []byte

//go:embed tray_active_color.png
var trayActiveColorPNG []byte

//go:embed tray_paused_color.png
var trayPausedColorPNG []byte

//go:embed tray_active.ico
var trayActiveICO []byte

//go:embed tray_paused.ico
var trayPausedICO []byte

//go:embed app_icon_512.png
var AppIcon512PNG []byte
