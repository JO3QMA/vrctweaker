package usecase

import (
	"net"
	"strings"
)

// parseOscHubHostIP validates an OSC hub host string and returns its IP literal.
// Only loopback-friendly literals are accepted: IP addresses and "localhost".
func parseOscHubHostIP(host string) (net.IP, error) {
	if strings.ContainsAny(host, "\n\r") {
		return nil, ErrOscHubInvalidHost
	}
	host = strings.TrimSpace(host)
	if host == "" || strings.Contains(host, " ") {
		return nil, ErrOscHubInvalidHost
	}
	if strings.EqualFold(host, "localhost") {
		return net.IPv4(127, 0, 0, 1), nil
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return nil, ErrOscHubInvalidHost
	}
	return ip, nil
}

// OscHubHostIsValid reports whether host is an acceptable OSC hub address
// (IP literal or "localhost"). Forward targets may use non-loopback addresses.
func OscHubHostIsValid(host string) bool {
	_, err := parseOscHubHostIP(host)
	return err == nil
}

// OscHubHostIsLoopback reports whether host binds only to the loopback interface.
// Invalid hosts return false.
func OscHubHostIsLoopback(host string) bool {
	ip, err := parseOscHubHostIP(host)
	if err != nil {
		return false
	}
	return ip.IsLoopback()
}

// OscHubListenHostIsValid reports whether host is allowed as an OSC hub listen address.
func OscHubListenHostIsValid(host string) bool {
	return OscHubHostIsLoopback(host)
}
