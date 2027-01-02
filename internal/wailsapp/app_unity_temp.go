package wailsapp

import (
	"errors"

	"vrchat-tweaker/internal/usecase"
)

// GetUnityTempJunctionStatus reports LocalLow\Unity\Temp and the cache-drive candidate.
func (a *App) GetUnityTempJunctionStatus() (usecase.UnityTempJunctionStatus, error) {
	if err := a.requireReady(); err != nil {
		return usecase.UnityTempJunctionStatus{}, err
	}
	if a.unityTemp == nil {
		return usecase.UnityTempJunctionStatus{}, errors.New("unity temp junction not initialized")
	}
	return a.unityTemp.Status()
}

// CreateUnityTempJunction replaces LocalLow\Unity\Temp with a junction on the cache drive.
func (a *App) CreateUnityTempJunction() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.unityTemp == nil {
		return errors.New("unity temp junction not initialized")
	}
	return a.unityTemp.Create()
}

// RemoveUnityTempJunction removes the Unity Temp junction and restores an empty folder.
func (a *App) RemoveUnityTempJunction() error {
	if err := a.requireReady(); err != nil {
		return err
	}
	if a.unityTemp == nil {
		return errors.New("unity temp junction not initialized")
	}
	return a.unityTemp.Remove()
}
