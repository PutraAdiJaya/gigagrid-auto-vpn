package vpn

import (
	"fmt"
	"strings"

	"vpnmanager/internal/config"
)

// escapeForPowerShell escapes a string for safe use in PowerShell single-quoted strings
// In single-quoted strings, only ' needs escaping (doubled to '')
func escapeForPowerShell(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// BuildVPNConnectionCommand builds a PowerShell command for Add-VpnConnection or Set-VpnConnection
// Exported for testing
func BuildVPNConnectionCommand(cmdlet string, profile ProfileInfo, psk string, isUpdate bool) string {
	var parts []string

	// Command with name (always required)
	parts = append(parts, cmdlet)
	parts = append(parts, fmt.Sprintf("-Name '%s'", escapeForPowerShell(profile.Name)))

	// ServerAddress: required for Add, not used for Set
	if !isUpdate && profile.ServerAddress != "" {
		parts = append(parts, fmt.Sprintf("-ServerAddress '%s'", escapeForPowerShell(profile.ServerAddress)))
	}

	// TunnelType
	tunnelType := ""
	switch profile.TunnelType {
	case config.TunnelAutomatic:
		tunnelType = "Automatic"
	case config.TunnelIKEv2:
		tunnelType = "Ikev2"
	case config.TunnelSSTP:
		tunnelType = "Sstp"
	case config.TunnelL2TP:
		tunnelType = "L2tp"
	case config.TunnelPPTP:
		tunnelType = "Pptp"
	}
	if tunnelType != "" {
		parts = append(parts, fmt.Sprintf("-TunnelType %s", tunnelType))
	}

	// L2tpPsk: only valid for L2tp tunnel type
	if profile.TunnelType == config.TunnelL2TP && psk != "" {
		parts = append(parts, fmt.Sprintf("-L2tpPsk '%s'", escapeForPowerShell(psk)))
	}

	// AuthenticationMethod
	authMethod := ""
	switch profile.AuthMethod {
	case config.AuthMSCHAPv2:
		authMethod = "MSChapv2"
	case config.AuthEAP:
		authMethod = "Eap"
	case config.AuthPAP:
		authMethod = "Pap"
	case config.AuthCHAP:
		authMethod = "Chap"
	}
	if authMethod != "" {
		parts = append(parts, fmt.Sprintf("-AuthenticationMethod %s", authMethod))
	}

	// EncryptionLevel
	encLevel := ""
	switch profile.EncryptionLevel {
	case config.EncryptionOptional:
		encLevel = "Optional"
	case config.EncryptionRequired:
		encLevel = "Required"
	case config.EncryptionMaximum:
		encLevel = "Maximum"
	case config.EncryptionNoEncrypt:
		encLevel = "NoEncryption"
	}
	if encLevel != "" {
		parts = append(parts, fmt.Sprintf("-EncryptionLevel %s", encLevel))
	}

	// SplitTunneling:
	// - Add-VpnConnection: switch (presence means $true)
	// - Set-VpnConnection: bool parameter (needs $true/$false)
	if isUpdate {
		if profile.SplitTunneling {
			parts = append(parts, "-SplitTunneling $true")
		} else {
			parts = append(parts, "-SplitTunneling $false")
		}
	} else {
		if profile.SplitTunneling {
			parts = append(parts, "-SplitTunneling")
		}
	}

	// RememberCredential:
	// - Add-VpnConnection: switch (presence means $true)
	// - Set-VpnConnection: bool parameter (needs $true/$false)
	if isUpdate {
		if profile.RememberCreds {
			parts = append(parts, "-RememberCredential $true")
		} else {
			parts = append(parts, "-RememberCredential $false")
		}
	} else {
		if profile.RememberCreds {
			parts = append(parts, "-RememberCredential")
		}
	}

	// DnsSuffix
	if profile.DNSSuffix != "" {
		parts = append(parts, fmt.Sprintf("-DnsSuffix '%s'", escapeForPowerShell(profile.DNSSuffix)))
	}

	// AllUserConnection:
	// - Add-VpnConnection: switch
	// - Set-VpnConnection: not supported (can't change after creation)
	// - Remove-VpnConnection: switch (to identify all-user profile)
	if !isUpdate && profile.AllUserProfile {
		parts = append(parts, "-AllUserConnection")
	}

	// Force: always add for Set/Remove to avoid prompts
	if isUpdate {
		parts = append(parts, "-Force")
	}

	return strings.Join(parts, " ")
}

// BuildDeleteCommand builds a PowerShell command for Remove-VpnConnection
// Exported for testing
func BuildDeleteCommand(name string, allUser bool) string {
	var parts []string
	parts = append(parts, "Remove-VpnConnection")
	parts = append(parts, fmt.Sprintf("-Name '%s'", escapeForPowerShell(name)))
	parts = append(parts, "-Force")
	parts = append(parts, "-Confirm:$false")
	if allUser {
		parts = append(parts, "-AllUserConnection")
	}
	return strings.Join(parts, " ")
}
