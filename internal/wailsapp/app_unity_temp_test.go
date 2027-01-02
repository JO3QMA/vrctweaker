package wailsapp

import (
	"errors"
	"testing"
)

func TestUnityTempJunction_notInitialized(t *testing.T) {
	a := NewApp()
	a.initReady = true
	if _, err := a.GetUnityTempJunctionStatus(); err == nil {
		t.Fatal("expected error when unity temp use case is nil")
	}
	if err := a.CreateUnityTempJunction(); err == nil {
		t.Fatal("expected error when unity temp use case is nil")
	}
	if err := a.RemoveUnityTempJunction(); err == nil {
		t.Fatal("expected error when unity temp use case is nil")
	}
}

func TestUnityTempJunction_notReady(t *testing.T) {
	a := NewApp()
	_, err := a.GetUnityTempJunctionStatus()
	if !errors.Is(err, errAppNotInitialized) {
		t.Fatalf("err = %v, want errAppNotInitialized", err)
	}
	if err := a.CreateUnityTempJunction(); err == nil {
		t.Fatal("expected not ready")
	}
	if err := a.RemoveUnityTempJunction(); err == nil {
		t.Fatal("expected not ready")
	}
}
