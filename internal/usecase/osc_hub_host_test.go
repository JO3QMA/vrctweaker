package usecase

import "testing"

func TestParseOscHubHostIP(t *testing.T) {
	t.Parallel()
	cases := []struct {
		host     string
		wantOK   bool
		loopback bool
	}{
		{"127.0.0.1", true, true},
		{"localhost", true, true},
		{"::1", true, true},
		{"0.0.0.0", true, false},
		{"192.168.0.10", true, false},
		{"", false, false},
		{" bad", false, false},
		{"example.com", false, false},
		{"127.0.0.1\n", false, false},
	}
	for _, tc := range cases {
		ip, err := parseOscHubHostIP(tc.host)
		if tc.wantOK {
			if err != nil {
				t.Fatalf("parseOscHubHostIP(%q): want ok, got %v", tc.host, err)
			}
			if ip.IsLoopback() != tc.loopback {
				t.Fatalf("IsLoopback(%q)=%v, want %v", tc.host, ip.IsLoopback(), tc.loopback)
			}
			continue
		}
		if err == nil {
			t.Fatalf("parseOscHubHostIP(%q): want error", tc.host)
		}
	}
}

func TestOscHubHostIsLoopback(t *testing.T) {
	t.Parallel()
	if !OscHubHostIsLoopback("127.0.0.1") || !OscHubHostIsLoopback("localhost") {
		t.Fatal("expected loopback")
	}
	if OscHubHostIsLoopback("0.0.0.0") || OscHubHostIsLoopback("not-an-ip") {
		t.Fatal("expected non-loopback or invalid")
	}
}
