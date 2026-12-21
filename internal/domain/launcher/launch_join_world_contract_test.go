package launcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type launchJoinContract struct {
	ParseInputCases []struct {
		Name   string           `json:"name"`
		Raw    string           `json:"raw"`
		WantOK bool             `json:"wantOk"`
		Want   LaunchJoinFields `json:"want"`
	} `json:"parseInputCases"`
	ValidateCases []struct {
		Name      string           `json:"name"`
		Input     LaunchJoinFields `json:"input"`
		WantValid bool             `json:"wantValid"`
	} `json:"validateCases"`
	BuildURLCases []struct {
		Name    string           `json:"name"`
		Input   LaunchJoinFields `json:"input"`
		WantOK  bool             `json:"wantOk"`
		WantURL string           `json:"wantUrl"`
	} `json:"buildUrlCases"`
	ParseArgsCases []struct {
		Name       string           `json:"name"`
		Args       string           `json:"args"`
		Want       LaunchJoinFields `json:"want"`
		WantCustom string           `json:"wantCustom"`
	} `json:"parseArgsCases"`
}

func loadLaunchJoinContract(t *testing.T) launchJoinContract {
	t.Helper()
	path := filepath.Join("..", "..", "..", "contracts", "launch_join_world.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read contract %s: %v", path, err)
	}
	var c launchJoinContract
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("unmarshal contract: %v", err)
	}
	return c
}

func launchArgsFromJoinFields(f LaunchJoinFields) *LaunchArgsParsed {
	p := &LaunchArgsParsed{
		Profile:            -1,
		ProcessPriority:    PriorityOmit,
		MainThreadPriority: PriorityOmit,
	}
	applyLaunchJoinFields(p, f)
	return p
}

func TestLaunchJoinWorld_sharedContract(t *testing.T) {
	c := loadLaunchJoinContract(t)

	for _, tc := range c.ParseInputCases {
		t.Run("parseInput/"+tc.Name, func(t *testing.T) {
			got, err := ParseLaunchJoinInput(tc.Raw)
			if tc.WantOK {
				if err != nil {
					t.Fatalf("ParseLaunchJoinInput(%q) unexpected error: %v", tc.Raw, err)
				}
				if got != tc.Want {
					t.Fatalf("got %+v, want %+v", got, tc.Want)
				}
				return
			}
			if err == nil {
				t.Fatalf("ParseLaunchJoinInput(%q) expected error, got %+v", tc.Raw, got)
			}
		})
	}

	for _, tc := range c.ValidateCases {
		t.Run("validate/"+tc.Name, func(t *testing.T) {
			err := ValidateLaunchJoinFields(launchArgsFromJoinFields(tc.Input))
			if tc.WantValid && err != nil {
				t.Fatalf("ValidateLaunchJoinFields(%+v) unexpected error: %v", tc.Input, err)
			}
			if !tc.WantValid && err == nil {
				t.Fatalf("ValidateLaunchJoinFields(%+v) expected error", tc.Input)
			}
		})
	}

	for _, tc := range c.BuildURLCases {
		t.Run("buildUrl/"+tc.Name, func(t *testing.T) {
			id, err := BuildLaunchJoinID(launchArgsFromJoinFields(tc.Input))
			if tc.WantOK {
				if err != nil {
					t.Fatalf("BuildLaunchJoinID(%+v) unexpected error: %v", tc.Input, err)
				}
				gotURL := buildLaunchURLArgFromID(id)
				if gotURL != tc.WantURL {
					t.Fatalf("got %q, want %q", gotURL, tc.WantURL)
				}
				return
			}
			if err == nil {
				t.Fatalf("BuildLaunchJoinID(%+v) expected error, got %q", tc.Input, id)
			}
		})
	}

	for _, tc := range c.ParseArgsCases {
		t.Run("parseArgs/"+tc.Name, func(t *testing.T) {
			p := ParseLaunchArgsForGUI(tc.Args)
			got := LaunchJoinFields{
				JoinWorldID:     p.JoinWorldID,
				InstanceID:      p.InstanceID,
				InstanceType:    p.InstanceType,
				InstanceRegion:  p.InstanceRegion,
				InstanceOwnerID: p.InstanceOwnerID,
				GroupAccessType: p.GroupAccessType,
			}
			if got != tc.Want {
				t.Fatalf("join fields = %+v, want %+v", got, tc.Want)
			}
			if p.Custom != tc.WantCustom {
				t.Fatalf("custom = %q, want %q", p.Custom, tc.WantCustom)
			}
		})
	}
}
