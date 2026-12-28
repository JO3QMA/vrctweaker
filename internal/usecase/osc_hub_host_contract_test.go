package usecase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type oscHubHostContract struct {
	HostCases []struct {
		Name         string `json:"name"`
		Host         string `json:"host"`
		WantValid    bool   `json:"wantValid"`
		WantLoopback bool   `json:"wantLoopback"`
	} `json:"hostCases"`
}

func loadOscHubHostContract(t *testing.T) oscHubHostContract {
	t.Helper()
	path := filepath.Join("..", "..", "contracts", "osc_hub_host.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read contract %s: %v", path, err)
	}
	var c oscHubHostContract
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("unmarshal contract: %v", err)
	}
	if len(c.HostCases) == 0 {
		t.Fatal("contract hostCases must not be empty")
	}
	return c
}

func TestOscHubHost_sharedContract(t *testing.T) {
	t.Parallel()
	c := loadOscHubHostContract(t)

	for _, tc := range c.HostCases {
		t.Run(tc.Name, func(t *testing.T) {
			if got := OscHubHostIsValid(tc.Host); got != tc.WantValid {
				t.Errorf("OscHubHostIsValid(%q) = %v, want %v", tc.Host, got, tc.WantValid)
			}
			if got := OscHubHostIsLoopback(tc.Host); got != tc.WantLoopback {
				t.Errorf("OscHubHostIsLoopback(%q) = %v, want %v", tc.Host, got, tc.WantLoopback)
			}
		})
	}
}
