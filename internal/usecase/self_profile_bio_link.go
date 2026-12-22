package usecase

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/idna"
)

func canonicalizeSelfProfileBioLink(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if strings.ContainsAny(s, "\n\r") {
		return "", fmt.Errorf("bio link must not contain line breaks")
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("bio link must be a valid URL")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("bio link must use http or https")
	}
	host, err := canonicalizeBioLinkHost(u.Hostname())
	if err != nil {
		return "", err
	}
	port := u.Port()
	if port != "" {
		parsedPort, portErr := strconv.ParseUint(port, 10, 16)
		if portErr != nil {
			return "", fmt.Errorf("bio link port must be valid")
		}
		if (u.Scheme == "http" && parsedPort == 80) || (u.Scheme == "https" && parsedPort == 443) {
			port = ""
		} else {
			port = strconv.FormatUint(parsedPort, 10)
		}
	}
	switch {
	case port != "":
		u.Host = net.JoinHostPort(host, port)
	case strings.Contains(host, ":"):
		u.Host = "[" + host + "]"
	default:
		u.Host = host
	}
	resolveBioLinkPath(u)
	return u.String(), nil
}

func canonicalizeBioLinkHost(rawHost string) (string, error) {
	if strings.Contains(rawHost, ":") {
		addr, err := netip.ParseAddr(rawHost)
		if err != nil || !addr.Is6() || addr.Zone() != "" {
			return "", fmt.Errorf("bio link host must be a valid IPv6 address")
		}
		return formatWHATWGIPv6(addr.As16()), nil
	}
	asciiHost, err := idna.Lookup.ToASCII(strings.ToLower(rawHost))
	if err != nil || asciiHost == "" {
		return "", fmt.Errorf("bio link host must be a valid domain")
	}
	asciiHost = strings.ToLower(asciiHost)
	parts := strings.Split(asciiHost, ".")
	if len(parts) > 1 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) > 0 && whatwgEndsInNumber(parts[len(parts)-1]) {
		ipv4, ipErr := parseWHATWGIPv4(parts)
		if ipErr != nil {
			return "", fmt.Errorf("bio link host must be a valid IPv4 address")
		}
		return ipv4, nil
	}
	return asciiHost, nil
}

// formatWHATWGIPv6 implements the WHATWG URL IPv6 serializer (8 hex pieces with
// the longest run of >=2 zero pieces compressed to "::").
func formatWHATWGIPv6(b [16]byte) string {
	var pieces [8]uint16
	for i := 0; i < 8; i++ {
		pieces[i] = binary.BigEndian.Uint16(b[i*2 : i*2+2])
	}
	bestStart, bestLen := -1, 1
	for i := 0; i < 8; {
		if pieces[i] != 0 {
			i++
			continue
		}
		j := i
		for j < 8 && pieces[j] == 0 {
			j++
		}
		if j-i > bestLen {
			bestStart = i
			bestLen = j - i
		}
		i = j
	}
	var sb strings.Builder
	for i := 0; i < 8; i++ {
		if bestStart != -1 && i >= bestStart && i < bestStart+bestLen {
			if i == bestStart {
				sb.WriteString("::")
			}
			continue
		}
		if i > 0 && (bestStart == -1 || i != bestStart+bestLen) {
			sb.WriteByte(':')
		}
		sb.WriteString(strconv.FormatUint(uint64(pieces[i]), 16))
	}
	return sb.String()
}

func whatwgEndsInNumber(lastPart string) bool {
	if lastPart == "" {
		return false
	}
	if isAllASCIIDigits(lastPart) {
		return true
	}
	if len(lastPart) >= 2 && (lastPart[:2] == "0x" || lastPart[:2] == "0X") {
		return isAllASCIIHexDigits(lastPart[2:])
	}
	return false
}

func isAllASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isAllASCIIHexDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		isDigit := c >= '0' && c <= '9'
		isLower := c >= 'a' && c <= 'f'
		isUpper := c >= 'A' && c <= 'F'
		if !isDigit && !isLower && !isUpper {
			return false
		}
	}
	return true
}

func parseWHATWGIPv4(parts []string) (string, error) {
	if len(parts) == 0 || len(parts) > 4 {
		return "", fmt.Errorf("invalid IPv4 part count")
	}
	nums := make([]uint64, len(parts))
	for i, part := range parts {
		n, err := parseWHATWGIPv4Number(part)
		if err != nil {
			return "", err
		}
		nums[i] = n
	}
	for i := 0; i < len(nums)-1; i++ {
		if nums[i] > 255 {
			return "", fmt.Errorf("IPv4 octet out of range")
		}
	}
	lastLimit := uint64(1) << (8 * (5 - len(nums)))
	if nums[len(nums)-1] >= lastLimit {
		return "", fmt.Errorf("IPv4 final part out of range")
	}
	ipv4 := nums[len(nums)-1]
	for i := 0; i < len(nums)-1; i++ {
		ipv4 += nums[i] << (8 * (3 - i))
	}
	return fmt.Sprintf(
		"%d.%d.%d.%d",
		(ipv4>>24)&0xff,
		(ipv4>>16)&0xff,
		(ipv4>>8)&0xff,
		ipv4&0xff,
	), nil
}

func parseWHATWGIPv4Number(part string) (uint64, error) {
	if part == "" {
		return 0, fmt.Errorf("empty IPv4 part")
	}
	if len(part) >= 2 && (part[:2] == "0x" || part[:2] == "0X") {
		if len(part) == 2 {
			return 0, nil
		}
		return strconv.ParseUint(part[2:], 16, 64)
	}
	if len(part) >= 2 && part[0] == '0' {
		return strconv.ParseUint(part[1:], 8, 64)
	}
	return strconv.ParseUint(part, 10, 64)
}

func resolveBioLinkPath(u *url.URL) {
	escaped := u.EscapedPath()
	if escaped == "" || escaped == "/" {
		u.Path = "/"
		u.RawPath = ""
		return
	}
	segs := strings.Split(strings.TrimPrefix(escaped, "/"), "/")
	out := make([]string, 0, len(segs))
	for i, seg := range segs {
		lower := strings.ToLower(seg)
		isLast := i == len(segs)-1
		switch lower {
		case ".", "%2e":
			if isLast {
				out = append(out, "")
			}
		case "..", ".%2e", "%2e.", "%2e%2e":
			if len(out) > 0 {
				out = out[:len(out)-1]
			}
			if isLast {
				out = append(out, "")
			}
		default:
			out = append(out, seg)
		}
	}
	resolvedEscaped := "/" + strings.Join(out, "/")
	unescaped, err := url.PathUnescape(resolvedEscaped)
	if err != nil {
		u.Path = resolvedEscaped
		u.RawPath = ""
		return
	}
	u.Path = unescaped
	u.RawPath = ""
	if u.EscapedPath() != resolvedEscaped {
		u.RawPath = resolvedEscaped
	}
}
