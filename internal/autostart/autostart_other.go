//go:build !windows

package autostart

type stubAutoStart struct{}

func New() AutoStart {
	return &stubAutoStart{}
}

func (a *stubAutoStart) IsEnabled() bool {
	return false
}

func (a *stubAutoStart) Enable(exePath string) error {
	return nil
}

func (a *stubAutoStart) Disable() error {
	return nil
}
