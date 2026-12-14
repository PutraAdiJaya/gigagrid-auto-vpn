package autostart

type AutoStart interface {
	IsEnabled() bool
	Enable(exePath string) error
	Disable() error
}
