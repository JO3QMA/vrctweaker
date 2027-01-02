package wailsapp

import (
	"context"
	"testing"

	"vrchat-tweaker/internal/usecase"
)

func TestApp_suppressSleepWhileVRChat_nilSettings(t *testing.T) {
	var a *App
	got, err := a.suppressSleepWhileVRChat(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("nil App should report sleep suppression off")
	}

	got, err = NewApp().suppressSleepWhileVRChat(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got {
		t.Fatal("unset settings should report sleep suppression off")
	}
}

func TestApp_suppressSleepWhileVRChat_readsSetting(t *testing.T) {
	a := NewApp()
	a.settings = usecase.NewSettingsUseCase(&memSettingsRepo{m: map[string]string{
		"suppress_sleep_while_vrchat": "true",
	}})
	got, err := a.suppressSleepWhileVRChat(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected sleep suppression on")
	}
}
