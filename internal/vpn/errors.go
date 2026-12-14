package vpn

import "fmt"

// RasDialError represents a rasdial.exe error with user-friendly message
type RasDialError struct {
	Code    int
	Message string
	Hint    string
	Retry   bool // Whether auto-reconnect should retry
}

func (e *RasDialError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("%s (error %d). %s", e.Message, e.Code, e.Hint)
	}
	return fmt.Sprintf("%s (error %d)", e.Message, e.Code)
}

// Map rasdial exit codes to friendly messages
var rasDialErrors = map[int]*RasDialError{
	691: {Code: 691, Message: "Invalid credentials", Hint: "Check your username and password.", Retry: false},
	692: {Code: 692, Message: "Hardware failure", Hint: "", Retry: true},
	645: {Code: 645, Message: "Internal authentication error", Hint: "The server may require different settings.", Retry: false},
	668: {Code: 668, Message: "Connection terminated", Hint: "", Retry: true},
	800: {Code: 800, Message: "VPN tunnel failed", Hint: "Try changing the tunnel type (e.g., PPTP or L2TP).", Retry: true},
	807: {Code: 807, Message: "Connection interrupted", Hint: "Check your network connection.", Retry: true},
	809: {Code: 809, Message: "Network connection failed", Hint: "The VPN server may be unreachable or blocked.", Retry: true},
	812: {Code: 812, Message: "Connection prevented by policy", Hint: "", Retry: false},
	868: {Code: 868, Message: "DNS lookup failed", Hint: "Check the server address or your DNS settings.", Retry: true},
	720: {Code: 720, Message: "No PPP control protocols configured", Hint: "Try a different tunnel type.", Retry: false},
	619: {Code: 619, Message: "Port disconnected", Hint: "", Retry: true},
	628: {Code: 628, Message: "Connection closed by remote server", Hint: "", Retry: true},
	629: {Code: 629, Message: "Disconnected by remote server", Hint: "", Retry: true},
	756: {Code: 756, Message: "Connection already in progress", Hint: "", Retry: false},
}

func GetRasDialError(code int) *RasDialError {
	if err, ok := rasDialErrors[code]; ok {
		return err
	}
	return &RasDialError{Code: code, Message: "Connection failed", Hint: "", Retry: true}
}
