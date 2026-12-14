//go:build !windows

package vpn

import "errors"

var ErrNotSupported = errors.New("RAS is only supported on Windows")

type stubRAS struct{}

func NewRASManager() RASManager {
	return &stubRAS{}
}

func NewRASManagerWithLogger(logger *Logger) RASManager {
	return &stubRAS{}
}

func (r *stubRAS) ListConnections() ([]ConnectionInfo, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) GetConnectionStatus(handle uintptr) (*ConnectionStatus, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) GetConnectionStatusByName(entryName string) (*ConnectionStatus, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) GetConnectionStatistics(handle uintptr) (*ConnectionStatistics, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) Dial(entryName, username, password string) (uintptr, error) {
	return 0, ErrNotSupported
}

func (r *stubRAS) HangUp(handle uintptr) error {
	return ErrNotSupported
}

func (r *stubRAS) HangUpByName(entryName string) error {
	return ErrNotSupported
}

func (r *stubRAS) ListProfiles() ([]ProfileInfo, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) GetProfile(name string) (*ProfileInfo, error) {
	return nil, ErrNotSupported
}

func (r *stubRAS) CreateProfile(profile ProfileInfo, psk string) error {
	return ErrNotSupported
}

func (r *stubRAS) UpdateProfile(profile ProfileInfo, psk string) error {
	return ErrNotSupported
}

func (r *stubRAS) DeleteProfile(name string, allUser bool) error {
	return ErrNotSupported
}

func (r *stubRAS) SetCredentials(entryName, username, password, domain string) error {
	return ErrNotSupported
}

func (r *stubRAS) GetCredentials(entryName string) (username, password, domain string, err error) {
	return "", "", "", ErrNotSupported
}

func (r *stubRAS) ClearCredentials(entryName string) error {
	return ErrNotSupported
}

func (r *stubRAS) IsConnectionInList(entryName string) (bool, uintptr) {
	return false, 0
}

func (r *stubRAS) IsConnectionActive(entryName string) bool {
	return false
}

func (r *stubRAS) RasSelfTest() string {
	return "RAS not supported on this platform"
}

func IsConnected(state uint32) bool {
	return false
}

func IsConnecting(state uint32) bool {
	return false
}

func IsDisconnected(state uint32) bool {
	return false
}
