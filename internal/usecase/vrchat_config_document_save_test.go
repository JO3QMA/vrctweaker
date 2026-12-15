package usecase

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"vrchat-tweaker/internal/domain/vrchatconfig"
	"vrchat-tweaker/internal/infrastructure/filesystem"
)

func TestSaveVRChatConfigDocument_MergesCameraAndParticleWithoutClobber(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	initial := `{
		"camera_res_width": 1280,
		"custom_flag": true,
		"ps_max_particles": 1,
		"betas": ["particle_system_limiter","other_beta"]
	}`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)
	uc := NewVRChatParticleLimiterUseCase(repo)

	cfg := &vrchatconfig.VRChatConfig{
		CameraResWidth:  1920,
		CameraResHeight: 1080,
		CacheSize:       30,
	}
	particle := ParticleLimiterSaveDTO{
		LimiterEnabled: true,
		IntValues: map[string]int{
			"ps_max_particles": 60000,
			"ps_max_systems":   200,
		},
		ResetKeys: nil,
	}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		if _, ok := particle.IntValues[f.JSONKey]; !ok {
			particle.IntValues[f.JSONKey] = f.Default
		}
	}

	if err := SaveVRChatConfigDocument(repo, cfg, particle); err != nil {
		t.Fatal(err)
	}

	doc, err := repo.ReadConfigDocument()
	if err != nil {
		t.Fatal(err)
	}
	var custom bool
	if uerr := json.Unmarshal(doc["custom_flag"], &custom); uerr != nil || !custom {
		t.Fatalf("custom_flag: %v %v", uerr, custom)
	}
	var width int
	if uerr := json.Unmarshal(doc["camera_res_width"], &width); uerr != nil || width != 1920 {
		t.Fatalf("camera_res_width: %v %d", uerr, width)
	}
	var ps int
	if uerr := json.Unmarshal(doc["ps_max_particles"], &ps); uerr != nil || ps != 60000 {
		t.Fatalf("ps_max_particles: %v %d", uerr, ps)
	}
	got, err := uc.Get()
	if err != nil {
		t.Fatal(err)
	}
	if got.LimiterEnabled.Value != true || !got.LimiterEnabled.IsSet {
		t.Fatalf("limiter: %+v", got.LimiterEnabled)
	}
}

func TestSaveVRChatConfigDocument_ParticleResetDoesNotTouchCamera(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	initial := `{"camera_res_width": 1111, "ps_max_particles": 999}`
	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := filesystem.NewVRChatConfigFileRepository(path)

	cfg := &vrchatconfig.VRChatConfig{CameraResWidth: 1111}
	intVals := map[string]int{}
	for _, f := range vrchatconfig.DocumentedParticleLimiterFields {
		intVals[f.JSONKey] = f.Default
	}
	particle := ParticleLimiterSaveDTO{
		LimiterEnabled: false,
		IntValues:      intVals,
		ResetKeys:      []string{"ps_max_particles"},
	}
	if err := SaveVRChatConfigDocument(repo, cfg, particle); err != nil {
		t.Fatal(err)
	}
	doc, err := repo.ReadConfigDocument()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["ps_max_particles"]; ok {
		t.Fatal("expected ps_max_particles removed")
	}
	var width int
	if err := json.Unmarshal(doc["camera_res_width"], &width); err != nil || width != 1111 {
		t.Fatalf("camera_res_width: %v %d", err, width)
	}
}
