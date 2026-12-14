//go:build windows

package vpn

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"vpnmanager/internal/config"
)

var (
	rasapi32          = syscall.NewLazyDLL("rasapi32.dll")
	rasSetCredentials = rasapi32.NewProc("RasSetCredentialsW")
	rasGetCredentials = rasapi32.NewProc("RasGetCredentialsW")
)

const (
	unlen = 256
	pwlen = 256
	dnlen = 15

	rasCS_Connected    = 0x2000
	rasCS_Disconnected = 0x2001
	rasCS_Connecting   = 0x0001

	rascmUserName = 0x00000001
	rascmPassword = 0x00000002
	rascmDomain   = 0x00000004
)

// RASCREDENTIALSW: 1068 bytes (4-byte packed)
type rasCredentialsW struct {
	DwSize     uint32
	DwMask     uint32
	SzUserName [unlen + 1]uint16
	SzPassword [pwlen + 1]uint16
	SzDomain   [dnlen + 1]uint16
}

const rasCredentialsWSize = 1068


type windowsRAS struct {
	logger *Logger
}

func NewRASManager() RASManager {
	return NewRASManagerWithLogger(nil)
}

func NewRASManagerWithLogger(logger *Logger) RASManager {
	return &windowsRAS{logger: logger}
}

func (r *windowsRAS) log(format string, args ...interface{}) {
	if r.logger != nil {
		r.logger.Log(format, args...)
	}
}

// runPowerShell runs a PowerShell command with proper flags
func (r *windowsRAS) runPowerShell(command string) ([]byte, error) {
	cmd := exec.Command("powershell.exe",
		"-NoProfile",
		"-NonInteractive",
		"-ExecutionPolicy", "Bypass",
		"-Command", command)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	return cmd.CombinedOutput()
}

// ListConnections returns active VPN connections using rasdial.exe
func (r *windowsRAS) ListConnections() ([]ConnectionInfo, error) {
	r.log("ListConnections: using rasdial.exe")

	cmd := exec.Command("rasdial.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}
	output, _ := cmd.CombinedOutput()

	lines := strings.Split(string(output), "\n")
	var conns []ConnectionInfo

	inConnectionList := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip headers
		if strings.Contains(line, "Connected to") {
			inConnectionList = true
			continue
		}
		if strings.Contains(line, "No connections") || strings.Contains(line, "Command completed") {
			continue
		}
		if strings.HasPrefix(line, "----") {
			continue
		}
		// Connection names appear after "Connected to" line
		if inConnectionList && !strings.Contains(line, ":") && !strings.HasPrefix(line, " ") {
			conns = append(conns, ConnectionInfo{
				Name:   line,
				Handle: 0, // No handle in rasdial mode
			})
			r.log("ListConnections: found %s", line)
		}
	}

	return conns, nil
}

// GetConnectionStatus checks if a VPN is connected using PowerShell
func (r *windowsRAS) GetConnectionStatus(handle uintptr) (*ConnectionStatus, error) {
	// In rasdial mode, we use GetConnectionStatusByName instead
	return &ConnectionStatus{
		ConnectionState: rasCS_Disconnected,
	}, nil
}

// GetConnectionStatusByName checks connection status via PowerShell
func (r *windowsRAS) GetConnectionStatusByName(entryName string) (*ConnectionStatus, error) {
	r.log("GetConnectionStatusByName: checking %s", entryName)

	// First try rasdial output (faster)
	conns, _ := r.ListConnections()
	for _, c := range conns {
		if strings.EqualFold(c.Name, entryName) {
			return &ConnectionStatus{
				ConnectionState: rasCS_Connected,
			}, nil
		}
	}

	// Fallback to PowerShell
	cmd := fmt.Sprintf("(Get-VpnConnection -Name '%s' -ErrorAction SilentlyContinue).ConnectionStatus",
		escapeForPowerShell(entryName))
	output, err := r.runPowerShell(cmd)
	if err != nil {
		return &ConnectionStatus{ConnectionState: rasCS_Disconnected}, nil
	}

	status := strings.TrimSpace(string(output))
	var state uint32 = rasCS_Disconnected
	switch status {
	case "Connected":
		state = rasCS_Connected
	case "Connecting":
		state = rasCS_Connecting
	}

	return &ConnectionStatus{ConnectionState: state}, nil
}

func (r *windowsRAS) GetConnectionStatistics(handle uintptr) (*ConnectionStatistics, error) {
	// Statistics not available in rasdial mode
	return &ConnectionStatistics{}, nil
}

// Dial connects using rasdial.exe
func (r *windowsRAS) Dial(entryName, username, password string) (uintptr, error) {
	r.log("Dial: connecting %s with rasdial.exe (user=%s)", entryName, username)

	args := []string{entryName}
	if username != "" {
		args = append(args, username)
		if password != "" {
			args = append(args, password)
		}
	}

	cmd := exec.Command("rasdial.exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	output, err := cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(output))

	// Log without password
	maskedArgs := make([]string, len(args))
	copy(maskedArgs, args)
	if len(maskedArgs) > 2 {
		maskedArgs[2] = "****"
	}
	r.log("Dial: rasdial %v -> output=%s", maskedArgs, outputStr)

	if err != nil {
		// Extract error code from exit status
		exitCode := 1
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}

		rasErr := GetRasDialError(exitCode)
		r.log("Dial: failed with error %d: %s", exitCode, rasErr.Message)
		return 0, rasErr
	}

	// Success - return 0 handle (we use name-based operations)
	r.log("Dial: connected successfully")
	return 0, nil
}

// HangUp disconnects (best-effort, silent)
func (r *windowsRAS) HangUp(handle uintptr) error {
	// In rasdial mode, we don't use handles
	return nil
}

// HangUpByName disconnects using rasdial.exe
func (r *windowsRAS) HangUpByName(entryName string) error {
	r.log("HangUpByName: disconnecting %s", entryName)

	cmd := exec.Command("rasdial.exe", entryName, "/disconnect")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}

	output, err := cmd.CombinedOutput()
	r.log("HangUpByName: output=%s", strings.TrimSpace(string(output)))

	if err != nil {
		// Log but don't fail - disconnect errors are usually harmless
		r.log("HangUpByName: rasdial /disconnect returned error (may be already disconnected)")
	}

	return nil
}

// ListProfiles returns VPN profiles from PowerShell
func (r *windowsRAS) ListProfiles() ([]ProfileInfo, error) {
	r.log("ListProfiles: using Get-VpnConnection")

	output, err := r.runPowerShell("Get-VpnConnection | ConvertTo-Json -Depth 1")
	if err != nil {
		r.log("ListProfiles: PowerShell error: %v", err)
		return nil, fmt.Errorf("failed to list VPN profiles: %w", err)
	}

	output = bytes.TrimSpace(output)
	if len(output) == 0 {
		r.log("ListProfiles: no profiles found")
		return nil, nil
	}

	profiles, err := parseVPNConnectionsJSON(string(output))
	r.log("ListProfiles: found %d profiles", len(profiles))
	return profiles, err
}

// GetProfile returns a single VPN profile's current settings
func (r *windowsRAS) GetProfile(name string) (*ProfileInfo, error) {
	r.log("GetProfile: getting %s", name)

	cmd := fmt.Sprintf("Get-VpnConnection -Name '%s' -ErrorAction SilentlyContinue | ConvertTo-Json -Depth 1",
		escapeForPowerShell(name))
	output, err := r.runPowerShell(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}

	output = bytes.TrimSpace(output)
	if len(output) == 0 {
		return nil, fmt.Errorf("profile not found: %s", name)
	}

	profiles, err := parseVPNConnectionsJSON(string(output))
	if err != nil || len(profiles) == 0 {
		return nil, fmt.Errorf("failed to parse profile: %w", err)
	}

	return &profiles[0], nil
}

func parseVPNConnectionsJSON(jsonStr string) ([]ProfileInfo, error) {
	var profiles []ProfileInfo

	lines := strings.Split(jsonStr, "\n")
	var current ProfileInfo
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, `"Name"`) {
			if current.Name != "" {
				profiles = append(profiles, current)
			}
			current = ProfileInfo{}
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				current.Name = strings.Trim(strings.TrimSuffix(strings.TrimSpace(parts[1]), ","), `"`)
			}
		} else if strings.HasPrefix(line, `"ServerAddress"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				current.ServerAddress = strings.Trim(strings.TrimSuffix(strings.TrimSpace(parts[1]), ","), `"`)
			}
		} else if strings.HasPrefix(line, `"TunnelType"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.Trim(strings.TrimSuffix(strings.TrimSpace(parts[1]), ","), `"`)
				current.TunnelType = config.TunnelType(val)
			}
		} else if strings.HasPrefix(line, `"EncryptionLevel"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.Trim(strings.TrimSuffix(strings.TrimSpace(parts[1]), ","), `"`)
				current.EncryptionLevel = config.EncryptionLevel(val)
			}
		} else if strings.HasPrefix(line, `"AuthenticationMethod"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				// Handle array format: ["Pap", "Chap", ...]
				val := strings.TrimSuffix(strings.TrimSpace(parts[1]), ",")
				val = strings.Trim(val, "[]\"")
				if strings.Contains(val, "MSChapv2") || strings.Contains(val, "MsChapv2") {
					current.AuthMethod = config.AuthMSCHAPv2
				} else if strings.Contains(val, "Eap") {
					current.AuthMethod = config.AuthEAP
				} else if strings.Contains(val, "Pap") {
					current.AuthMethod = config.AuthPAP
				} else if strings.Contains(val, "Chap") {
					current.AuthMethod = config.AuthCHAP
				}
			}
		} else if strings.HasPrefix(line, `"AllUserConnection"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.TrimSuffix(strings.TrimSpace(parts[1]), ",")
				current.AllUserProfile = val == "true"
			}
		} else if strings.HasPrefix(line, `"SplitTunneling"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.TrimSuffix(strings.TrimSpace(parts[1]), ",")
				current.SplitTunneling = val == "true"
			}
		} else if strings.HasPrefix(line, `"RememberCredential"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				val := strings.TrimSuffix(strings.TrimSpace(parts[1]), ",")
				current.RememberCreds = val == "true"
			}
		} else if strings.HasPrefix(line, `"DnsSuffix"`) {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				current.DNSSuffix = strings.Trim(strings.TrimSuffix(strings.TrimSpace(parts[1]), ","), `"`)
			}
		}
	}
	if current.Name != "" {
		profiles = append(profiles, current)
	}

	return profiles, nil
}

func (r *windowsRAS) CreateProfile(profile ProfileInfo, psk string) error {
	psCmd := BuildVPNConnectionCommand("Add-VpnConnection", profile, psk, false)

	r.log("CreateProfile: %s", profile.Name)

	output, err := r.runPowerShell(psCmd)
	if err != nil {
		r.log("CreateProfile: error: %v, output: %s", err, string(output))
		return fmt.Errorf("failed to create VPN profile: %w: %s", err, string(output))
	}

	r.log("CreateProfile: success")
	return nil
}

func (r *windowsRAS) UpdateProfile(profile ProfileInfo, psk string) error {
	psCmd := BuildVPNConnectionCommand("Set-VpnConnection", profile, psk, true)

	r.log("UpdateProfile: %s", profile.Name)

	output, err := r.runPowerShell(psCmd)
	if err != nil {
		r.log("UpdateProfile: error: %v, output: %s", err, string(output))
		return fmt.Errorf("failed to update VPN profile: %w: %s", err, string(output))
	}

	r.log("UpdateProfile: success")
	return nil
}

func (r *windowsRAS) DeleteProfile(name string, allUser bool) error {
	psCmd := BuildDeleteCommand(name, allUser)

	r.log("DeleteProfile: %s", name)

	output, err := r.runPowerShell(psCmd)
	if err != nil {
		r.log("DeleteProfile: error: %v, output: %s", err, string(output))
		return fmt.Errorf("failed to delete VPN profile: %w: %s", err, string(output))
	}

	r.log("DeleteProfile: success")
	return nil
}

func (r *windowsRAS) SetCredentials(entryName, username, password, domain string) error {
	var creds rasCredentialsW
	creds.DwSize = rasCredentialsWSize
	creds.DwMask = 0

	if username != "" {
		creds.DwMask |= rascmUserName
		usernameW, _ := syscall.UTF16FromString(username)
		copy(creds.SzUserName[:], usernameW)
	}

	if password != "" {
		creds.DwMask |= rascmPassword
		passwordW, _ := syscall.UTF16FromString(password)
		copy(creds.SzPassword[:], passwordW)
	}

	if domain != "" {
		creds.DwMask |= rascmDomain
		domainW, _ := syscall.UTF16FromString(domain)
		copy(creds.SzDomain[:], domainW)
	}

	if creds.DwMask == 0 {
		r.log("SetCredentials: no credentials to set for %s", entryName)
		return nil
	}

	entryNameW, _ := syscall.UTF16FromString(entryName)

	r.log("SetCredentials: entry=%s, dwMask=0x%x", entryName, creds.DwMask)

	ret, _, _ := rasSetCredentials.Call(
		0,
		uintptr(unsafe.Pointer(&entryNameW[0])),
		uintptr(unsafe.Pointer(&creds)),
		0,
	)

	r.log("SetCredentials: ret=%d", ret)

	if ret != 0 {
		// Log but don't fail - credentials can be passed directly to rasdial
		r.log("SetCredentials: RasSetCredentials returned %d (non-fatal)", ret)
	}

	return nil
}

func (r *windowsRAS) GetCredentials(entryName string) (username, password, domain string, err error) {
	var creds rasCredentialsW
	creds.DwSize = rasCredentialsWSize
	creds.DwMask = rascmUserName | rascmPassword | rascmDomain

	entryNameW, _ := syscall.UTF16FromString(entryName)

	r.log("GetCredentials: entry=%s", entryName)

	ret, _, _ := rasGetCredentials.Call(
		0,
		uintptr(unsafe.Pointer(&entryNameW[0])),
		uintptr(unsafe.Pointer(&creds)),
	)

	r.log("GetCredentials: ret=%d, dwMask=0x%x", ret, creds.DwMask)

	if ret != 0 {
		return "", "", "", fmt.Errorf("RasGetCredentials failed: %d", ret)
	}

	if creds.DwMask&rascmUserName != 0 {
		username = syscall.UTF16ToString(creds.SzUserName[:])
	}
	if creds.DwMask&rascmPassword != 0 {
		password = syscall.UTF16ToString(creds.SzPassword[:])
	}
	if creds.DwMask&rascmDomain != 0 {
		domain = syscall.UTF16ToString(creds.SzDomain[:])
	}

	r.log("GetCredentials: found username=%v, password=%v, domain=%v",
		username != "", password != "", domain != "")

	return username, password, domain, nil
}

func (r *windowsRAS) ClearCredentials(entryName string) error {
	var creds rasCredentialsW
	creds.DwSize = rasCredentialsWSize
	creds.DwMask = rascmUserName | rascmPassword | rascmDomain

	entryNameW, _ := syscall.UTF16FromString(entryName)

	r.log("ClearCredentials: entry=%s", entryName)

	ret, _, _ := rasSetCredentials.Call(
		0,
		uintptr(unsafe.Pointer(&entryNameW[0])),
		uintptr(unsafe.Pointer(&creds)),
		1, // fClearCredentials = TRUE
	)

	r.log("ClearCredentials: ret=%d", ret)

	if ret != 0 {
		r.log("ClearCredentials: RasSetCredentials returned %d (non-fatal)", ret)
	}

	return nil
}

func IsConnected(state uint32) bool {
	return state == rasCS_Connected
}

func IsConnecting(state uint32) bool {
	return state == rasCS_Connecting || (state >= 1 && state < rasCS_Connected && state != rasCS_Disconnected)
}

func IsDisconnected(state uint32) bool {
	return state == rasCS_Disconnected || state == 0
}

// IsConnectionInList checks if a connection is active
func (r *windowsRAS) IsConnectionInList(entryName string) (bool, uintptr) {
	conns, err := r.ListConnections()
	if err != nil {
		return false, 0
	}

	for _, c := range conns {
		if strings.EqualFold(c.Name, entryName) {
			return true, 0
		}
	}
	return false, 0
}

// IsConnectionActive checks connection status via PowerShell
func (r *windowsRAS) IsConnectionActive(entryName string) bool {
	status, err := r.GetConnectionStatusByName(entryName)
	if err != nil {
		return false
	}
	return IsConnected(status.ConnectionState)
}

// RasSelfTest runs diagnostic tests
func (r *windowsRAS) RasSelfTest() string {
	var results strings.Builder

	results.WriteString("=== RAS Self-Test (v7 - rasdial.exe mode) ===\n\n")

	// Test rasdial.exe
	results.WriteString("rasdial.exe availability:\n")
	cmd := exec.Command("rasdial.exe")
	output, _ := cmd.CombinedOutput()
	if strings.Contains(string(output), "No connections") || strings.Contains(string(output), "Connected to") {
		results.WriteString("  rasdial.exe: OK\n")
	} else {
		results.WriteString(fmt.Sprintf("  rasdial.exe: output=%s\n", strings.TrimSpace(string(output))))
	}

	// Test PowerShell
	results.WriteString("\nPowerShell Get-VpnConnection:\n")
	psOutput, err := r.runPowerShell("Get-VpnConnection | Select-Object Name, TunnelType, ConnectionStatus | Format-Table -AutoSize")
	if err == nil {
		results.WriteString(fmt.Sprintf("  %s\n", strings.TrimSpace(string(psOutput))))
	} else {
		results.WriteString(fmt.Sprintf("  Error: %v\n", err))
	}

	// List current connections
	results.WriteString("\nActive connections (via rasdial):\n")
	conns, err := r.ListConnections()
	if err != nil {
		results.WriteString(fmt.Sprintf("  Error: %v\n", err))
	} else if len(conns) == 0 {
		results.WriteString("  None\n")
	} else {
		for _, c := range conns {
			results.WriteString(fmt.Sprintf("  - %s\n", c.Name))
		}
	}

	r.log("RasSelfTest results:\n%s", results.String())
	return results.String()
}
