package main

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync/atomic"

	"fyne.io/systray"

	"dont-stop-headset/internal/audio"
	"dont-stop-headset/internal/config"
	"dont-stop-headset/internal/keepalive"
	"dont-stop-headset/internal/singleinstance"
	"dont-stop-headset/internal/tray"
	"dont-stop-headset/internal/updater"
	"dont-stop-headset/internal/version"
)

func main() {
	cfgDir, err := config.ConfigDir()
	if err != nil {
		cfgDir = os.TempDir()
	}

	logger, closeLog := setupLogger(cfgDir)
	defer closeLog()

	logger.Info("starting DontStopHeadset", "version", version.Display())

	lock, err := singleinstance.Acquire(cfgDir)
	if err != nil {
		if errors.Is(err, singleinstance.ErrAlreadyRunning) {
			logger.Info("another instance is already running, exiting")
			return
		}
		logger.Warn("failed to acquire single-instance lock", "err", err)
	} else {
		defer lock.Release()
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Warn("failed to load config, using defaults", "err", err)
		cfg = config.DefaultConfig()
	}

	player := audio.NewMalgoPlayer()

	var appPtr atomic.Pointer[tray.App]
	manager := keepalive.NewManager(player, cfg, logger, func(st keepalive.Status) {
		if a := appPtr.Load(); a != nil {
			a.UpdateStatus(st)
		}
	})
	app := tray.NewApp(player, manager, cfg, logger, cfgDir, updater.NewChecker())
	appPtr.Store(app)

	systray.Run(app.OnReady, app.OnExit)
}

func setupLogger(cfgDir string) (*slog.Logger, func()) {
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil)), func() {}
	}

	logPath := filepath.Join(cfgDir, "app.log")
	if info, err := os.Stat(logPath); err == nil && info.Size() > 1<<20 {
		_ = os.Remove(logPath)
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil)), func() {}
	}

	handler := slog.NewTextHandler(f, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(handler), func() { _ = f.Close() }
}
