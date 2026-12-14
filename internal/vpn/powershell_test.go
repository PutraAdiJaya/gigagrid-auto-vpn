package vpn

import (
	"strings"
	"testing"

	"vpnmanager/internal/config"
)

func TestBuildVPNConnectionCommand_Add(t *testing.T) {
	tests := []struct {
		name     string
		profile  ProfileInfo
		psk      string
		wantParts []string
		dontWant []string
	}{
		{
			name: "basic profile",
			profile: ProfileInfo{
				Name:          "Test VPN",
				ServerAddress: "vpn.example.com",
				TunnelType:    config.TunnelAutomatic,
				AuthMethod:    config.AuthMSCHAPv2,
			},
			wantParts: []string{
				"Add-VpnConnection",
				"-Name 'Test VPN'",
				"-ServerAddress 'vpn.example.com'",
				"-TunnelType Automatic",
				"-AuthenticationMethod MSChapv2",
			},
			dontWant: []string{
				"-Force",
				"$true",
				"$false",
			},
		},
		{
			name: "with remember credentials (switch on Add)",
			profile: ProfileInfo{
				Name:           "My VPN",
				ServerAddress:  "server.com",
				TunnelType:     config.TunnelIKEv2,
				AuthMethod:     config.AuthEAP,
				RememberCreds:  true,
				SplitTunneling: true,
			},
			wantParts: []string{
				"Add-VpnConnection",
				"-Name 'My VPN'",
				"-TunnelType Ikev2",
				"-RememberCredential",
				"-SplitTunneling",
			},
			dontWant: []string{
				"-RememberCredential $true",
				"-SplitTunneling $true",
			},
		},
		{
			name: "L2TP with PSK",
			profile: ProfileInfo{
				Name:          "L2TP Test",
				ServerAddress: "l2tp.example.com",
				TunnelType:    config.TunnelL2TP,
				AuthMethod:    config.AuthMSCHAPv2,
			},
			psk: "secret'key",
			wantParts: []string{
				"Add-VpnConnection",
				"-TunnelType L2tp",
				"-L2tpPsk 'secret''key'",
			},
		},
		{
			name: "all user profile",
			profile: ProfileInfo{
				Name:           "Corp VPN",
				ServerAddress:  "corp.vpn.com",
				TunnelType:     config.TunnelSSTP,
				AllUserProfile: true,
			},
			wantParts: []string{
				"Add-VpnConnection",
				"-AllUserConnection",
			},
		},
		{
			name: "name with special chars",
			profile: ProfileInfo{
				Name:          "Test's \"VPN\" & stuff",
				ServerAddress: "server.com",
				TunnelType:    config.TunnelAutomatic,
			},
			wantParts: []string{
				"-Name 'Test''s \"VPN\" & stuff'",
			},
		},
		{
			name: "without remember credentials",
			profile: ProfileInfo{
				Name:          "No Save",
				ServerAddress: "server.com",
				TunnelType:    config.TunnelAutomatic,
				RememberCreds: false,
			},
			dontWant: []string{
				"-RememberCredential",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := BuildVPNConnectionCommand("Add-VpnConnection", tt.profile, tt.psk, false)
			
			for _, want := range tt.wantParts {
				if !strings.Contains(cmd, want) {
					t.Errorf("command missing %q\nGot: %s", want, cmd)
				}
			}
			
			for _, notWant := range tt.dontWant {
				if strings.Contains(cmd, notWant) {
					t.Errorf("command should not contain %q\nGot: %s", notWant, cmd)
				}
			}
		})
	}
}

func TestBuildVPNConnectionCommand_Set(t *testing.T) {
	tests := []struct {
		name     string
		profile  ProfileInfo
		psk      string
		wantParts []string
		dontWant []string
	}{
		{
			name: "basic update",
			profile: ProfileInfo{
				Name:       "Test VPN",
				TunnelType: config.TunnelAutomatic,
				AuthMethod: config.AuthMSCHAPv2,
			},
			wantParts: []string{
				"Set-VpnConnection",
				"-Name 'Test VPN'",
				"-Force",
			},
			dontWant: []string{
				"-ServerAddress",
			},
		},
		{
			name: "with remember credentials (bool on Set)",
			profile: ProfileInfo{
				Name:          "My VPN",
				TunnelType:    config.TunnelIKEv2,
				RememberCreds: true,
			},
			wantParts: []string{
				"Set-VpnConnection",
				"-RememberCredential $true",
				"-SplitTunneling $false",
			},
		},
		{
			name: "with split tunneling true",
			profile: ProfileInfo{
				Name:           "Split VPN",
				TunnelType:     config.TunnelAutomatic,
				SplitTunneling: true,
			},
			wantParts: []string{
				"-SplitTunneling $true",
			},
		},
		{
			name: "with split tunneling false",
			profile: ProfileInfo{
				Name:           "No Split",
				TunnelType:     config.TunnelAutomatic,
				SplitTunneling: false,
			},
			wantParts: []string{
				"-SplitTunneling $false",
			},
		},
		{
			name: "without remember credentials",
			profile: ProfileInfo{
				Name:          "No Save",
				TunnelType:    config.TunnelAutomatic,
				RememberCreds: false,
			},
			wantParts: []string{
				"-RememberCredential $false",
			},
		},
		{
			name: "all user profile not passed on update",
			profile: ProfileInfo{
				Name:           "Corp VPN",
				TunnelType:     config.TunnelAutomatic,
				AllUserProfile: true,
			},
			dontWant: []string{
				"-AllUserConnection",
			},
		},
		{
			name: "L2TP with PSK on update",
			profile: ProfileInfo{
				Name:       "L2TP",
				TunnelType: config.TunnelL2TP,
			},
			psk: "my'secret",
			wantParts: []string{
				"-TunnelType L2tp",
				"-L2tpPsk 'my''secret'",
			},
		},
		{
			name: "L2TP without PSK on update",
			profile: ProfileInfo{
				Name:       "L2TP No PSK",
				TunnelType: config.TunnelL2TP,
			},
			psk: "",
			dontWant: []string{
				"-L2tpPsk",
			},
		},
		{
			name: "non-L2TP should not have PSK",
			profile: ProfileInfo{
				Name:       "IKEv2",
				TunnelType: config.TunnelIKEv2,
			},
			psk: "ignored",
			dontWant: []string{
				"-L2tpPsk",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := BuildVPNConnectionCommand("Set-VpnConnection", tt.profile, tt.psk, true)
			
			for _, want := range tt.wantParts {
				if !strings.Contains(cmd, want) {
					t.Errorf("command missing %q\nGot: %s", want, cmd)
				}
			}
			
			for _, notWant := range tt.dontWant {
				if strings.Contains(cmd, notWant) {
					t.Errorf("command should not contain %q\nGot: %s", notWant, cmd)
				}
			}
		})
	}
}

func TestBuildDeleteCommand(t *testing.T) {
	tests := []struct {
		name     string
		vpnName  string
		allUser  bool
		wantParts []string
		dontWant []string
	}{
		{
			name:    "user profile",
			vpnName: "My VPN",
			allUser: false,
			wantParts: []string{
				"Remove-VpnConnection",
				"-Name 'My VPN'",
				"-Force",
				"-Confirm:$false",
			},
			dontWant: []string{
				"-AllUserConnection",
			},
		},
		{
			name:    "all user profile",
			vpnName: "Corp VPN",
			allUser: true,
			wantParts: []string{
				"Remove-VpnConnection",
				"-Name 'Corp VPN'",
				"-Force",
				"-AllUserConnection",
			},
		},
		{
			name:    "name with quotes",
			vpnName: "Test's VPN",
			allUser: false,
			wantParts: []string{
				"-Name 'Test''s VPN'",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := BuildDeleteCommand(tt.vpnName, tt.allUser)
			
			for _, want := range tt.wantParts {
				if !strings.Contains(cmd, want) {
					t.Errorf("command missing %q\nGot: %s", want, cmd)
				}
			}
			
			for _, notWant := range tt.dontWant {
				if strings.Contains(cmd, notWant) {
					t.Errorf("command should not contain %q\nGot: %s", notWant, cmd)
				}
			}
		})
	}
}

func TestEscapeForPowerShell(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"with'quote", "with''quote"},
		{"multiple'quotes'here", "multiple''quotes''here"},
		{"no quotes", "no quotes"},
		{"", ""},
		{"'", "''"},
		{"''", "''''"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := escapeForPowerShell(tt.input)
			if got != tt.expected {
				t.Errorf("escapeForPowerShell(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
