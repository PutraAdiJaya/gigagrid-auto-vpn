package main

import (
	"context"
	"fmt"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"vpnmanager/internal/config"
)

type CloseRequest struct {
	Unsaved       bool   `json:"unsaved"`
	Action        string `json:"action"`
	TrayAvailable bool   `json:"trayAvailable"`
}

func (a *App) settings() config.AppSettings {
	if a.configMgr == nil {
		return config.AppSettings{CloseAction: config.CloseAsk}
	}
	return a.configMgr.GetSettings()
}

func (a *App) startHidden() bool {
	return traySupported && goruntime.GOOS == "windows" && a.settings().StartMinimized
}

func (a *App) SetUnsavedChanges(unsaved bool) {
	a.unsaved.Store(unsaved)
}

func (a *App) TrayAvailable() bool {
	return a.tray.ready.Load()
}

func (a *App) HideToTray() bool {
	if !a.tray.ready.Load() {
		runtime.WindowMinimise(a.ctx)
		return false
	}
	a.hidden.Store(true)
	runtime.WindowHide(a.ctx)
	return true
}

func (a *App) ShowWindow() {
	a.hidden.Store(false)
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	runtime.EventsEmit(a.ctx, "app:shown")
}

func (a *App) ExitApp() {
	a.quitConfirmed.Store(true)
	if a.supervisor != nil {
		a.supervisor.StopAll()
	}
	runtime.Quit(a.ctx)
}

func (a *App) SetCloseAction(action string) error {
	if a.configMgr == nil {
		return fmt.Errorf("config not available")
	}
	s := a.configMgr.GetSettings()
	s.CloseAction = config.NormalizeCloseAction(action)
	return a.configMgr.UpdateSettings(s)
}

func (a *App) emitCloseRequest(req CloseRequest) {
	a.ShowWindow()
	runtime.EventsEmit(a.ctx, "app:close-requested", req)
}

func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitConfirmed.Load() {
		return false
	}
	action := a.settings().CloseAction
	unsaved := a.unsaved.Load()
	if !unsaved {
		switch action {
		case config.CloseTray:
			a.HideToTray()
			return true
		case config.CloseExit:
			a.quitConfirmed.Store(true)
			return false
		}
	}
	a.emitCloseRequest(CloseRequest{Unsaved: unsaved, Action: action, TrayAvailable: a.TrayAvailable()})
	return true
}

func (a *App) requestQuitFromTray() {
	if !a.unsaved.Load() {
		a.ExitApp()
		return
	}
	a.emitCloseRequest(CloseRequest{Unsaved: true, Action: config.CloseExit, TrayAvailable: a.TrayAvailable()})
}

func (a *App) windowTick() {
	if a.supervisor != nil {
		n := a.supervisor.RunningCount()
		if n == 0 {
			a.setTrayTooltip("VPN Manager — no active connections")
		} else {
			a.setTrayTooltip(fmt.Sprintf("VPN Manager — %d active connection(s)", n))
		}
	}
	if a.hidden.Load() || !a.tray.ready.Load() || !a.settings().MinimizeToTray {
		return
	}
	if runtime.WindowIsMinimised(a.ctx) {
		a.hidden.Store(true)
		runtime.WindowHide(a.ctx)
	}
}
