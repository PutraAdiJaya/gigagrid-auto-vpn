package vpn

import "vpnmanager/internal/config"

type ConnectionInfo struct {
	Name       string
	DeviceName string
	DeviceType string
	Handle     uintptr
}

type ConnectionStatus struct {
	ConnectionState uint32
	DeviceName      string
	DeviceType      string
	PhoneNumber     string
	LocalIP         string
	ServerIP        string
	ErrorCode       uint32
}

type ConnectionStatistics struct {
	BytesTransmitted uint64
	BytesReceived    uint64
	FramesXmit       uint32
	FramesRcvd       uint32
	CompressionIn    uint32
	CompressionOut   uint32
	ConnectDuration  uint32
}

type ProfileInfo struct {
	Name            string
	ServerAddress   string
	TunnelType      config.TunnelType
	AuthMethod      config.AuthMethod
	EncryptionLevel config.EncryptionLevel
	SplitTunneling  bool
	RememberCreds   bool
	DNSSuffix       string
	AllUserProfile  bool
}

type RASManager interface {
	ListConnections() ([]ConnectionInfo, error)
	GetConnectionStatus(handle uintptr) (*ConnectionStatus, error)
	GetConnectionStatusByName(entryName string) (*ConnectionStatus, error)
	GetConnectionStatistics(handle uintptr) (*ConnectionStatistics, error)
	Dial(entryName, username, password string) (uintptr, error)
	HangUp(handle uintptr) error
	HangUpByName(entryName string) error
	ListProfiles() ([]ProfileInfo, error)
	GetProfile(name string) (*ProfileInfo, error)
	CreateProfile(profile ProfileInfo, psk string) error
	UpdateProfile(profile ProfileInfo, psk string) error
	DeleteProfile(name string, allUser bool) error
	SetCredentials(entryName, username, password, domain string) error
	GetCredentials(entryName string) (username, password, domain string, err error)
	ClearCredentials(entryName string) error
	IsConnectionInList(entryName string) (bool, uintptr)
	IsConnectionActive(entryName string) bool
}
