package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type TunnelType string

const (
	TunnelAutomatic TunnelType = "Automatic"
	TunnelIKEv2     TunnelType = "Ikev2"
	TunnelSSTP      TunnelType = "Sstp"
	TunnelL2TP      TunnelType = "L2tp"
	TunnelPPTP      TunnelType = "Pptp"
)

type AuthMethod string

const (
	AuthMSCHAPv2 AuthMethod = "MSChapv2"
	AuthEAP      AuthMethod = "Eap"
	AuthPAP      AuthMethod = "Pap"
	AuthCHAP     AuthMethod = "Chap"
)

type EncryptionLevel string

const (
	EncryptionOptional   EncryptionLevel = "Optional"
	EncryptionRequired   EncryptionLevel = "Required"
	EncryptionMaximum    EncryptionLevel = "Maximum"
	EncryptionNoEncrypt  EncryptionLevel = "NoEncryption"
)

type VPNProfile struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	ServerAddress    string          `json:"serverAddress"`
	TunnelType       TunnelType      `json:"tunnelType"`
	AuthMethod       AuthMethod      `json:"authMethod"`
	EncryptionLevel  EncryptionLevel `json:"encryptionLevel"`
	L2tpPsk          string          `json:"l2tpPsk,omitempty"`
	SplitTunneling   bool            `json:"splitTunneling"`
	RememberCreds    bool            `json:"rememberCredentials"`
	DNSSuffix        string          `json:"dnsSuffix,omitempty"`
	Username         string          `json:"username,omitempty"`
	AutoStart        bool            `json:"autoStart"`
	AutoReconnect    bool            `json:"autoReconnect"`
	AllUserProfile   bool            `json:"allUserProfile"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

type AppSettings struct {
	MinimizeToTray bool   `json:"minimizeToTray"`
	StartMinimized bool   `json:"startMinimized"`
	StartOnBoot    bool   `json:"startOnBoot"`
	CloseAction    string `json:"closeAction"`
}

const (
	CloseAsk  = "ask"
	CloseTray = "tray"
	CloseExit = "exit"
)

func NormalizeCloseAction(v string) string {
	switch v {
	case CloseTray, CloseExit:
		return v
	}
	return CloseAsk
}

type Config struct {
	Profiles []VPNProfile `json:"profiles"`
	Settings AppSettings  `json:"settings"`
}

type Manager struct {
	mu       sync.RWMutex
	config   Config
	filePath string
}

func NewManager() (*Manager, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return nil, err
	}

	filePath := filepath.Join(configDir, "vpnmanager.json")

	m := &Manager{
		filePath: filePath,
		config: Config{
			Profiles: []VPNProfile{},
			Settings: AppSettings{
				MinimizeToTray: true,
				StartMinimized: false,
				StartOnBoot:    false,
				CloseAction:    CloseAsk,
			},
		},
	}

	if _, err := os.Stat(filePath); err == nil {
		if err := m.load(); err != nil {
			return nil, err
		}
	}

	return m, nil
}

func getConfigDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(configDir, "vpnmanager")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return dir, nil
}

func (m *Manager) load() error {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	return json.Unmarshal(data, &m.config)
}

func (m *Manager) Save() error {
	m.mu.RLock()
	data, err := json.MarshalIndent(m.config, "", "  ")
	m.mu.RUnlock()

	if err != nil {
		return err
	}

	return os.WriteFile(m.filePath, data, 0600)
}

func (m *Manager) GetProfiles() []VPNProfile {
	m.mu.RLock()
	defer m.mu.RUnlock()

	profiles := make([]VPNProfile, len(m.config.Profiles))
	copy(profiles, m.config.Profiles)
	return profiles
}

func (m *Manager) GetProfile(id string) *VPNProfile {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.config.Profiles {
		if p.ID == id {
			profile := p
			return &profile
		}
	}
	return nil
}

func (m *Manager) GetProfileByName(name string) *VPNProfile {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.config.Profiles {
		if p.Name == name {
			profile := p
			return &profile
		}
	}
	return nil
}

func (m *Manager) AddProfile(p VPNProfile) error {
	m.mu.Lock()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	m.config.Profiles = append(m.config.Profiles, p)
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) UpdateProfile(p VPNProfile) error {
	m.mu.Lock()
	for i, profile := range m.config.Profiles {
		if profile.ID == p.ID {
			p.CreatedAt = profile.CreatedAt
			p.UpdatedAt = time.Now()
			m.config.Profiles[i] = p
			break
		}
	}
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) DeleteProfile(id string) error {
	m.mu.Lock()
	for i, p := range m.config.Profiles {
		if p.ID == id {
			m.config.Profiles = append(m.config.Profiles[:i], m.config.Profiles[i+1:]...)
			break
		}
	}
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) GetSettings() AppSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := m.config.Settings
	s.CloseAction = NormalizeCloseAction(s.CloseAction)
	return s
}

func (m *Manager) UpdateSettings(s AppSettings) error {
	s.CloseAction = NormalizeCloseAction(s.CloseAction)
	m.mu.Lock()
	m.config.Settings = s
	m.mu.Unlock()

	return m.Save()
}

func (m *Manager) GetConfigPath() string {
	return m.filePath
}
