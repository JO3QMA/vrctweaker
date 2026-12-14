package usecase_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/infrastructure/filesystem"
	"vrchat-tweaker/internal/usecase"
)

func TestVRChatParticleLimiter_MergePreservesUnknownKeys(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	initial := `{
		"cache_size": 40,
		"unknown_feature": true,
		"ps_max_particles": 999,
		"betas": ["particle_system_limiter", "some_other_beta"]
	}`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)
	uc := usecase.NewVRChatParticleLimiterUseCase(repo)

	got, err := uc.Get()
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !got.ConfigExists {
		t.Fatal("expected config exists")
	}
	if !got.LimiterEnabled.IsSet || !got.LimiterEnabled.Value {
		t.Fatalf("limiter: %+v", got.LimiterEnabled)
	}
	var psField *usecase.ParticleLimiterIntFieldDTO
	for i := range got.Fields {
		if got.Fields[i].JSONKey == "ps_max_particles" {
			psField = &got.Fields[i]
			break
		}
	}
	if psField == nil || !psField.IsSet || psField.Value != 999 {
		t.Fatalf("ps_max_particles: %+v", psField)
	}

	values := map[string]int{"ps_max_particles": 60000}
	for _, f := range got.Fields {
		if f.JSONKey != "ps_max_particles" {
			values[f.JSONKey] = f.Value
		}
	}
	if saveErr := uc.Save(usecase.ParticleLimiterSaveDTO{
		LimiterEnabled: true,
		IntValues:      values,
	}); saveErr != nil {
		t.Fatalf("Save: %v", saveErr)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["cache_size"]) != "40" {
		t.Errorf("cache_size lost: %s", doc["cache_size"])
	}
	if string(doc["unknown_feature"]) != "true" {
		t.Errorf("unknown_feature lost: %s", doc["unknown_feature"])
	}
	var ps int
	if err := json.Unmarshal(doc["ps_max_particles"], &ps); err != nil || ps != 60000 {
		t.Errorf("ps_max_particles: %v %d", err, ps)
	}
	var betas []string
	if err := json.Unmarshal(doc["betas"], &betas); err != nil {
		t.Fatal(err)
	}
	if !contains(betas, vrchatconfig.BetaParticleSystemLimiter) || !contains(betas, "some_other_beta") {
		t.Errorf("betas: %v", betas)
	}
}

func TestVRChatParticleLimiter_ResetRemovesKey(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(path, []byte(`{"ps_max_emission": 100}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)
	uc := usecase.NewVRChatParticleLimiterUseCase(repo)
	if err := uc.ResetKeys([]string{"ps_max_emission"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "{}" && string(data) != "{}\n" {
		var doc map[string]any
		_ = json.Unmarshal(data, &doc)
		if _, ok := doc["ps_max_emission"]; ok {
			t.Fatalf("key still present: %s", data)
		}
	}
}

func TestVRChatParticleLimiter_ValidateRange(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)
	uc := usecase.NewVRChatParticleLimiterUseCase(repo)
	vals := map[string]int{}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		vals[f.JSONKey] = f.Default
	}
	vals["ps_max_particles"] = 0
	err := uc.Save(usecase.ParticleLimiterSaveDTO{
		LimiterEnabled: true,
		IntValues:      vals,
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func contains(ss []string, x string) bool {
	for _, s := range ss {
		if s == x {
			return true
		}
	}
	return false
}
