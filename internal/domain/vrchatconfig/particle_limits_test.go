package vrchatconfig_test

import (
	"testing"

	"vrchat-tweaker/internal/domain/vrchatconfig"
)

func TestSetLimiterInBetas(t *testing.T) {
	in := []string{"other", vrchatconfig.BetaParticleSystemLimiter}
	out := vrchatconfig.SetLimiterInBetas(in, false)
	for _, b := range out {
		if b == vrchatconfig.BetaParticleSystemLimiter {
			t.Fatal("expected removed")
		}
	}
	out2 := vrchatconfig.SetLimiterInBetas([]string{"other"}, true)
	if !vrchatconfig.LimiterEnabledFromBetas(out2) {
		t.Fatalf("expected enabled: %v", out2)
	}
}
