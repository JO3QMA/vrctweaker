import { describe, it, expect } from "vitest";
import LauncherIk20Options from "../launcher/LauncherIk20Options.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

type Wrapper = ReturnType<typeof mountLauncherOptions>["wrapper"];

function checked(wrapper: Wrapper, testId: string) {
  return (
    wrapper.get(`[data-testid='${testId}'] input`).element as HTMLInputElement
  ).checked;
}

describe("LauncherIk20Options", () => {
  it.each([
    ["disable-shoulder-tracking-checkbox", "disableShoulderTracking"],
    ["enable-ik-debug-logging-checkbox", "enableIkDebugLogging"],
    ["freeze-tracking-on-disconnect-checkbox", "freezeTrackingOnDisconnect"],
  ] as const)("%s binds the %s flag", async (testId, flag) => {
    const { wrapper, launchArgs } = mountLauncherOptions(LauncherIk20Options);
    expect(checked(wrapper, testId)).toBe(false);

    await wrapper.get(`[data-testid='${testId}'] input`).setValue(true);
    expect(launchArgs[flag]).toBe(true);
  });

  it.each([
    ["customArmRatio", "custom-arm-ratio", "customArmRatioEnabledChange"],
    ["calibrationRange", "calibration-range", "calibrationRangeEnabledChange"],
  ] as const)(
    "%s: shows its value only while enabled, updates the flag, and emits the change",
    async (flag, testId, event) => {
      const off = mountLauncherOptions(LauncherIk20Options);
      expect(off.wrapper.find(`[data-testid='${testId}-input']`).exists()).toBe(
        false,
      );

      const { wrapper, valueOptionsEnabled } = mountLauncherOptions(
        LauncherIk20Options,
        {
          valueOptionsEnabled: { [flag]: true },
          launchArgs: { [flag]: flag === "customArmRatio" ? 0.4537 : 0.6 },
        },
      );
      expect(
        (
          wrapper.get(`[data-testid='${testId}-input'] input`)
            .element as HTMLInputElement
        ).value,
      ).toBe(flag === "customArmRatio" ? "0.4537" : "0.60");

      await wrapper
        .get(`[data-testid='${testId}-enabled-checkbox'] input`)
        .setValue(false);
      expect(valueOptionsEnabled[flag]).toBe(false);
      expect(wrapper.emitted(event)).toHaveLength(1);
    },
  );
});
