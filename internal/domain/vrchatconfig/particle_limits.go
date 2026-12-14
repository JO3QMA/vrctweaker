package vrchatconfig

import (
	"fmt"
	"slices"
)

// Reference: https://docs.vrchat.com/docs/avatar-particle-system-limits

const BetaParticleSystemLimiter = "particle_system_limiter"

// ParticleLimiterField describes one documented ps_* config.json key.
type ParticleLimiterField struct {
	JSONKey     string
	Default     int
	Min         int
	Max         int
	Description string // English; UI uses i18n keys
}

// DocumentedParticleLimiterFields is the set of ps_* keys from VRChat docs (plus ps_max_systems from the default JSON block).
var DocumentedParticleLimiterFields = []ParticleLimiterField{
	{
		JSONKey:     "ps_max_particles",
		Default:     50000,
		Min:         1,
		Max:         10_000_000,
		Description: "Max particles a single particle system can spawn",
	},
	{
		JSONKey:     "ps_max_systems",
		Default:     200,
		Min:         1,
		Max:         100_000,
		Description: "Max particle systems on an avatar (default JSON on docs page)",
	},
	{
		JSONKey:     "ps_max_emission",
		Default:     5000,
		Min:         1,
		Max:         10_000_000,
		Description: "Max emission a single particle system is allowed",
	},
	{
		JSONKey:     "ps_max_total_emission",
		Default:     40000,
		Min:         1,
		Max:         10_000_000,
		Description: "Max emission allowed between all particle systems on an avatar",
	},
	{
		JSONKey:     "ps_mesh_particle_divider",
		Default:     60,
		Min:         1,
		Max:         100_000,
		Description: "Mesh poly count is divided by this value for particle allowance",
	},
	{
		JSONKey:     "ps_mesh_particle_poly_limit",
		Default:     50000,
		Min:         1,
		Max:         10_000_000,
		Description: "Max poly count a mesh on a particle system can be",
	},
	{
		JSONKey:     "ps_collision_penalty_high",
		Default:     50,
		Min:         1,
		Max:         100_000,
		Description: "Penalty for high quality collision on a particle system",
	},
	{
		JSONKey:     "ps_collision_penalty_med",
		Default:     30,
		Min:         1,
		Max:         100_000,
		Description: "Penalty for medium quality collision on a particle system",
	},
	{
		JSONKey:     "ps_collision_penalty_low",
		Default:     10,
		Min:         1,
		Max:         100_000,
		Description: "Penalty for low quality collision on a particle system",
	},
	{
		JSONKey:     "ps_trails_penalty",
		Default:     10,
		Min:         1,
		Max:         100_000,
		Description: "Penalty for trails enabled on the particle system",
	},
}

// DefaultLimiterEnabled matches the documented default configuration (betas includes particle_system_limiter).
const DefaultLimiterEnabled = true

// ValidateParticleLimiterInt returns an error when value is outside the documented field range.
func ValidateParticleLimiterInt(jsonKey string, value int) error {
	for _, f := range DocumentedParticleLimiterFields {
		if f.JSONKey != jsonKey {
			continue
		}
		if value < f.Min || value > f.Max {
			return fmt.Errorf("%s: value %d out of range %d–%d", jsonKey, value, f.Min, f.Max)
		}
		return nil
	}
	return fmt.Errorf("unknown particle limiter key: %s", jsonKey)
}

// LimiterEnabledFromBetas reports whether particle_system_limiter is present in betas.
func LimiterEnabledFromBetas(betas []string) bool {
	return slices.Contains(betas, BetaParticleSystemLimiter)
}

// SetLimiterInBetas returns a copy of betas with particle_system_limiter enabled or removed.
func SetLimiterInBetas(betas []string, enabled bool) []string {
	out := make([]string, 0, len(betas)+1)
	for _, b := range betas {
		if b == BetaParticleSystemLimiter {
			continue
		}
		out = append(out, b)
	}
	if enabled {
		out = append(out, BetaParticleSystemLimiter)
	}
	return out
}

// BetasLimiterIsExplicit reports whether betas in config.json explicitly controls the limiter
// (betas key present — with or without particle_system_limiter).
func BetasLimiterIsExplicit(betas []string, betasKeyPresent bool) bool {
	return betasKeyPresent
}
