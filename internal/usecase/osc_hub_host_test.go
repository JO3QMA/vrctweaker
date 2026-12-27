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
		{"127.1.2.3", true, true},
		{"localhost", true, true},
		{"::1", true, true},
		{"0:0:0:0:0:0:0:1", true, true},
		{"::ffff:127.0.0.1", true, true},
		{"0.0.0.0", true, false},
		{"::", true, false},
		{"192.168.0.10", true, false},
		{"fe80::1", true, false},
		{"", false, false},
		{" bad", false, false},
		{"example.com", false, false},
		{"127.0.0.1\n", false, false},
		{"::::", false, false},
		{"12345::1", false, false},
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

func TestOscHubHostIsValid(t *testing.T) {
	t.Parallel()
	if !OscHubHostIsValid("::1") || OscHubHostIsValid("not-ip") {
		t.Fatal("OscHubHostIsValid mismatch")
	}
	if !OscHubHostIsValid("0.0.0.0") || !OscHubHostIsValid("192.168.1.5") {
		t.Fatal("forward target hosts may be non-loopback IP literals")
	}
}

func TestOscHubListenHostIsValid(t *testing.T) {
	t.Parallel()
	allowed := []string{"127.0.0.1", "127.1.2.3", "localhost", "::1", "::ffff:127.0.0.1"}
	for _, host := range allowed {
		if !OscHubListenHostIsValid(host) {
			t.Fatalf("%q should be a valid listen host", host)
		}
	}
	rejected := []string{"0.0.0.0", "::", "192.168.1.5", "fe80::1", "not-an-ip", ""}
	for _, host := range rejected {
		if OscHubListenHostIsValid(host) {
			t.Fatalf("%q should not be a valid listen host", host)
		}
	}
}

func TestOscHubHostIsLoopback(t *testing.T) {
	t.Parallel()
	loopback := []string{
		"127.0.0.1",
		"127.1.2.3",
		"localhost",
		"::1",
		"0:0:0:0:0:0:0:1",
		"::ffff:127.0.0.1",
	}
	for _, host := range loopback {
		if !OscHubHostIsLoopback(host) {
			t.Fatalf("%q should be loopback", host)
		}
	}
	nonLoopback := []string{"0.0.0.0", "::", "192.168.1.5", "fe80::1", "not-an-ip"}
	for _, host := range nonLoopback {
		if OscHubHostIsLoopback(host) {
			t.Fatalf("%q should not be loopback", host)
		}
	}
}
