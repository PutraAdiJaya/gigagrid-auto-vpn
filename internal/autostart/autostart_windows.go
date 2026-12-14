//go:build windows

package autostart

import (
	"golang.org/x/sys/windows/registry"
)

const (
	appName     = "VPNManager"
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
)

type windowsAutoStart struct{}

func New() AutoStart {
	return &windowsAutoStart{}
}

func (a *windowsAutoStart) IsEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	_, _, err = key.GetStringValue(appName)
	return err == nil
}

func (a *windowsAutoStart) Enable(exePath string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.SetStringValue(appName, `"`+exePath+`" --minimized`)
}

func (a *windowsAutoStart) Disable() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	return key.DeleteValue(appName)
}
