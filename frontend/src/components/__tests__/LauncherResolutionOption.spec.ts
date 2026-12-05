import { describe, it, expect } from "vitest";
import LauncherResolutionOption from "../launcher/LauncherResolutionOption.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

const enabled = { valueOptionsEnabled: { resolution: true } };

function input(
  wrapper: ReturnType<typeof mountLauncherOptions>["wrapper"],
  testId: string,
) {
  return wrapper.get(`[data-testid='${testId}'] input`)
    .element as HTMLInputElement;
}

describe("LauncherResolutionOption", () => {
  it("shows the preset and dimension fields only while the option is enabled", () => {
    const off = mountLauncherOptions(LauncherResolutionOption).wrapper;
    expect(off.find("[data-testid='resolution-preset-hd']").exists()).toBe(
      false,
    );
    expect(off.find("[data-testid='screen-width-input']").exists()).toBe(false);

    const on = mountLauncherOptions(LauncherResolutionOption, enabled).wrapper;
    expect(on.find("[data-testid='resolution-preset-hd']").exists()).toBe(true);
    expect(on.find("[data-testid='resolution-preset-custom']").exists()).toBe(
      true,
    );
    expect(on.find("[data-testid='screen-width-input']").exists()).toBe(true);
    expect(on.find("[data-testid='screen-height-input']").exists()).toBe(true);
  });

  it("labels the preset radio group", () => {
    const { wrapper } = mountLauncherOptions(LauncherResolutionOption, enabled);
    const group = wrapper
      .get("[data-testid='resolution-preset-hd']")
      .element.closest("[role='radiogroup']");
    expect(group?.getAttribute("aria-label")).toBe("プリセット");
  });

  it("disables the dimension inputs unless the manual preset is selected", () => {
    const preset = mountLauncherOptions(
      LauncherResolutionOption,
      enabled,
    ).wrapper;
    expect(input(preset, "screen-width-input").disabled).toBe(true);
    expect(input(preset, "screen-height-input").disabled).toBe(true);

    const custom = mountLauncherOptions(LauncherResolutionOption, {
      ...enabled,
      resolutionPreset: "custom",
    }).wrapper;
    expect(input(custom, "screen-width-input").disabled).toBe(false);
    expect(input(custom, "screen-height-input").disabled).toBe(false);
  });

  it("shows the range hints only for the manual preset", () => {
    const preset = mountLauncherOptions(
      LauncherResolutionOption,
      enabled,
    ).wrapper;
    expect(
      preset.find("[data-testid='screen-width-range-hint']").exists(),
    ).toBe(false);

    const custom = mountLauncherOptions(LauncherResolutionOption, {
      ...enabled,
      resolutionPreset: "custom",
    }).wrapper;
    expect(
      custom.get("[data-testid='screen-width-range-hint']").text(),
    ).toContain("1280");
    expect(
      custom.get("[data-testid='screen-width-range-hint']").text(),
    ).toContain("7680");
    expect(
      custom.get("[data-testid='screen-height-range-hint']").text(),
    ).toContain("720");
    expect(
      custom.get("[data-testid='screen-height-range-hint']").text(),
    ).toContain("4320");
  });

  it("reflects and updates the enabled flag", async () => {
    const { wrapper, valueOptionsEnabled } = mountLauncherOptions(
      LauncherResolutionOption,
    );

    await wrapper
      .get("[data-testid='resolution-enabled-checkbox'] input")
      .setValue(true);
    expect(valueOptionsEnabled.resolution).toBe(true);
    expect(wrapper.emitted("enabledChange")).toHaveLength(1);
  });

  it("reflects and updates the selected preset", async () => {
    const { wrapper } = mountLauncherOptions(LauncherResolutionOption, {
      ...enabled,
      resolutionPreset: "FHD",
    });

    expect(
      (
        wrapper.get("[data-testid='resolution-preset-fhd'] input")
          .element as HTMLInputElement
      ).checked,
    ).toBe(true);

    await wrapper
      .get("[data-testid='resolution-preset-4k'] input")
      .setValue(true);
    expect(wrapper.emitted("update:resolutionPreset")?.[0]).toEqual(["4K"]);
    expect(wrapper.emitted("presetChange")).toHaveLength(1);
  });

  it("reflects the dimensions from the form model and reports manual changes", async () => {
    const { wrapper } = mountLauncherOptions(LauncherResolutionOption, {
      ...enabled,
      resolutionPreset: "custom",
      launcherFormModel: { screenWidth: 1920, screenHeight: 720 },
    });

    expect(input(wrapper, "screen-width-input").value).toBe("1920");
    expect(input(wrapper, "screen-height-input").value).toBe("720");

    const width = wrapper.get("[data-testid='screen-width-input'] input");
    await width.setValue(2560);
    await width.trigger("change");
    expect(wrapper.emitted("widthChange")?.[0]).toEqual([2560]);

    const height = wrapper.get("[data-testid='screen-height-input'] input");
    await height.setValue(1080);
    await height.trigger("change");
    expect(wrapper.emitted("heightChange")?.[0]).toEqual([1080]);
  });
});
