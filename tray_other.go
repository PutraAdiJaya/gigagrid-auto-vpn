//go:build !windows && !linux

package main

import "sync/atomic"

type trayState struct {
	ready atomic.Bool
}

const traySupported = false

func (a *App) startTray()              {}
func (a *App) stopTray()               {}
func (a *App) setTrayTooltip(_ string) {}
