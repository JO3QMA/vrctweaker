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

func TestVRChatParticleLimiter_GetLimiterNotInFileWhenBetasAbsent(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(path, []byte(`{"ps_max_particles":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	uc := usecase.NewVRChatParticleLimiterUseCase(
		filesystem.NewVRChatConfigFileRepository(path),
	)
	got, err := uc.Get()
	if err != nil {
		t.Fatal(err)
	}
	if got.LimiterEnabled.IsSet {
		t.Fatalf("expected limiter not in file, got %+v", got.LimiterEnabled)
	}
	if got.LimiterEnabled.Value {
		t.Fatal("expected switch off when betas absent")
	}
}

func TestVRChatParticleLimiter_ToggleOffPreservesOtherBetas(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	initial := `{"betas":["particle_system_limiter","some_other_beta"]}`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)
	uc := usecase.NewVRChatParticleLimiterUseCase(repo)
	vals := map[string]int{}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		vals[f.JSONKey] = f.Default
	}
	if err := uc.Save(usecase.ParticleLimiterSaveDTO{
		LimiterEnabled: false,
		IntValues:      vals,
	}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var betas []string
	if err := json.Unmarshal(doc["betas"], &betas); err != nil {
		t.Fatal(err)
	}
	if contains(betas, vrchatconfig.BetaParticleSystemLimiter) {
		t.Fatalf("limiter string should be removed: %v", betas)
	}
	if !contains(betas, "some_other_beta") {
		t.Fatalf("other beta lost: %v", betas)
	}
}

func TestVRChatParticleLimiter_ResetLimiterPreservesOtherBetas(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	initial := `{"betas":["particle_system_limiter","some_other_beta"]}`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	uc := usecase.NewVRChatParticleLimiterUseCase(
		filesystem.NewVRChatConfigFileRepository(path),
	)
	if err := uc.ResetKeys([]string{usecase.ParticleLimiterResetLimiter}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var betas []string
	if err := json.Unmarshal(doc["betas"], &betas); err != nil {
		t.Fatal(err)
	}
	if contains(betas, vrchatconfig.BetaParticleSystemLimiter) {
		t.Fatalf("limiter string should be removed: %v", betas)
	}
	if !contains(betas, "some_other_beta") {
		t.Fatalf("other beta lost: %v", betas)
	}
}
