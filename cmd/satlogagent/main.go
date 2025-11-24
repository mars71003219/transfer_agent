package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"satlogagent/internal/auth"
	"satlogagent/internal/config"
	"satlogagent/internal/database"
	"satlogagent/internal/logger"
	"satlogagent/internal/scheduler"
	"satlogagent/internal/transfer"
	"satlogagent/internal/tray"
	"satlogagent/internal/watcher"
	"satlogagent/internal/web"
)

//go:embed assets/icons/tray_icon.ico
var trayIconData []byte

func main() {
	fmt.Println("Starting SatLogAgent...")

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	if err := logger.Init(cfg.App.LogLevel); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Info("SatLogAgent starting...")
	logger.Info("Config loaded from user directory")

	authManager, err := auth.NewAuthManager()
	if err != nil {
		logger.Error("Failed to initialize auth manager: %v", err)
		os.Exit(1)
	}
	logger.Info("Auth manager initialized (default user: admin/admin)")

	db, err := database.NewDatabase()
	if err != nil {
		logger.Error("Failed to initialize database: %v", err)
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("Database initialized")

	transferManager, err := transfer.NewOptimizedTransferManager(cfg)
	if err != nil {
		logger.Error("Failed to initialize transfer manager: %v", err)
		os.Exit(1)
	}
	transferManager.Start()
	logger.Info("Optimized Transfer Manager started with performance features:")
	logger.Info("  - Workers: %d", cfg.App.Performance.MaxWorkers)
	logger.Info("  - Connection Pool: %d per server", cfg.App.Performance.ConnectionPoolSize)
	logger.Info("  - Compression: %v (level %d)", cfg.App.Performance.EnableCompression, cfg.App.Performance.CompressionLevel)
	logger.Info("  - Dedupe: %v", cfg.App.Performance.EnableDedupe)
	logger.Info("  - Chunk Size: %d MB", cfg.App.Performance.ChunkSizeMB)

	taskScheduler := scheduler.NewScheduler(transferManager)
	taskScheduler.Start()
	logger.Info("Task scheduler started")

	fileWatcher, err := watcher.NewFileWatcher(cfg, transferManager)
	if err != nil {
		logger.Error("Failed to create file watcher: %v", err)
		os.Exit(1)
	}

	if err := fileWatcher.Start(); err != nil {
		logger.Error("Failed to start file watcher: %v", err)
		os.Exit(1)
	}
	logger.Info("File watcher started")

	webServer := web.NewServer(cfg, authManager, transferManager)
	if err := webServer.Start(); err != nil {
		logger.Error("Failed to start web server: %v", err)
		os.Exit(1)
	}
	logger.Info("Web server started on port %d", cfg.App.WebServerPort)
	logger.Info("Access the web interface at http://127.0.0.1:%d", cfg.App.WebServerPort)

	exitChan := make(chan struct{})

	trayIcon := tray.NewTrayIcon(cfg.App.WebServerPort, trayIconData, func() {
		logger.Info("Exit requested from tray")
		close(exitChan)
	})

	logger.Info("Starting system tray icon...")
	trayIcon.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigChan:
		logger.Info("Received shutdown signal")
	case <-exitChan:
		logger.Info("Exit requested")
	}

	logger.Info("Shutting down...")

	trayIcon.Stop()
	taskScheduler.Stop()
	fileWatcher.Stop()
	transferManager.Stop()

	logger.Info("SatLogAgent stopped")
}
