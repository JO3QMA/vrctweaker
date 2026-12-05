import { describe, it, expect } from "vitest";
import LauncherDisplayPerformanceOptions from "../launcher/LauncherDisplayPerformanceOptions.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

type Wrapper = ReturnType<typeof mountLauncherOptions>["wrapper"];

function checked(wrapper: Wrapper, testId: string) {
  return (
    wrapper.get(`[data-testid='${testId}'] input`).element as HTMLInputElement
  ).checked;
}

describe("LauncherDisplayPerformanceOptions", () => {
  it.each([
    ["monitor", "monitor", "monitorEnabledChange"],
    ["fps", "fps", "fpsEnabledChange"],
    ["processPriority", "process-priority", "processPriorityEnabledChange"],
    [
      "mainThreadPriority",
      "main-thread-priority",
      "mainThreadPriorityEnabledChange",
    ],
    ["profile", "profile", "profileEnabledChange"],
  ] as const)(
    "%s: shows the value field only while enabled and updates the flag",
    async (flag, testId, event) => {
      const off = mountLauncherOptions(LauncherDisplayPerformanceOptions);
      expect(off.wrapper.find(`[data-testid='${testId}-input']`).exists()).toBe(
        false,
      );

      const { wrapper, valueOptionsEnabled } = mountLauncherOptions(
        LauncherDisplayPerformanceOptions,
        { valueOptionsEnabled: { [flag]: true } },
      );
      expect(wrapper.find(`[data-testid='${testId}-input']`).exists()).toBe(
        true,
      );
      expect(checked(wrapper, `${testId}-enabled-checkbox`)).toBe(true);

      await wrapper
        .get(`[data-testid='${testId}-enabled-checkbox'] input`)
        .setValue(false);
      expect(valueOptionsEnabled[flag]).toBe(false);
      expect(wrapper.emitted(event)).toHaveLength(1);
    },
  );

  it("renders the resolution option first and forwards its events", async () => {
    const { wrapper } = mountLauncherOptions(
      LauncherDisplayPerformanceOptions,
      {
        valueOptionsEnabled: { resolution: true },
      },
    );

    const firstRow = wrapper.get(".launch-args-advanced > *");
    expect(
      firstRow.find("[data-testid='resolution-enabled-checkbox']").exists(),
    ).toBe(true);

    await wrapper
      .get("[data-testid='resolution-enabled-checkbox'] input")
      .setValue(false);
    expect(wrapper.emitted("resolutionEnabledChange")).toHaveLength(1);
  });

  it("forwards the resolution preset and dimension change events", async () => {
    const { wrapper } = mountLauncherOptions(
      LauncherDisplayPerformanceOptions,
      {
        valueOptionsEnabled: { resolution: true },
        resolutionPreset: "custom",
      },
    );

    // 手動設定なので幅を編集できる。プリセットを選ぶと入力欄は無効化されるため、先に確認する
    const width = wrapper.get("[data-testid='screen-width-input'] input");
    await width.setValue(1920);
    await width.trigger("change");
    expect(wrapper.emitted("screenWidthChange")?.[0]).toEqual([1920]);

    await wrapper
      .get("[data-testid='resolution-preset-hd'] input")
      .setValue(true);
    expect(wrapper.emitted("resolutionPresetChange")).toHaveLength(1);
  });

  it("binds the skip-registry flag and the value inputs to the shared state", async () => {
    const { wrapper, launchArgs, launcherFormModel } = mountLauncherOptions(
      LauncherDisplayPerformanceOptions,
      {
        valueOptionsEnabled: {
          monitor: true,
          fps: true,
          processPriority: true,
          mainThreadPriority: true,
          profile: true,
        },
        launchArgs: { skipRegistry: true, processPriority: 1 },
        launcherFormModel: { monitor: 2, fps: 144 },
      },
    );

    expect(checked(wrapper, "skip-registry-checkbox")).toBe(true);
    expect(checked(wrapper, "process-priority-enabled-checkbox")).toBe(true);
    const value = (testId: string) =>
      (
        wrapper.get(`[data-testid='${testId}'] input`)
          .element as HTMLInputElement
      ).value;
    expect(value("monitor-input")).toBe("2");
    expect(value("fps-input")).toBe("144");
    expect(value("process-priority-input")).toBe("1");

    await wrapper
      .get("[data-testid='skip-registry-checkbox'] input")
      .setValue(false);
    expect(launchArgs.skipRegistry).toBe(false);

    await wrapper.get("[data-testid='monitor-input'] input").setValue(3);
    expect(launcherFormModel.monitor).toBe(3);
  });
});
