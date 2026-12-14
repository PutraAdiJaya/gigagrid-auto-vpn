package vpn

import (
	"context"
	"sync"
	"time"

	"vpnmanager/internal/config"
	"vpnmanager/internal/keychain"
	"vpnmanager/internal/stats"
)

const (
	minReconnectWait = 2 * time.Second
	maxReconnectWait = 5 * time.Minute
	stableThreshold  = 30 * time.Second
	pollInterval     = 3 * time.Second
)

type supervisedConn struct {
	profile       config.VPNProfile
	ctx           context.Context
	cancel        context.CancelFunc
	reconnectWait time.Duration
	lastConnected time.Time
	userStopped   bool
}

type Supervisor struct {
	mu       sync.RWMutex
	conns    map[string]*supervisedConn
	ras      RASManager
	keychain keychain.Keychain
	stats    *stats.Collector
	config   *config.Manager
	logger   *Logger
}

func NewSupervisor(cfg *config.Manager, kc keychain.Keychain, statsCollector *stats.Collector) *Supervisor {
	return NewSupervisorWithLogger(cfg, kc, statsCollector, nil)
}

func NewSupervisorWithLogger(cfg *config.Manager, kc keychain.Keychain, statsCollector *stats.Collector, logger *Logger) *Supervisor {
	ras := NewRASManagerWithLogger(logger)

	return &Supervisor{
		conns:    make(map[string]*supervisedConn),
		ras:      ras,
		keychain: kc,
		stats:    statsCollector,
		config:   cfg,
		logger:   logger,
	}
}

func (s *Supervisor) log(format string, args ...interface{}) {
	if s.logger != nil {
		s.logger.Log("[Supervisor] "+format, args...)
	}
}

func (s *Supervisor) Start(id string) error {
	profile := s.config.GetProfile(id)
	if profile == nil {
		return &RasDialError{Code: 0, Message: "Profile not found", Retry: false}
	}

	s.mu.Lock()
	if existing, ok := s.conns[id]; ok && !existing.userStopped {
		// Check if already connected
		if s.ras.IsConnectionActive(profile.Name) {
			s.log("Start: %s already connected", profile.Name)
			s.mu.Unlock()
			s.stats.SetStatus(id, stats.StatusConnected)
			return nil
		}
		s.mu.Unlock()
		return nil
	}

	// Check if the connection is already active in Windows
	if s.ras.IsConnectionActive(profile.Name) {
		s.log("Start: %s already connected externally", profile.Name)
		ctx, cancel := context.WithCancel(context.Background())
		sc := &supervisedConn{
			profile:       *profile,
			ctx:           ctx,
			cancel:        cancel,
			reconnectWait: minReconnectWait,
			userStopped:   false,
			lastConnected: time.Now(),
		}
		s.conns[id] = sc
		s.mu.Unlock()
		s.stats.SetStatus(id, stats.StatusConnected)
		go s.monitorConnection(sc)
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	sc := &supervisedConn{
		profile:       *profile,
		ctx:           ctx,
		cancel:        cancel,
		reconnectWait: minReconnectWait,
		userStopped:   false,
	}
	s.conns[id] = sc
	s.mu.Unlock()

	s.log("Start: initiating connection for %s", profile.Name)
	s.stats.SetStatus(id, stats.StatusConnecting)

	go s.supervise(sc)

	return nil
}

func (s *Supervisor) Stop(id string) error {
	s.mu.Lock()
	sc, ok := s.conns[id]
	if !ok {
		s.mu.Unlock()
		return nil
	}
	sc.userStopped = true
	sc.cancel()
	profileName := sc.profile.Name
	s.mu.Unlock()

	s.log("Stop: disconnecting %s", profileName)

	// Use rasdial /disconnect
	if err := s.ras.HangUpByName(profileName); err != nil {
		s.log("Stop: HangUpByName error: %v", err)
	}

	s.stats.SetStatus(id, stats.StatusStopped)
	return nil
}

func (s *Supervisor) StopAll() {
	s.mu.RLock()
	ids := make([]string, 0, len(s.conns))
	for id := range s.conns {
		ids = append(ids, id)
	}
	s.mu.RUnlock()

	s.log("StopAll: stopping %d connections", len(ids))

	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			s.Stop(id)
		}(id)
	}
	wg.Wait()
}

func (s *Supervisor) IsRunning(id string) bool {
	s.mu.RLock()
	sc, ok := s.conns[id]
	s.mu.RUnlock()

	if !ok || sc.userStopped {
		return false
	}

	select {
	case <-sc.ctx.Done():
		return false
	default:
		return true
	}
}

func (s *Supervisor) RunningCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, sc := range s.conns {
		if !sc.userStopped {
			select {
			case <-sc.ctx.Done():
			default:
				count++
			}
		}
	}
	return count
}

func (s *Supervisor) GetAllStats() map[string]stats.VPNStats {
	return s.stats.GetAll()
}

func (s *Supervisor) StartAutoStart() error {
	profiles := s.config.GetProfiles()
	for _, p := range profiles {
		if p.AutoStart {
			if err := s.Start(p.ID); err != nil {
				s.log("StartAutoStart: failed to start %s: %v", p.Name, err)
				return err
			}
		}
	}
	return nil
}

func (s *Supervisor) SetPassword(profileID, password string) error {
	return s.keychain.Set(keychain.PasswordKey(profileID), password)
}

func (s *Supervisor) SetPsk(profileID, psk string) error {
	return s.keychain.Set(keychain.PskKey(profileID), psk)
}

func (s *Supervisor) DeleteSecrets(profileID string) error {
	s.keychain.Delete(keychain.PasswordKey(profileID))
	s.keychain.Delete(keychain.PskKey(profileID))
	return nil
}

func (s *Supervisor) supervise(sc *supervisedConn) {
	for {
		select {
		case <-sc.ctx.Done():
			return
		default:
		}

		err := s.connect(sc)
		if err != nil {
			s.log("supervise: connect error for %s: %v", sc.profile.Name, err)
			s.stats.SetError(sc.profile.ID, err.Error())

			// Check if error is non-retryable (e.g., bad credentials)
			if rasErr, ok := err.(*RasDialError); ok && !rasErr.Retry {
				s.log("supervise: non-retryable error %d, stopping auto-reconnect", rasErr.Code)
				s.stats.SetStatus(sc.profile.ID, stats.StatusError)
				return
			}

			if !sc.profile.AutoReconnect || sc.userStopped {
				s.stats.SetStatus(sc.profile.ID, stats.StatusError)
				return
			}

			s.stats.SetStatus(sc.profile.ID, stats.StatusReconnecting)
			s.stats.IncrementReconnect(sc.profile.ID)

			select {
			case <-sc.ctx.Done():
				return
			case <-time.After(sc.reconnectWait):
				sc.reconnectWait = sc.reconnectWait * 2
				if sc.reconnectWait > maxReconnectWait {
					sc.reconnectWait = maxReconnectWait
				}
				continue
			}
		}

		sc.lastConnected = time.Now()
		s.stats.SetStatus(sc.profile.ID, stats.StatusConnected)
		s.stats.ClearError(sc.profile.ID)

		// Monitor connection
		disconnected := s.monitorConnection(sc)
		if !disconnected {
			return // User stopped or cancelled
		}

		// Connection dropped
		if time.Since(sc.lastConnected) > stableThreshold {
			sc.reconnectWait = minReconnectWait
			s.stats.ResetReconnect(sc.profile.ID)
		}

		if !sc.profile.AutoReconnect || sc.userStopped {
			s.stats.SetStatus(sc.profile.ID, stats.StatusStopped)
			return
		}

		s.stats.SetStatus(sc.profile.ID, stats.StatusReconnecting)
		s.stats.IncrementReconnect(sc.profile.ID)

		select {
		case <-sc.ctx.Done():
			return
		case <-time.After(sc.reconnectWait):
			sc.reconnectWait = sc.reconnectWait * 2
			if sc.reconnectWait > maxReconnectWait {
				sc.reconnectWait = maxReconnectWait
			}
		}
	}
}

func (s *Supervisor) connect(sc *supervisedConn) error {
	// First check if already connected
	if s.ras.IsConnectionActive(sc.profile.Name) {
		s.log("connect: %s already connected", sc.profile.Name)
		return nil
	}

	// Get credentials from keychain
	password, _ := s.keychain.Get(keychain.PasswordKey(sc.profile.ID))
	username := sc.profile.Username

	// If no password in keychain, try RAS credentials
	if password == "" {
		rasUser, rasPass, _, err := s.ras.GetCredentials(sc.profile.Name)
		if err == nil {
			s.log("connect: using credentials from RAS phonebook for %s", sc.profile.Name)
			if rasUser != "" {
				username = rasUser
			}
			if rasPass != "" {
				password = rasPass
			}
		}
	}

	s.log("connect: dialing %s", sc.profile.Name)

	_, err := s.ras.Dial(sc.profile.Name, username, password)
	if err != nil {
		return err
	}

	// Verify connection established
	for i := 0; i < 10; i++ {
		select {
		case <-sc.ctx.Done():
			return &RasDialError{Code: 0, Message: "Cancelled", Retry: false}
		case <-time.After(500 * time.Millisecond):
		}

		if s.ras.IsConnectionActive(sc.profile.Name) {
			s.log("connect: %s connected successfully", sc.profile.Name)
			return nil
		}
	}

	// If we get here but no error from rasdial, check one more time
	if s.ras.IsConnectionActive(sc.profile.Name) {
		return nil
	}

	return &RasDialError{Code: 0, Message: "Connection verification failed", Retry: true}
}

// monitorConnection monitors the connection and returns true if it was disconnected
func (s *Supervisor) monitorConnection(sc *supervisedConn) bool {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-sc.ctx.Done():
			return false
		case <-ticker.C:
			if sc.userStopped {
				return false
			}

			if !s.ras.IsConnectionActive(sc.profile.Name) {
				s.log("monitorConnection: %s disconnected", sc.profile.Name)
				s.stats.SetError(sc.profile.ID, "Connection lost")
				return true
			}
		}
	}
}

func (s *Supervisor) UpdateConnectionHandle(profileName string, handle uintptr, localIP, serverIP string) {
	// No longer using handles
}

func (s *Supervisor) SyncWithSystem() {
	// Use rasdial-based connection list
	connections, err := s.ras.ListConnections()
	if err != nil {
		s.log("SyncWithSystem: error listing connections: %v", err)
		return
	}

	activeNames := make(map[string]bool)
	for _, conn := range connections {
		activeNames[conn.Name] = true
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, sc := range s.conns {
		if activeNames[sc.profile.Name] {
			s.stats.SetStatus(sc.profile.ID, stats.StatusConnected)
		} else if !sc.userStopped {
			s.stats.SetStatus(sc.profile.ID, stats.StatusStopped)
		}
	}
}
