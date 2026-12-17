import { describe, it, expect } from "vitest";
import { mount } from "@vue/test-utils";
import { defineComponent, reactive, ref } from "vue";
import type { LaunchArgsParsedDTO, LaunchProfileDTO } from "../wails/app";
import { defaultLaunchArgs } from "../utils/launcherLaunchArgs";
import { defaultValueOptionsEnabled } from "../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../utils/launcherResolutionPresets";
import { useLauncherFormModel } from "./useLauncherFormModel";

const profile: LaunchProfileDTO = {
  id: "1",
  name: "Default",
  arguments: "",
  isDefault: true,
};

function mountFormModel(withSelected = true) {
  const selected = ref<LaunchProfileDTO | null>(withSelected ? profile : null);
  const launchArgs = ref<LaunchArgsParsedDTO>(defaultLaunchArgs());
  const valueOptionsEnabled = reactive(defaultValueOptionsEnabled());
  const resolutionPreset = ref<ResolutionPreset>("FHD");
  let editor!: ReturnType<typeof useLauncherFormModel>;
  const wrapper = mount(
    defineComponent({
      setup() {
        editor = useLauncherFormModel({
          selected,
          launchArgs,
          valueOptionsEnabled,
          resolutionPreset,
        });
        return () => null;
      },
    }),
  );
  return {
    ...editor,
    selected,
    launchArgs,
    valueOptionsEnabled,
    resolutionPreset,
    wrapper,
  };
}

describe("useLauncherFormModel", () => {
  it("copies form edits into launchArgs and the selected profile name", () => {
    const fm = mountFormModel();

    fm.model.name = "Renamed";
    fm.model.custom = "-batchmode";
    fm.model.screenWidth = 1920;
    fm.model.screenHeight = 1080;
    fm.model.monitor = 2;
    fm.model.fps = 144;
    fm.model.osc = "9000";
    fm.model.midi = "device1";
    fm.model.ignoreTrackers = "serial1";

    expect(fm.selected.value?.name).toBe("Renamed");
    expect(fm.launchArgs.value).toEqual(
      expect.objectContaining({
        custom: "-batchmode",
        screenWidth: 1920,
        screenHeight: 1080,
        monitor: 2,
        fps: 144,
        osc: "9000",
        midi: "device1",
        ignoreTrackers: "serial1",
      }),
    );
    fm.wrapper.unmount();
  });

  it("copies launchArgs and profile name changes back into the form model", () => {
    const fm = mountFormModel();

    fm.launchArgs.value.custom = "--fps=60";
    fm.launchArgs.value.monitor = 3;
    fm.selected.value!.name = "Other";

    expect(fm.model.custom).toBe("--fps=60");
    expect(fm.model.monitor).toBe(3);
    expect(fm.model.name).toBe("Other");
    fm.wrapper.unmount();
  });

  it("treats missing string values in launchArgs as empty strings", () => {
    const fm = mountFormModel();
    fm.launchArgs.value.midi = undefined as unknown as string;
    expect(fm.model.midi).toBe("");
    fm.wrapper.unmount();
  });

  it("does not write the normalized form value back while syncing from launchArgs", () => {
    const fm = mountFormModel();

    fm.model.osc = "9000";
    expect(fm.launchArgs.value.osc).toBe("9000");

    fm.launchArgs.value.osc = undefined as unknown as string;

    // フォーム側は空文字に正規化されるが、同期中は launchArgs へ書き戻さない
    expect(fm.model.osc).toBe("");
    expect(fm.launchArgs.value.osc).toBeUndefined();
    fm.wrapper.unmount();
  });

  it("does not propagate form edits while no profile is selected", () => {
    const fm = mountFormModel(false);

    fm.model.custom = "-batchmode";
    fm.model.monitor = 2;

    expect(fm.launchArgs.value.custom).toBe("");
    expect(fm.launchArgs.value.monitor).toBe(0);
    fm.wrapper.unmount();
  });

  it("keeps the form name empty when the selection is cleared", () => {
    const fm = mountFormModel();
    fm.selected.value = null;
    expect(fm.model.name).toBe("");
    fm.wrapper.unmount();
  });

  it("normalizes form values when applying them to launchArgs", () => {
    const fm = mountFormModel();

    fm.model.screenWidth = 1920.7;
    fm.model.screenHeight = Number.NaN;
    fm.model.monitor = 2.9;
    fm.model.fps = -5;
    fm.model.custom = "-batchmode";
    fm.applyLauncherFormModelToLaunchArgs();

    expect(fm.launchArgs.value).toEqual(
      expect.objectContaining({
        custom: "-batchmode",
        screenWidth: 1920,
        screenHeight: 0,
        monitor: 2,
        fps: 0,
      }),
    );
    // 正規化後の値がフォームへ同期される
    expect(fm.model.screenWidth).toBe(1920);
    expect(fm.model.screenHeight).toBe(0);
    expect(fm.model.monitor).toBe(2);
    expect(fm.model.fps).toBe(0);
    fm.wrapper.unmount();
  });

  it("does not apply the form model without a selected profile", () => {
    const fm = mountFormModel(false);
    fm.applyLauncherFormModelToLaunchArgs();
    expect(fm.launchArgs.value).toEqual(defaultLaunchArgs());
    fm.wrapper.unmount();
  });

  it("exposes validation rules for the enabled value options only", () => {
    const fm = mountFormModel();
    expect(Object.keys(fm.rules.value).sort()).toEqual([
      "custom",
      "instanceId",
      "instanceOwnerId",
      "joinWorldId",
      "name",
    ]);

    fm.valueOptionsEnabled.monitor = true;
    fm.valueOptionsEnabled.resolution = true;
    expect(fm.rules.value.monitor).toBeDefined();
    expect(fm.rules.value.screenWidth).toBeUndefined();

    fm.resolutionPreset.value = "custom";
    expect(fm.rules.value.screenWidth).toBeDefined();
    expect(fm.rules.value.screenHeight).toBeDefined();
    fm.wrapper.unmount();
  });
});
