package main

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"vpnmanager/internal/autostart"
	"vpnmanager/internal/config"
	"vpnmanager/internal/keychain"
	"vpnmanager/internal/stats"
	"vpnmanager/internal/vpn"
)

type App struct {
	unsaved       atomic.Bool
	quitConfirmed atomic.Bool
	hidden        atomic.Bool
	tray          trayState

	ctx         context.Context
	configMgr   *config.Manager
	keychain    keychain.Keychain
	stats       *stats.Collector
	supervisor  *vpn.Supervisor
	autostart   autostart.AutoStart
	logger      *vpn.Logger
}

func NewApp() *App {
	a := &App{}
	if mgr, err := config.NewManager(); err == nil {
		a.configMgr = mgr
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	var err error
	if a.configMgr == nil {
		a.configMgr, err = config.NewManager()
		if err != nil {
			runtime.LogError(ctx, fmt.Sprintf("Failed to init config: %v", err))
		}
	}

	a.keychain, err = keychain.New()
	if err != nil {
		runtime.LogWarning(ctx, fmt.Sprintf("Keychain not available: %v", err))
	}

	// Initialize logger for RAS debugging
	a.logger, err = vpn.NewLogger()
	if err != nil {
		runtime.LogWarning(ctx, fmt.Sprintf("Logger not available: %v", err))
	}

	a.stats = stats.NewCollector()
	a.supervisor = vpn.NewSupervisorWithLogger(a.configMgr, a.keychain, a.stats, a.logger)
	a.autostart = autostart.New()

	a.supervisor.StartAutoStart()

	a.startTray()
	if a.startHidden() {
		a.hidden.Store(true)
		go func() {
			time.Sleep(3 * time.Second)
			if !a.tray.ready.Load() {
				a.ShowWindow()
			}
		}()
	}

	go a.emitStatsLoop()
}

func (a *App) shutdown(ctx context.Context) {
	if a.supervisor != nil {
		a.supervisor.StopAll()
	}
	if a.logger != nil {
		a.logger.Close()
	}
	a.stopTray()
}

func (a *App) emitStatsLoop() {
	for {
		select {
		case <-a.ctx.Done():
			return
		default:
			a.windowTick()
			if !a.hidden.Load() {
				allStats := a.supervisor.GetAllStats()
				runtime.EventsEmit(a.ctx, "stats:update", allStats)
			}

			select {
			case <-a.ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

type VPNProfileInput struct {
	ID              string `json:"id,omitempty"`
	Name            string `json:"name"`
	ServerAddress   string `json:"serverAddress"`
	TunnelType      string `json:"tunnelType"`
	AuthMethod      string `json:"authMethod"`
	EncryptionLevel string `json:"encryptionLevel"`
	L2tpPsk         string `json:"l2tpPsk,omitempty"`
	SplitTunneling  bool   `json:"splitTunneling"`
	RememberCreds   bool   `json:"rememberCredentials"`
	DNSSuffix       string `json:"dnsSuffix,omitempty"`
	Username        string `json:"username,omitempty"`
	Password        string `json:"password,omitempty"`
	AutoStart       bool   `json:"autoStart"`
	AutoReconnect   bool   `json:"autoReconnect"`
	AllUserProfile  bool   `json:"allUserProfile"`
}

func (a *App) GetProfiles() []config.VPNProfile {
	return a.configMgr.GetProfiles()
}

func (a *App) GetProfile(id string) *config.VPNProfile {
	return a.configMgr.GetProfile(id)
}

func (a *App) CreateProfile(input VPNProfileInput) (string, error) {
	id := uuid.New().String()

	profile := config.VPNProfile{
		ID:              id,
		Name:            input.Name,
		ServerAddress:   input.ServerAddress,
		TunnelType:      config.TunnelType(input.TunnelType),
		AuthMethod:      config.AuthMethod(input.AuthMethod),
		EncryptionLevel: config.EncryptionLevel(input.EncryptionLevel),
		SplitTunneling:  input.SplitTunneling,
		RememberCreds:   input.RememberCreds,
		DNSSuffix:       input.DNSSuffix,
		Username:        input.Username,
		AutoStart:       input.AutoStart,
		AutoReconnect:   input.AutoReconnect,
		AllUserProfile:  input.AllUserProfile,
	}

	rasProfile := vpn.ProfileInfo{
		Name:            input.Name,
		ServerAddress:   input.ServerAddress,
		TunnelType:      config.TunnelType(input.TunnelType),
		AuthMethod:      config.AuthMethod(input.AuthMethod),
		EncryptionLevel: config.EncryptionLevel(input.EncryptionLevel),
		SplitTunneling:  input.SplitTunneling,
		RememberCreds:   input.RememberCreds,
		DNSSuffix:       input.DNSSuffix,
		AllUserProfile:  input.AllUserProfile,
	}

	ras := vpn.NewRASManagerWithLogger(a.logger)
	if err := ras.CreateProfile(rasProfile, input.L2tpPsk); err != nil {
		return "", err
	}

	if err := a.configMgr.AddProfile(profile); err != nil {
		return "", err
	}

	// Store credentials in both RAS phonebook and app keychain
	if input.RememberCreds && (input.Username != "" || input.Password != "") {
		if err := ras.SetCredentials(input.Name, input.Username, input.Password, ""); err != nil {
			runtime.LogWarning(a.ctx, fmt.Sprintf("Failed to set RAS credentials: %v", err))
		}
	}

	if input.Password != "" {
		a.supervisor.SetPassword(id, input.Password)
	}
	if input.L2tpPsk != "" {
		a.supervisor.SetPsk(id, input.L2tpPsk)
	}

	return id, nil
}

func (a *App) UpdateProfile(input VPNProfileInput) error {
	profile := config.VPNProfile{
		ID:              input.ID,
		Name:            input.Name,
		ServerAddress:   input.ServerAddress,
		TunnelType:      config.TunnelType(input.TunnelType),
		AuthMethod:      config.AuthMethod(input.AuthMethod),
		EncryptionLevel: config.EncryptionLevel(input.EncryptionLevel),
		SplitTunneling:  input.SplitTunneling,
		RememberCreds:   input.RememberCreds,
		DNSSuffix:       input.DNSSuffix,
		Username:        input.Username,
		AutoStart:       input.AutoStart,
		AutoReconnect:   input.AutoReconnect,
		AllUserProfile:  input.AllUserProfile,
	}

	rasProfile := vpn.ProfileInfo{
		Name:            input.Name,
		ServerAddress:   input.ServerAddress,
		TunnelType:      config.TunnelType(input.TunnelType),
		AuthMethod:      config.AuthMethod(input.AuthMethod),
		EncryptionLevel: config.EncryptionLevel(input.EncryptionLevel),
		SplitTunneling:  input.SplitTunneling,
		RememberCreds:   input.RememberCreds,
		DNSSuffix:       input.DNSSuffix,
		AllUserProfile:  input.AllUserProfile,
	}

	ras := vpn.NewRASManagerWithLogger(a.logger)
	if err := ras.UpdateProfile(rasProfile, input.L2tpPsk); err != nil {
		return err
	}

	if err := a.configMgr.UpdateProfile(profile); err != nil {
		return err
	}

	// Update credentials in RAS phonebook and app keychain
	if input.RememberCreds && (input.Username != "" || input.Password != "") {
		if err := ras.SetCredentials(input.Name, input.Username, input.Password, ""); err != nil {
			runtime.LogWarning(a.ctx, fmt.Sprintf("Failed to set RAS credentials: %v", err))
		}
	} else if !input.RememberCreds {
		// Clear credentials if remember is disabled
		if err := ras.ClearCredentials(input.Name); err != nil {
			runtime.LogWarning(a.ctx, fmt.Sprintf("Failed to clear RAS credentials: %v", err))
		}
	}

	if input.Password != "" {
		a.supervisor.SetPassword(input.ID, input.Password)
	}
	if input.L2tpPsk != "" {
		a.supervisor.SetPsk(input.ID, input.L2tpPsk)
	}

	return nil
}

func (a *App) DeleteProfile(id string) error {
	profile := a.configMgr.GetProfile(id)
	if profile == nil {
		return fmt.Errorf("profile not found")
	}

	a.supervisor.Stop(id)
	a.supervisor.DeleteSecrets(id)
	a.stats.Delete(id)

	ras := vpn.NewRASManagerWithLogger(a.logger)
	
	// Clear credentials from RAS phonebook before deleting
	if err := ras.ClearCredentials(profile.Name); err != nil {
		runtime.LogWarning(a.ctx, fmt.Sprintf("Failed to clear RAS credentials: %v", err))
	}
	
	if err := ras.DeleteProfile(profile.Name, profile.AllUserProfile); err != nil {
		runtime.LogWarning(a.ctx, fmt.Sprintf("Failed to delete Windows VPN profile: %v", err))
	}

	return a.configMgr.DeleteProfile(id)
}

func (a *App) ConnectVPN(id string) error {
	return a.supervisor.Start(id)
}

func (a *App) DisconnectVPN(id string) error {
	return a.supervisor.Stop(id)
}

func (a *App) ConnectAll() error {
	profiles := a.configMgr.GetProfiles()
	for _, p := range profiles {
		if err := a.supervisor.Start(p.ID); err != nil {
			runtime.LogError(a.ctx, fmt.Sprintf("Failed to connect %s: %v", p.Name, err))
		}
	}
	return nil
}

func (a *App) DisconnectAll() {
	a.supervisor.StopAll()
}

func (a *App) GetVPNStats(id string) stats.VPNStats {
	return a.stats.Get(id)
}

func (a *App) GetAllStats() map[string]stats.VPNStats {
	return a.stats.GetAll()
}

func (a *App) IsRunning(id string) bool {
	return a.supervisor.IsRunning(id)
}

func (a *App) RunningCount() int {
	return a.supervisor.RunningCount()
}

func (a *App) GetSettings() config.AppSettings {
	return a.configMgr.GetSettings()
}

func (a *App) UpdateSettings(settings config.AppSettings) error {
	oldSettings := a.configMgr.GetSettings()

	if err := a.configMgr.UpdateSettings(settings); err != nil {
		return err
	}

	if settings.StartOnBoot != oldSettings.StartOnBoot {
		if settings.StartOnBoot {
			exePath, err := os.Executable()
			if err == nil {
				a.autostart.Enable(exePath)
			}
		} else {
			a.autostart.Disable()
		}
	}

	return nil
}

func (a *App) GetConfigPath() string {
	return a.configMgr.GetConfigPath()
}

func (a *App) IsStartOnBootEnabled() bool {
	return a.autostart.IsEnabled()
}

func (a *App) ListSystemVPNProfiles() ([]vpn.ProfileInfo, error) {
	ras := vpn.NewRASManagerWithLogger(a.logger)
	return ras.ListProfiles()
}

// SetProfileCredentials sets credentials for an existing Windows VPN profile
// This can be used for profiles that already exist in Windows (e.g. created outside the app)
func (a *App) SetProfileCredentials(profileName, username, password string) error {
	ras := vpn.NewRASManagerWithLogger(a.logger)
	return ras.SetCredentials(profileName, username, password, "")
}

func (a *App) GetLogPath() string {
	if a.logger != nil {
		return a.logger.GetLogPath()
	}
	return ""
}
