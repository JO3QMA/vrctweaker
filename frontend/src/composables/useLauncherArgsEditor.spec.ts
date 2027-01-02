import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount } from "@vue/test-utils";
import { defineComponent, ref } from "vue";
import type { FormInstance } from "element-plus";
import type { LaunchProfileDTO } from "../wails/app";
import { PRIORITY_OMIT } from "../wails/app";
import { showToast } from "../utils/showToast";
import {
  IK_CALIBRATION_RANGE_DEFAULT,
  IK_CUSTOM_ARM_RATIO_DEFAULT,
} from "../utils/launcherProfileEdits";
import { defaultLaunchArgs } from "../utils/launcherLaunchArgs";
import { useLauncherArgsEditor } from "./useLauncherArgsEditor";

vi.mock("../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      getLogicalProcessorCount: vi.fn().mockResolvedValue(16),
      validateLaunchJoinFields: vi.fn().mockResolvedValue(undefined),
    },
  };
});

const profile: LaunchProfileDTO = {
  id: "1",
  name: "Default",
  arguments: "",
  isDefault: true,
};

function mountEditor(withSelected = true) {
  const selected = ref<LaunchProfileDTO | null>(withSelected ? profile : null);
  const formRef = ref<FormInstance>();
  let editor!: ReturnType<typeof useLauncherArgsEditor>;
  const wrapper = mount(
    defineComponent({
      setup() {
        editor = useLauncherArgsEditor({ selected, formRef });
        return () => null;
      },
    }),
  );
  return { ...editor, selected, formRef, wrapper };
}

describe("useLauncherArgsEditor", () => {
  let errorSpy: ReturnType<typeof vi.spyOn>;

  beforeEach(() => {
    vi.clearAllMocks();
    errorSpy = vi.spyOn(showToast, "error").mockImplementation(() => ({
      close: vi.fn(),
    }));
  });

  describe("value option toggles", () => {
    it.each([
      ["monitor", "onMonitorEnabledChange", "monitor", 1, 0],
      ["fps", "onFpsEnabledChange", "fps", 90, 0],
      [
        "processPriority",
        "onProcessPriorityEnabledChange",
        "processPriority",
        0,
        PRIORITY_OMIT,
      ],
      [
        "mainThreadPriority",
        "onMainThreadPriorityEnabledChange",
        "mainThreadPriority",
        0,
        PRIORITY_OMIT,
      ],
      ["profile", "onProfileEnabledChange", "profile", 0, -1],
      ["midi", "onMidiEnabledChange", "midi", "", ""],
      [
        "ignoreTrackers",
        "onIgnoreTrackersEnabledChange",
        "ignoreTrackers",
        "",
        "",
      ],
      ["osc", "onOscEnabledChange", "osc", "", ""],
      [
        "customArmRatio",
        "onCustomArmRatioEnabledChange",
        "customArmRatio",
        IK_CUSTOM_ARM_RATIO_DEFAULT,
        0,
      ],
      [
        "calibrationRange",
        "onCalibrationRangeEnabledChange",
        "calibrationRange",
        IK_CALIBRATION_RANGE_DEFAULT,
        0,
      ],
    ] as const)(
      "%s: enabling seeds %s and disabling clears it",
      (flag, handler, field, seeded, cleared) => {
        const ed = mountEditor();

        ed.valueOptionsEnabled[flag] = true;
        ed[handler]();
        expect(ed.launchArgs.value[field]).toBe(seeded);

        ed.valueOptionsEnabled[flag] = false;
        ed[handler]();
        expect(ed.launchArgs.value[field]).toBe(cleared);
        ed.wrapper.unmount();
      },
    );

    it("keeps an existing value when enabling", () => {
      const ed = mountEditor();
      ed.launchArgs.value.monitor = 2;
      ed.launchArgs.value.fps = 144;
      ed.launchArgs.value.processPriority = -1;
      ed.launchArgs.value.profile = 3;

      ed.valueOptionsEnabled.monitor = true;
      ed.valueOptionsEnabled.fps = true;
      ed.valueOptionsEnabled.processPriority = true;
      ed.valueOptionsEnabled.profile = true;
      ed.onMonitorEnabledChange();
      ed.onFpsEnabledChange();
      ed.onProcessPriorityEnabledChange();
      ed.onProfileEnabledChange();

      expect(ed.launchArgs.value).toEqual(
        expect.objectContaining({
          monitor: 2,
          fps: 144,
          processPriority: -1,
          profile: 3,
        }),
      );
      ed.wrapper.unmount();
    });

    it("restores the IK defaults when the enabled value is not positive", () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.customArmRatio = true;
      ed.valueOptionsEnabled.calibrationRange = true;
      ed.launchArgs.value.customArmRatio = -1;
      ed.launchArgs.value.calibrationRange = 0;

      ed.onCustomArmRatioEnabledChange();
      ed.onCalibrationRangeEnabledChange();

      expect(ed.launchArgs.value.customArmRatio).toBe(
        IK_CUSTOM_ARM_RATIO_DEFAULT,
      );
      expect(ed.launchArgs.value.calibrationRange).toBe(
        IK_CALIBRATION_RANGE_DEFAULT,
      );
      ed.wrapper.unmount();
    });
  });

  describe("resolution", () => {
    it("seeds FHD when enabling with empty resolution fields", () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.resolution = true;
      ed.onResolutionEnabledChange();
      expect(ed.launchArgs.value.screenWidth).toBe(1920);
      expect(ed.launchArgs.value.screenHeight).toBe(1080);
      expect(ed.resolutionPreset.value).toBe("FHD");
      ed.wrapper.unmount();
    });

    it("detects a custom preset from the current size", () => {
      const ed = mountEditor();
      ed.launchArgs.value.screenWidth = 1600;
      ed.launchArgs.value.screenHeight = 900;
      ed.valueOptionsEnabled.resolution = true;
      ed.onResolutionEnabledChange();
      expect(ed.resolutionPreset.value).toBe("custom");
      expect(ed.launchArgs.value.screenWidth).toBe(1600);
      ed.wrapper.unmount();
    });

    it("fills the height when only the width is set", () => {
      const ed = mountEditor();
      ed.launchArgs.value.screenWidth = 2560;
      ed.valueOptionsEnabled.resolution = true;
      ed.onResolutionEnabledChange();
      expect(ed.launchArgs.value.screenHeight).toBe(1080);
      expect(ed.resolutionPreset.value).toBe("custom");
      ed.wrapper.unmount();
    });

    it("clears the size when disabling", () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.resolution = true;
      ed.onResolutionEnabledChange();

      ed.valueOptionsEnabled.resolution = false;
      ed.onResolutionEnabledChange();
      expect(ed.launchArgs.value.screenWidth).toBe(0);
      expect(ed.launchArgs.value.screenHeight).toBe(0);
      ed.wrapper.unmount();
    });

    it("applies the selected preset to launchArgs and the form model", () => {
      const ed = mountEditor();
      ed.resolutionPreset.value = "4K";
      ed.applyResolutionPreset();
      expect(ed.launchArgs.value.screenWidth).toBe(3840);
      expect(ed.launchArgs.value.screenHeight).toBe(2160);
      expect(ed.form.model.screenWidth).toBe(3840);
      expect(ed.form.model.screenHeight).toBe(2160);
      ed.wrapper.unmount();
    });

    it("normalizes manually entered dimensions", () => {
      const ed = mountEditor();
      ed.onScreenWidthChange(1920.7);
      ed.onScreenHeightChange(1080.2);
      expect(ed.form.model.screenWidth).toBe(1920);
      expect(ed.form.model.screenHeight).toBe(1080);
      expect(ed.launchArgs.value.screenWidth).toBe(1920);

      ed.onScreenWidthChange(undefined);
      expect(ed.form.model.screenWidth).toBe(0);
      ed.wrapper.unmount();
    });
  });

  describe("loading and resetting", () => {
    it("syncs option toggles, preset, and the collapse state from parsed args", () => {
      const ed = mountEditor();
      ed.loadLaunchArgs({
        ...defaultLaunchArgs(),
        screenWidth: 1920,
        screenHeight: 1080,
        monitor: 2,
        fps: 90,
        profile: 0,
        midi: "device1",
        customArmRatio: 0.5,
      });

      expect(ed.valueOptionsEnabled).toEqual(
        expect.objectContaining({
          resolution: true,
          monitor: true,
          fps: true,
          profile: true,
          midi: true,
          customArmRatio: true,
          osc: false,
        }),
      );
      expect(ed.resolutionPreset.value).toBe("FHD");
      expect(ed.advancedCollapseActive.value).toEqual(["advanced"]);
      expect(ed.form.model.monitor).toBe(2);
      ed.wrapper.unmount();
    });

    it("detects a custom preset on load", () => {
      const ed = mountEditor();
      ed.loadLaunchArgs({
        ...defaultLaunchArgs(),
        screenWidth: 1600,
        screenHeight: 900,
      });
      expect(ed.resolutionPreset.value).toBe("custom");
      ed.wrapper.unmount();
    });

    it("keeps the collapse closed when no advanced option is enabled", () => {
      const ed = mountEditor();
      ed.advancedCollapseActive.value = ["advanced"];
      ed.loadLaunchArgs({ ...defaultLaunchArgs(), fps: 0 });
      expect(ed.advancedCollapseActive.value).toEqual([]);
      ed.wrapper.unmount();
    });

    it("resets launch args and option toggles", () => {
      const ed = mountEditor();
      ed.launchArgs.value.noVr = true;
      ed.valueOptionsEnabled.monitor = true;
      ed.launchArgs.value.monitor = 2;

      ed.resetLaunchArgs();

      expect(ed.launchArgs.value).toEqual(defaultLaunchArgs());
      expect(ed.valueOptionsEnabled).toEqual({
        resolution: false,
        monitor: false,
        fps: false,
        processPriority: false,
        mainThreadPriority: false,
        profile: false,
        midi: false,
        ignoreTrackers: false,
        osc: false,
        affinity: false,
        customArmRatio: false,
        calibrationRange: false,
      });
      ed.wrapper.unmount();
    });
  });

  describe("affinity", () => {
    it("seeds the all-cores mask when enabled with an empty affinity", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      await ed.onAffinityEnabledChange();
      expect(ed.launchArgs.value.affinity).toBe("FFFF");
      ed.wrapper.unmount();
    });

    it("keeps an existing affinity value when enabled", async () => {
      const ed = mountEditor();
      ed.launchArgs.value.affinity = "FF00";
      ed.valueOptionsEnabled.affinity = true;
      await ed.onAffinityEnabledChange();
      expect(ed.launchArgs.value.affinity).toBe("FF00");
      ed.wrapper.unmount();
    });

    it("clears the affinity when disabled", async () => {
      const ed = mountEditor();
      ed.launchArgs.value.affinity = "FF00";
      ed.valueOptionsEnabled.affinity = false;
      await ed.onAffinityEnabledChange();
      expect(ed.launchArgs.value.affinity).toBe("");
      ed.wrapper.unmount();
    });

    it("does not seed when the option is disabled while the processor count loads", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      const pending = ed.onAffinityEnabledChange();

      ed.valueOptionsEnabled.affinity = false;
      await ed.onAffinityEnabledChange();
      await pending;

      expect(ed.launchArgs.value.affinity).toBe("");
      ed.wrapper.unmount();
    });

    it("does not seed when the selected profile changes while the processor count loads", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      const pending = ed.onAffinityEnabledChange();

      ed.selected.value = { ...profile, id: "2" };
      await pending;

      expect(ed.launchArgs.value.affinity).toBe("");
      ed.wrapper.unmount();
    });

    it("allows saving while the initial mask is still being resolved", () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      void ed.onAffinityEnabledChange();

      expect(ed.affinityInitPending.value).toBe(true);
      ed.wrapper.unmount();
    });
  });

  describe("affinityBlocksLaunch", () => {
    it("does not block when the affinity option is disabled", async () => {
      const ed = mountEditor();
      ed.launchArgs.value.affinity = "not-hex";
      expect(await ed.affinityBlocksLaunch()).toBe(false);
      expect(errorSpy).not.toHaveBeenCalled();
      ed.wrapper.unmount();
    });

    it("does not block while the initial mask is pending", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      void ed.onAffinityEnabledChange();
      expect(await ed.affinityBlocksLaunch()).toBe(false);
      expect(errorSpy).not.toHaveBeenCalled();
      ed.wrapper.unmount();
    });

    it("blocks when the affinity is empty", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      expect(await ed.affinityBlocksLaunch()).toBe(true);
      expect(errorSpy).toHaveBeenCalledWith(
        "許可するコアを1つ以上選んでください",
      );
      ed.wrapper.unmount();
    });

    it("blocks when the affinity is not valid hex", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      ed.launchArgs.value.affinity = "ZZ";
      expect(await ed.affinityBlocksLaunch()).toBe(true);
      expect(errorSpy).toHaveBeenCalledWith("アフィニティの16進が不正です");
      ed.wrapper.unmount();
    });

    it("blocks when no visible core is allowed", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      ed.launchArgs.value.affinity = "0";
      expect(await ed.affinityBlocksLaunch()).toBe(true);
      expect(errorSpy).toHaveBeenCalledTimes(1);
      ed.wrapper.unmount();
    });

    it("does not block a valid affinity", async () => {
      const ed = mountEditor();
      ed.valueOptionsEnabled.affinity = true;
      ed.launchArgs.value.affinity = "FFFF";
      expect(await ed.affinityBlocksLaunch()).toBe(false);
      expect(errorSpy).not.toHaveBeenCalled();
      ed.wrapper.unmount();
    });
  });

  describe("validateAndApplyEdits", () => {
    function withValidForm(ed: ReturnType<typeof mountEditor>) {
      ed.formRef.value = {
        validate: () => Promise.resolve(true),
      } as unknown as FormInstance;
    }

    it("returns false without a selected profile", async () => {
      const ed = mountEditor(false);
      expect(await ed.validateAndApplyEdits()).toBe(false);
      ed.wrapper.unmount();
    });

    it("returns false when the form is invalid", async () => {
      const ed = mountEditor();
      ed.formRef.value = {
        validate: () => Promise.reject(new Error("invalid")),
      } as unknown as FormInstance;
      expect(await ed.validateAndApplyEdits()).toBe(false);
      expect(ed.selected.value?.name).toBe("Default");
      ed.wrapper.unmount();
    });

    function mountInvalidField(insideCollapse: boolean): {
      item: HTMLElement;
      cleanup: () => void;
    } {
      const item = document.createElement("div");
      if (insideCollapse) {
        const collapse = document.createElement("div");
        collapse.className = "args-collapse";
        const wrap = document.createElement("div");
        wrap.className = "el-collapse-item__wrap";
        wrap.append(item);
        collapse.append(wrap);
        document.body.append(collapse);
        return {
          item,
          cleanup: () => {
            collapse.remove();
          },
        };
      }
      document.body.append(item);
      return {
        item,
        cleanup: () => {
          item.remove();
        },
      };
    }

    it("opens the all-options accordion when a collapsed field fails validation", async () => {
      const field = mountInvalidField(true);
      const ed = mountEditor();
      ed.advancedCollapseActive.value = [];
      ed.formRef.value = {
        validate: () => Promise.reject({ joinWorldId: [{ message: "bad" }] }),
        fields: [
          {
            propString: "joinWorldId",
            validateState: "error",
            $el: field.item,
          },
        ],
      } as unknown as FormInstance;
      expect(await ed.validateAndApplyEdits()).toBe(false);
      expect(ed.advancedCollapseActive.value).toEqual(["advanced"]);
      field.cleanup();
      ed.wrapper.unmount();
    });

    it("leaves the accordion closed when only an outside field fails validation", async () => {
      const field = mountInvalidField(false);
      const ed = mountEditor();
      ed.advancedCollapseActive.value = [];
      ed.formRef.value = {
        validate: () => Promise.reject({ name: [{ message: "required" }] }),
        fields: [
          {
            propString: "name",
            validateState: "error",
            $el: field.item,
          },
        ],
      } as unknown as FormInstance;
      expect(await ed.validateAndApplyEdits()).toBe(false);
      expect(ed.advancedCollapseActive.value).toEqual([]);
      field.cleanup();
      ed.wrapper.unmount();
    });

    it("revalidates collapsed field errors after the accordion transition ends", async () => {
      const field = mountInvalidField(true);
      const wrap = field.item.parentElement as HTMLElement;
      // Element Plus の開閉は height ではなく max-height を遷移する
      wrap.style.transition = "max-height 200ms linear";
      const ed = mountEditor();
      ed.advancedCollapseActive.value = [];
      const validate = vi
        .fn()
        .mockRejectedValue({ joinWorldId: [{ message: "bad" }] });
      ed.formRef.value = {
        validate,
        fields: [
          {
            propString: "joinWorldId",
            validateState: "error",
            $el: field.item,
          },
        ],
      } as unknown as FormInstance;

      const pending = ed.validateAndApplyEdits();
      await vi.waitFor(() => {
        expect(ed.advancedCollapseActive.value).toEqual(["advanced"]);
      });
      expect(validate).toHaveBeenCalledTimes(1);
      await vi.waitFor(
        () => {
          wrap.dispatchEvent(
            new TransitionEvent("transitionend", {
              propertyName: "max-height",
            }),
          );
          expect(validate).toHaveBeenCalledTimes(2);
        },
        { timeout: 150 },
      );
      expect(await pending).toBe(false);
      expect(validate).toHaveBeenCalledTimes(2);
      field.cleanup();
      ed.wrapper.unmount();
    });

    it("leaves the accordion closed when a valid form is applied", async () => {
      const ed = mountEditor();
      withValidForm(ed);
      ed.advancedCollapseActive.value = [];
      expect(await ed.validateAndApplyEdits()).toBe(true);
      expect(ed.advancedCollapseActive.value).toEqual([]);
      ed.wrapper.unmount();
    });

    it("trims the name and applies the form model when valid", async () => {
      const ed = mountEditor();
      withValidForm(ed);
      ed.form.model.name = "  Renamed  ";
      ed.form.model.custom = "-batchmode";
      ed.form.model.monitor = 2.9;

      expect(await ed.validateAndApplyEdits()).toBe(true);

      expect(ed.selected.value?.name).toBe("Renamed");
      expect(ed.form.model.name).toBe("Renamed");
      expect(ed.launchArgs.value).toEqual(
        expect.objectContaining({ custom: "-batchmode", monitor: 2 }),
      );
      ed.wrapper.unmount();
    });

    it("does not apply the form model when the affinity check blocks", async () => {
      const ed = mountEditor();
      withValidForm(ed);
      ed.form.model.custom = "-batchmode";
      ed.valueOptionsEnabled.affinity = true;

      expect(await ed.validateAndApplyEdits()).toBe(false);
      expect(ed.launchArgs.value.custom).toBe("-batchmode");
      expect(ed.launchArgs.value.affinity).toBe("");
      ed.wrapper.unmount();
    });
  });
});
