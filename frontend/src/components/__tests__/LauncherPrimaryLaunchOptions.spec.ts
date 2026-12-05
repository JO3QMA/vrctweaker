import { describe, it, expect } from "vitest";
import LauncherPrimaryLaunchOptions from "../launcher/LauncherPrimaryLaunchOptions.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

describe("LauncherPrimaryLaunchOptions", () => {
  it("renders the desktop mode checkbox, the screen mode radios, and the custom args input", () => {
    const { wrapper } = mountLauncherOptions(LauncherPrimaryLaunchOptions);

    expect(wrapper.find("[data-testid='no-vr-checkbox']").exists()).toBe(true);
    for (const mode of ["fullscreen", "windowed", "popupwindow"]) {
      expect(wrapper.find(`[data-testid='screen-mode-${mode}']`).exists()).toBe(
        true,
      );
    }
    const group = wrapper
      .get("[data-testid='screen-mode-fullscreen']")
      .element.closest("[role='radiogroup']");
    expect(group?.getAttribute("aria-label")).toBe("表示モード");
    expect(
      (
        wrapper.get("[data-testid='custom-args-input']")
          .element as HTMLInputElement
      ).placeholder,
    ).toBe("-batchmode");
  });

  it("reflects and updates the desktop mode flag in launchArgs", async () => {
    const { wrapper, launchArgs } = mountLauncherOptions(
      LauncherPrimaryLaunchOptions,
      {
        launchArgs: { noVr: true },
      },
    );

    const input = wrapper.get("[data-testid='no-vr-checkbox'] input")
      .element as HTMLInputElement;
    expect(input.checked).toBe(true);

    await wrapper.get("[data-testid='no-vr-checkbox'] input").setValue(false);
    expect(launchArgs.noVr).toBe(false);
  });

  it("reflects and updates the screen mode in launchArgs", async () => {
    const { wrapper, launchArgs } = mountLauncherOptions(
      LauncherPrimaryLaunchOptions,
      {
        launchArgs: { screenMode: "windowed" },
      },
    );

    expect(
      (
        wrapper.get("[data-testid='screen-mode-windowed'] input")
          .element as HTMLInputElement
      ).checked,
    ).toBe(true);

    await wrapper
      .get("[data-testid='screen-mode-popupwindow'] input")
      .setValue(true);
    expect(launchArgs.screenMode).toBe("popupwindow");
  });

  it("reflects and updates the custom args in the form model", async () => {
    const { wrapper, launcherFormModel } = mountLauncherOptions(
      LauncherPrimaryLaunchOptions,
      { launcherFormModel: { custom: "--fps=90" } },
    );

    const input = wrapper.get("[data-testid='custom-args-input']");
    expect((input.element as HTMLInputElement).value).toBe("--fps=90");

    await input.setValue("-batchmode");
    expect(launcherFormModel.custom).toBe("-batchmode");
  });
});
