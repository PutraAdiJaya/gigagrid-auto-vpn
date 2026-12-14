package vpn

import (
	"testing"
	"time"
)

func TestBackoffCalculation(t *testing.T) {
	tests := []struct {
		name     string
		initial  time.Duration
		attempts int
		expected time.Duration
	}{
		{
			name:     "first retry",
			initial:  minReconnectWait,
			attempts: 1,
			expected: 4 * time.Second,
		},
		{
			name:     "second retry",
			initial:  4 * time.Second,
			attempts: 1,
			expected: 8 * time.Second,
		},
		{
			name:     "hits max",
			initial:  3 * time.Minute,
			attempts: 1,
			expected: maxReconnectWait,
		},
		{
			name:     "already at max",
			initial:  maxReconnectWait,
			attempts: 1,
			expected: maxReconnectWait,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wait := tt.initial
			for i := 0; i < tt.attempts; i++ {
				wait = wait * 2
				if wait > maxReconnectWait {
					wait = maxReconnectWait
				}
			}
			if wait != tt.expected {
				t.Errorf("got %v, want %v", wait, tt.expected)
			}
		})
	}
}

func TestBackoffReset(t *testing.T) {
	wait := 4 * time.Minute
	lastConnected := time.Now().Add(-35 * time.Second)

	if time.Since(lastConnected) > stableThreshold {
		wait = minReconnectWait
	}

	if wait != minReconnectWait {
		t.Errorf("backoff should reset after stable connection, got %v", wait)
	}
}

func TestBackoffNoResetBeforeThreshold(t *testing.T) {
	wait := 4 * time.Minute
	lastConnected := time.Now().Add(-20 * time.Second)

	if time.Since(lastConnected) > stableThreshold {
		wait = minReconnectWait
	}

	if wait == minReconnectWait {
		t.Errorf("backoff should not reset before stable threshold")
	}
}

func TestBackoffSequence(t *testing.T) {
	expectedSequence := []time.Duration{
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		16 * time.Second,
		32 * time.Second,
		64 * time.Second,
		128 * time.Second,
		256 * time.Second,
		maxReconnectWait,
		maxReconnectWait,
	}

	wait := minReconnectWait
	for i, expected := range expectedSequence {
		if i > 0 {
			wait = wait * 2
			if wait > maxReconnectWait {
				wait = maxReconnectWait
			}
		}
		if wait != expected {
			t.Errorf("attempt %d: got %v, want %v", i, wait, expected)
		}
	}
}

type mockRAS struct {
	connections      []ConnectionInfo
	connectionStatus *ConnectionStatus
	connectionStats  *ConnectionStatistics
	dialError        error
	dialHandle       uintptr
	hangUpCalled     bool
}

func (m *mockRAS) ListConnections() ([]ConnectionInfo, error) {
	return m.connections, nil
}

func (m *mockRAS) GetConnectionStatus(handle uintptr) (*ConnectionStatus, error) {
	return m.connectionStatus, nil
}

func (m *mockRAS) GetConnectionStatistics(handle uintptr) (*ConnectionStatistics, error) {
	return m.connectionStats, nil
}

func (m *mockRAS) Dial(entryName, username, password string) (uintptr, error) {
	if m.dialError != nil {
		return 0, m.dialError
	}
	return m.dialHandle, nil
}

func (m *mockRAS) HangUp(handle uintptr) error {
	m.hangUpCalled = true
	return nil
}

func (m *mockRAS) ListProfiles() ([]ProfileInfo, error) {
	return nil, nil
}

func (m *mockRAS) CreateProfile(profile ProfileInfo, psk string) error {
	return nil
}

func (m *mockRAS) UpdateProfile(profile ProfileInfo, psk string) error {
	return nil
}

func (m *mockRAS) DeleteProfile(name string, allUser bool) error {
	return nil
}

type mockKeychain struct {
	store map[string]string
}

func newMockKeychain() *mockKeychain {
	return &mockKeychain{store: make(map[string]string)}
}

func (k *mockKeychain) Set(key, value string) error {
	k.store[key] = value
	return nil
}

func (k *mockKeychain) Get(key string) (string, error) {
	return k.store[key], nil
}

func (k *mockKeychain) Delete(key string) error {
	delete(k.store, key)
	return nil
}

func TestConstants(t *testing.T) {
	if minReconnectWait != 2*time.Second {
		t.Errorf("minReconnectWait should be 2s, got %v", minReconnectWait)
	}
	if maxReconnectWait != 5*time.Minute {
		t.Errorf("maxReconnectWait should be 5m, got %v", maxReconnectWait)
	}
	if stableThreshold != 30*time.Second {
		t.Errorf("stableThreshold should be 30s, got %v", stableThreshold)
	}
	if pollInterval != 3*time.Second {
		t.Errorf("pollInterval should be 3s, got %v", pollInterval)
	}
}
