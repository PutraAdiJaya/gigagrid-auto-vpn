//go:build windows || linux

package main

import (
	_ "embed"
	goruntime "runtime"
	"sync/atomic"
	"time"

	"github.com/energye/systray"
)

//go:embed build/windows/icon.ico
var trayIconICO []byte

type trayState struct {
	ready   atomic.Bool
	done    chan struct{}
	tooltip atomic.Value
}

const traySupported = true

func (a *App) startTray() {
	a.tray.done = make(chan struct{})
	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()
		systray.Run(a.onTrayReady, func() {
			a.tray.ready.Store(false)
			close(a.tray.done)
		})
	}()
}

func (a *App) onTrayReady() {
	if goruntime.GOOS == "windows" {
		systray.SetIcon(trayIconICO)
	} else {
		systray.SetIcon(icon)
	}
	systray.SetTitle("VPN Manager")
	systray.SetTooltip("VPN Manager")

	systray.SetOnClick(func(systray.IMenu) { a.ShowWindow() })
	systray.SetOnDClick(func(systray.IMenu) { a.ShowWindow() })

	show := systray.AddMenuItem("Show VPN Manager", "Restore the window")
	show.Click(a.ShowWindow)
	systray.AddSeparator()
	connectAll := systray.AddMenuItem("Connect all VPNs", "Connect every VPN")
	connectAll.Click(func() { _ = a.ConnectAll() })
	disconnectAll := systray.AddMenuItem("Disconnect all VPNs", "Disconnect every running VPN")
	disconnectAll.Click(a.DisconnectAll)
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "Disconnect all VPNs and exit")
	quit.Click(a.requestQuitFromTray)

	a.tray.ready.Store(true)
}

func (a *App) setTrayTooltip(text string) {
	if !a.tray.ready.Load() {
		return
	}
	if prev, _ := a.tray.tooltip.Load().(string); prev == text {
		return
	}
	a.tray.tooltip.Store(text)
	systray.SetTooltip(text)
}

func (a *App) stopTray() {
	if a.tray.done == nil {
		return
	}
	systray.Quit()
	select {
	case <-a.tray.done:
	case <-time.After(500 * time.Millisecond):
	}
}
