package keychain

import (
	"errors"
)

const serviceName = "vpnmanager"

var ErrNotSupported = errors.New("keychain not supported on this platform")

type Keychain interface {
	Set(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

func PasswordKey(profileID string) string {
	return "password:" + profileID
}

func PskKey(profileID string) string {
	return "psk:" + profileID
}
