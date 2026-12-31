package main

import (
	"compress/gzip"
	"embed"
	"errors"
	"io"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/zellydev-games/opensplit/autosplitter"
	"github.com/zellydev-games/opensplit/bridge"
	"github.com/zellydev-games/opensplit/command"
	"github.com/zellydev-games/opensplit/config"
	"github.com/zellydev-games/opensplit/dispatcher"
	"github.com/zellydev-games/opensplit/dto"
	"github.com/zellydev-games/opensplit/hotkeys"
	"github.com/zellydev-games/opensplit/logger"
	"github.com/zellydev-games/opensplit/platform"
	"github.com/zellydev-games/opensplit/racetimegg"
	"github.com/zellydev-games/opensplit/repo"
	"github.com/zellydev-games/opensplit/session"
	"github.com/zellydev-games/opensplit/skin"
	"github.com/zellydev-games/opensplit/speedrun"
	"github.com/zellydev-games/opensplit/statemachine"
	"github.com/zellydev-games/opensplit/timer"
)

//go:embed all:frontend/dist
var assets embed.FS

const logModule = "main"

func init() {
	application.RegisterEvent[application.Void]("ui:ready")
	application.RegisterEvent[dto.SplitterWindow]("window:dimensions")
	application.RegisterEvent[int64]("timer:update")
	application.RegisterEvent[bool]("hotkeys:global-state")
	application.RegisterEvent[string]("skin:reload")
	application.RegisterEvent[application.Void]("comparison:left")
	application.RegisterEvent[application.Void]("comparison:right")
}

// main initializes all OpenSplit services, starts the Wails application,
// and coordinates application startup and shutdown.
func main() {
	app := application.New(application.Options{
		Name:   "OpenSplit",
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "OpenSplit",
		Width:            320,
		Height:           580,
		MinWidth:         100,
		MinHeight:        100,
		Frameless:        true,
		AlwaysOnTop:      true,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})
	runtimeProvider := platform.NewWailsRuntime(app, window)
	fileProvider := platform.NewFileRuntime()

	_, logDir, skinDir, splitFileDir := setupPaths(fileProvider)
	setupLogging(logDir)
	logger.Info(logModule, "logging initialized, starting opensplit")

	jsonRepo := repo.NewJsonFile(runtimeProvider, fileProvider)

	timerService, timerUpdateChannel := timer.NewStopwatch(timer.NewTicker(time.Millisecond * 20))
	repoService := repo.NewService(jsonRepo)
	configService, configUpdateChannel := config.NewService(splitFileDir, skinDir)
	speedrunService := speedrun.NewService()

	// Build out skin server
	watcher := platform.NewDirChangeTracker()
	skinService, skinUpdatedCh, skinModelCh := skin.NewService(skinDir, configService, repoService, watcher)

	sessionService, sessionUpdateChannel := session.NewService(timerService, configService)
	machine := statemachine.NewMachine(runtimeProvider, repoService, sessionService, configService, skinService, speedrunService)

	// Build UI bridges with model update channels
	timerUIBridge := bridge.NewTimer(timerUpdateChannel, runtimeProvider)
	sessionUIBridge := bridge.NewSession(sessionUpdateChannel, runtimeProvider)
	configUIBridge := bridge.NewConfig(configUpdateChannel, runtimeProvider)
	skinBridge := bridge.NewSkin(skinUpdatedCh, skinModelCh, runtimeProvider, skinService)

	// Build dispatcher that can receive commands from frontend or backend and dispatch them to the state machine
	folderProvider := platform.NewFolderProvider(configService)
	commandDispatcher := dispatcher.NewService(machine, folderProvider, repoService)

	app.RegisterService(application.NewService(commandDispatcher))
	app.RegisterService(application.NewService(skinService))
	app.RegisterService(application.NewService(speedrunService))

	ctx := app.Context()
	err := repoService.LoadConfig(configService)
	if err != nil {
		if errors.Is(err, repo.ErrConfigMissing) {
			configService.CreateDefaultConfig()
			err = repoService.SaveConfig(configService)
			if err != nil {
				logger.Errorf(logModule, "failed to create default config: %s", err.Error())
				os.Exit(1)
			}
		} else {
			logger.Errorf(logModule, "failed to load config: %s", err.Error())
			os.Exit(2)
		}
	}

	// setup hotkey hook
	provider := hotkeys.SetupHotkeys()
	app.OnShutdown(func() {
		if err := provider.Close(); err != nil {
			logger.Errorf(logModule, "failed to close global hotkey provider: %v", err)
		}
	})
	machine.AttachHotkeyProvider(provider)

	provider.SetCommandCallback(func(cmd command.Command) {
		if _, err := machine.ReceiveDispatch(cmd, nil); err != nil {
			logger.Errorf(
				logModule,
				"global hotkey command %d failed: %v",
				cmd,
				err,
			)
		}
	})

	if err := provider.Start(ctx); err != nil {
		logger.Errorf(
			logModule,
			"failed to start global hotkey provider: %v",
			err,
		)
	} else if err := provider.Configure(configService.KeyConfig); err != nil {
		logger.Errorf(
			logModule,
			"failed to configure global hotkeys: %v",
			err,
		)
	} else if configService.GlobalHotkeysActive {
		if err := provider.Enable(); err != nil {
			logger.Errorf(
				logModule,
				"failed to enable global hotkeys: %v",
				err,
			)
		}
	}

	// startup services
	timerService.Startup(ctx)
	machine.Startup(ctx)
	speedrunService.Startup()

	// Start UI pumps
	sessionUIBridge.StartUIPump()
	timerUIBridge.StartUIPump()
	configUIBridge.StartUIPump()
	skinBridge.StartUIPump()

	// Start autosplitter remote control
	remoteControl := autosplitter.NewSocket(commandDispatcher, 6767)
	go remoteControl.Listen()

	// Start racetimeGG remote control
	racetimeControl := racetimegg.NewSocket(commandDispatcher, 6768)
	machine.SetRunEventCallbacks(
		racetimeControl.NotifyDone,
		racetimeControl.NotifyUndone,
		racetimeControl.NotifyForfeit,
	)
	go racetimeControl.Listen()

	if err := skinService.Startup(); err != nil {
		logger.Errorf(logModule, "error startup skin server: %v", err)
	} else if _, err := skinService.InitListener(); err != nil {
		logger.Errorf(logModule, "error initializing skin server: %v", err)
	} else {
		if err := skinService.EmitSkinModel(); err != nil {
			logger.Errorf(logModule, "failed initial skin model: %v", err)
		}
		go skinService.Serve()
	}

	logger.Info(logModule, "application startup complete")

	if err := app.Run(); err != nil {
		logger.Error(logModule, err.Error())
		os.Exit(1)
	}
}

// setupLogging configures console and file logging.
//
// Existing log files are rotated and compressed before startup, and
// retention is enforced on archived logs.
func setupLogging(logDir string) {
	logPath := path.Join(logDir, "OpenSplit.log")

	// Rotate + compress existing log file, if present
	if _, err := os.Stat(logPath); err == nil {
		ts := time.Now().Format("20060102-150405")
		rotated := logPath + "." + ts
		compressed := rotated + ".gz"

		logger.Infof(logModule, "rotating log %s", logPath)
		if err := os.Rename(logPath, rotated); err != nil {
			panic(err)
		}

		logger.Infof(logModule, "compressed previous log to %s", compressed)
		if err := compressFile(rotated, compressed); err != nil {
			panic(err)
		}

		_ = os.Remove(rotated)
	}

	// Enforce retention limit
	enforceLogRetention(logDir, "OpenSplit.log", 10)

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}

	consoleHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	fileHandler := slog.NewJSONHandler(f, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	logger.AddHandler(consoleHandler)
	logger.AddHandler(fileHandler)
}

// setupPaths creates the OpenSplit configuration directory structure
// and returns the application, log, skin, and split-file directories.
func setupPaths(fileProvider repo.FileProvider) (string, string, string, string) {
	base, err := fileProvider.UserConfigDir()
	if err != nil {
		panic(err)
	}

	appDir := filepath.Join(base, "OpenSplit")
	logger.Infof(logModule, "application directories:")
	logDir := filepath.Join(appDir, "logs")
	logger.Infof(logModule, "  logs=%s", logDir)
	skinDir := filepath.Join(appDir, "Skins")
	logger.Infof(logModule, "  skins=%s", skinDir)
	splitFileDir := filepath.Join(appDir, "Split Files")
	logger.Infof(logModule, "  splitfiles=%s", splitFileDir)

	err = os.MkdirAll(appDir, 0755)
	if err != nil {
		panic(err)
	}

	err = os.MkdirAll(logDir, 0755)
	if err != nil {
		panic(err)
	}

	err = os.MkdirAll(skinDir, 0755)
	if err != nil {
		panic(err)
	}

	err = os.MkdirAll(splitFileDir, 0755)
	if err != nil {
		panic(err)
	}

	return appDir, logDir, skinDir, splitFileDir
}

// compressFile compresses src into a gzip archive at dst.
func compressFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func(in *os.File) {
		_ = in.Close()
	}(in)

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func(out *os.File) {
		_ = out.Close()
	}(out)

	gz := gzip.NewWriter(out)
	defer func(gz *gzip.Writer) {
		_ = gz.Close()
	}(gz)

	_, err = io.Copy(gz, in)
	return err
}

// enforceLogRetention removes the oldest archived log files so that at
// most max compressed logs remain.
func enforceLogRetention(dir, base string, max int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	type logFile struct {
		name string
		mod  time.Time
	}

	var logs []logFile

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, base+".") && strings.HasSuffix(name, ".gz") {
			info, err := e.Info()
			if err != nil {
				continue
			}
			logs = append(logs, logFile{
				name: name,
				mod:  info.ModTime(),
			})
		}
	}

	if len(logs) <= max {
		return
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].mod.Before(logs[j].mod)
	})

	for i := 0; i < len(logs)-max; i++ {
		logger.Infof(logModule, "removing old log %s", logs[i].name)
		_ = os.Remove(path.Join(dir, logs[i].name))
	}
}
