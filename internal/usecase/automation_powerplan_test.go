package usecase

import (
	"context"
	"runtime"
	"testing"
)

func TestAutomationUseCase_ListDetectedPowerPlans(t *testing.T) {
	uc := newTestAutomationUseCase(&mockAutomationItemRepo{}, nil)
	plans, err := uc.ListDetectedPowerPlans()
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && len(plans) != 0 {
		t.Fatalf("want empty off Windows, got %#v", plans)
	}
}

func TestAutomation_setPowerPlan_unsupportedPlatform(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("powercfg is available on Windows")
	}
	uc := newTestAutomationUseCase(&mockAutomationItemRepo{}, nil)
	ctx := context.Background()

	err := uc.runSetPowerPlan(ctx, map[string]interface{}{"preset": "balanced"})
	if err == nil {
		t.Fatal("want unsupported platform error for preset")
	}
	if err.Error() != "set_power_plan: unsupported platform" {
		t.Fatalf("preset err = %v", err)
	}

	err = uc.runSetPowerPlan(ctx, map[string]interface{}{"guid": "381b4222-f694-41f0-9685-ff5bb260df2e"})
	if err == nil {
		t.Fatal("want unsupported platform error for guid")
	}
	if err.Error() != "set_power_plan: unsupported platform" {
		t.Fatalf("guid err = %v", err)
	}
}

func TestAutomationUseCase_runSetPowerPlan_payloadValidation(t *testing.T) {
	uc := newTestAutomationUseCase(&mockAutomationItemRepo{}, nil)
	ctx := context.Background()

	err := uc.runSetPowerPlan(ctx, nil)
	if err == nil || err.Error() != "set_power_plan: empty payload" {
		t.Fatalf("nil payload err = %v", err)
	}

	err = uc.runSetPowerPlan(ctx, map[string]interface{}{})
	if err == nil || err.Error() != "set_power_plan: preset or guid required" {
		t.Fatalf("empty payload err = %v", err)
	}
}
