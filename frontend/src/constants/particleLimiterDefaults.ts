import type {
  ParticleLimiterSaveDTO,
  ParticleLimiterSettingsDTO,
} from "../wails/app";

/** Documented defaults (aligned with backend vrchatconfig.DocumentedParticleLimiterFields). */
const DEFAULT_INT_VALUES: Record<string, number> = {
  ps_max_particles: 50000,
  ps_max_systems: 200,
  ps_max_emission: 5000,
  ps_max_total_emission: 40000,
  ps_mesh_particle_divider: 60,
  ps_mesh_particle_poly_limit: 50000,
  ps_collision_penalty_high: 50,
  ps_collision_penalty_med: 30,
  ps_collision_penalty_low: 10,
  ps_trails_penalty: 10,
};

export function defaultParticleSaveDto(): ParticleLimiterSaveDTO {
  return {
    limiterEnabled: false,
    intValues: { ...DEFAULT_INT_VALUES },
    resetKeys: [],
  };
}

export function emptyParticleLimiterSettings(): ParticleLimiterSettingsDTO {
  return {
    configExists: false,
    limiterEnabled: { value: false, isSet: false, default: false },
    fields: [],
  };
}
