package wailsapp

import (
	"context"
	"errors"

	"vrchat-tweaker/internal/usecase"
)

// GetOscHubSettings returns persisted OSC hub configuration.
func (a *App) GetOscHubSettings() (usecase.OscHubSettings, error) {
	if err := a.requireReady(); err != nil {
		return usecase.OscHubSettings{}, err
	}
	return a.oscHub.GetSettings(a.ctx)
}

// SetOscHubSettings saves OSC hub configuration.
func (a *App) SetOscHubSettings(settings usecase.OscHubSettings) error {
	if err := a.requireReady(); err != nil {
		return err
	}
	return a.oscHub.SetSettings(a.ctx, settings)
}

// StartOscHub starts the OSC hub listener.
func (a *App) StartOscHub() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if err := a.oscHub.Start(a.ctx); err != nil {
		return err
	}
	a.emitOscHubStatusChanged()
	return nil
}

// StopOscHub stops the OSC hub listener.
func (a *App) StopOscHub() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if err := a.oscHub.Stop(a.ctx); err != nil && !errors.Is(err, usecase.ErrOscHubNotRunning) {
		return err
	}
	a.emitOscHubStatusChanged()
	return nil
}

// OscHubHostIsValid reports whether host is an IP literal or "localhost".
// Forward targets may use this check; listen hosts must also be loopback.
func (a *App) OscHubHostIsValid(host string) bool {
	return usecase.OscHubHostIsValid(host)
}

// OscHubHostIsLoopback reports whether host binds only to the loopback interface.
func (a *App) OscHubHostIsLoopback(host string) bool {
	return usecase.OscHubHostIsLoopback(host)
}

// GetOscHubStatus returns current OSC hub runtime state.
func (a *App) GetOscHubStatus() (usecase.OscHubStatus, error) {
	if err := a.requireReady(); err != nil {
		return usecase.OscHubStatus{}, err
	}
	return a.oscHub.Status(a.ctx), nil
}

func (a *App) emitOscHubStatusChanged() {
	st, err := a.GetOscHubStatus()
	if err != nil {
		return
	}
	a.eventsEmit("osc-hub:status-changed", st)
}

func (a *App) maybeAutoStartOscHub(ctx context.Context) {
	if a == nil || a.oscHub == nil {
		return
	}
	settings, err := a.oscHub.GetSettings(ctx)
	if err != nil || !settings.AutoStart {
		return
	}
	if err := a.oscHub.Start(ctx); err != nil {
		a.eventsEmit("osc-hub:status-changed", a.oscHub.Status(ctx))
		return
	}
	a.emitOscHubStatusChanged()
}

func (a *App) stopOscHub() {
	if a == nil || a.oscHub == nil {
		return
	}
	_ = a.oscHub.Stop(context.Background())
}
