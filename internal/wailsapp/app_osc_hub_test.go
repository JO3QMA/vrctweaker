package wailsapp

import (
	"encoding/json"
	"testing"

	"vrchat-tweaker/internal/usecase"
)

func TestGetOscHubStatus_notInitializedJSON(t *testing.T) {
	got, err := (&App{}).GetOscHubStatus()
	if err == nil {
		t.Fatal("expected error when app not initialized")
	}
	if got.Running {
		t.Fatal("expected zero status")
	}
}

func TestOscHubSettings_JSON_roundtrip(t *testing.T) {
	in := usecase.OscHubSettings{
		ListenHost: "127.0.0.1",
		ListenPort: 9001,
		AutoStart:  true,
		Targets: []usecase.OscHubTarget{
			{ID: "a", Name: "x", Host: "127.0.0.1", Port: 9002, Enabled: true},
		},
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out usecase.OscHubSettings
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if !out.AutoStart || out.ListenPort != 9001 || len(out.Targets) != 1 {
		t.Fatalf("unexpected %+v", out)
	}
}

func TestOscHubHostBindings_matchUsecase(t *testing.T) {
	app := &App{}
	if !app.OscHubHostIsValid("127.0.0.1") || app.OscHubHostIsValid("bad.example") {
		t.Fatal("OscHubHostIsValid")
	}
	if !app.OscHubHostIsValid("192.168.1.20") {
		t.Fatal("forward target hosts may be LAN addresses")
	}
	if !app.OscHubHostIsLoopback("::ffff:127.0.0.1") {
		t.Fatal("expected mapped loopback")
	}
	if app.OscHubHostIsLoopback("0.0.0.0") {
		t.Fatal("expected non-loopback")
	}
}
