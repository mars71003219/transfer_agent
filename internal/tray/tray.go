package tray

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/getlantern/systray"
	"satlogagent/internal/logger"
)

type TrayIcon struct {
	port           int
	onExit         func()
	iconData       []byte
	mStatus        *systray.MenuItem
	mOpen          *systray.MenuItem
	mAutoStart     *systray.MenuItem
	mQuit          *systray.MenuItem
}

func NewTrayIcon(port int, iconData []byte, onExit func()) *TrayIcon {
	return &TrayIcon{
		port:     port,
		iconData: iconData,
		onExit:   onExit,
	}
}

func (t *TrayIcon) Start() {
	go systray.Run(t.onReady, t.onExitHandler)
}

func (t *TrayIcon) onReady() {
	systray.SetTitle("SatLogAgent")
	systray.SetTooltip("Satellite Log Agent - IOPS")

	if len(t.iconData) > 0 {
		systray.SetIcon(t.iconData)
	}

	t.mStatus = systray.AddMenuItem("Status: Running", "Agent status")
	t.mStatus.Disable()

	systray.AddSeparator()

	t.mOpen = systray.AddMenuItem("Open Settings", "Open web interface")

	systray.AddSeparator()

	t.mAutoStart = systray.AddMenuItem("Auto Start: Disabled", "Toggle auto start")

	systray.AddSeparator()

	t.mQuit = systray.AddMenuItem("Quit", "Exit the application")

	go t.handleMenuEvents()
}

func (t *TrayIcon) handleMenuEvents() {
	for {
		select {
		case <-t.mOpen.ClickedCh:
			t.openBrowser()

		case <-t.mAutoStart.ClickedCh:
			logger.Info("Auto start toggle requested (feature in development)")

		case <-t.mQuit.ClickedCh:
			logger.Info("Quit requested from tray menu")
			systray.Quit()
			return
		}
	}
}

func (t *TrayIcon) onExitHandler() {
	logger.Info("Tray icon exiting")
	if t.onExit != nil {
		t.onExit()
	}
}

func (t *TrayIcon) openBrowser() {
	url := fmt.Sprintf("http://127.0.0.1:%d", t.port)
	logger.Info("Opening browser to: %s", url)

	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Use cmd /c start for more reliable browser opening on Windows
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		logger.Error("Unsupported platform for opening browser")
		return
	}

	if err := cmd.Run(); err != nil {
		logger.Error("Failed to open browser: %v", err)
	} else {
		logger.Info("Browser opened successfully")
	}
}

func (t *TrayIcon) UpdateStatus(status string) {
	if t.mStatus != nil {
		t.mStatus.SetTitle(fmt.Sprintf("Status: %s", status))
	}
}

func (t *TrayIcon) Stop() {
	systray.Quit()
}
