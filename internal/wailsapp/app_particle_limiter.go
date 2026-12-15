package wailsapp

import (
	"errors"

	"vrchat-tweaker/internal/usecase"
)

var errParticleLimiterNotInitialized = errors.New("particle limiter not initialized")

// GetParticleLimiterSettings reads avatar particle limiter keys from config.json.
func (a *App) GetParticleLimiterSettings() (usecase.ParticleLimiterSettingsDTO, error) {
	if err := a.requireReady(); err != nil {
		return usecase.ParticleLimiterSettingsDTO{}, err
	}
	if a.particleLimiter == nil {
		return usecase.ParticleLimiterSettingsDTO{}, errParticleLimiterNotInitialized
	}
	return a.particleLimiter.Get()
}

// SaveParticleLimiterSettings validates and writes particle limiter keys to config.json.
func (a *App) SaveParticleLimiterSettings(dto usecase.ParticleLimiterSaveDTO) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.particleLimiter == nil {
		return errParticleLimiterNotInitialized
	}
	return a.particleLimiter.Save(dto)
}

// ResetParticleLimiterKeys removes the given keys from config.json (json key or "limiter").
func (a *App) ResetParticleLimiterKeys(keys []string) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.particleLimiter == nil {
		return errParticleLimiterNotInitialized
	}
	return a.particleLimiter.ResetKeys(keys)
}

// ResetAllParticleLimiterSettings removes all documented particle limiter keys from config.json.
func (a *App) ResetAllParticleLimiterSettings() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.particleLimiter == nil {
		return errParticleLimiterNotInitialized
	}
	return a.particleLimiter.ResetAll()
}

// CreateVRChatConfigForParticleLimiter creates an empty config.json if missing.
func (a *App) CreateVRChatConfigForParticleLimiter() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.particleLimiter == nil {
		return errParticleLimiterNotInitialized
	}
	return a.particleLimiter.CreateEmptyConfig()
}
