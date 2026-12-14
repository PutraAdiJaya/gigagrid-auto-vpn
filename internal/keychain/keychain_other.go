//go:build !windows

package keychain

type stubKeychain struct{}

func New() (Keychain, error) {
	return &stubKeychain{}, nil
}

func (k *stubKeychain) Set(key, value string) error {
	return ErrNotSupported
}

func (k *stubKeychain) Get(key string) (string, error) {
	return "", ErrNotSupported
}

func (k *stubKeychain) Delete(key string) error {
	return ErrNotSupported
}
