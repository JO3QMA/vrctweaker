import { describe, it, expect } from "vitest";
import { flushPromises } from "@vue/test-utils";
import LauncherDebugExpertOptions from "../launcher/LauncherDebugExpertOptions.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

type Wrapper = ReturnType<typeof mountLauncherOptions>["wrapper"];

function checked(wrapper: Wrapper, testId: string) {
  return (
    wrapper.get(`[data-testid='${testId}'] input`).element as HTMLInputElement
  ).checked;
}

describe("LauncherDebugExpertOptions", () => {
  it.each([
    ["enable-debug-gui-checkbox", "enableDebugGui"],
    ["enable-sdk-log-levels-checkbox", "enableSDKLogLevels"],
    ["enable-udon-debug-logging-checkbox", "enableUdonDebugLogging"],
    ["watch-worlds-checkbox", "watchWorlds"],
    ["watch-avatars-checkbox", "watchAvatars"],
    ["enforce-world-server-checks-checkbox", "enforceWorldServerChecks"],
    ["disable-amd-stutter-workaround-checkbox", "disableAMDStutterWorkaround"],
  ] as const)("%s binds the %s flag", async (testId, flag) => {
    const { wrapper, launchArgs } = mountLauncherOptions(
      LauncherDebugExpertOptions,
    );
    expect(checked(wrapper, testId)).toBe(false);

    await wrapper.get(`[data-testid='${testId}'] input`).setValue(true);
    expect(launchArgs[flag]).toBe(true);
  });

  it.each([
    ["midi", "midi", "midiEnabledChange"],
    ["ignoreTrackers", "ignore-trackers", "ignoreTrackersEnabledChange"],
    ["osc", "osc", "oscEnabledChange"],
    ["affinity", "affinity", "affinityEnabledChange"],
  ] as const)(
    "%s: shows its field only while enabled, updates the flag, and emits the change",
    async (flag, testId, event) => {
      const off = mountLauncherOptions(LauncherDebugExpertOptions);
      expect(off.wrapper.find(`[data-testid='${testId}-input']`).exists()).toBe(
        false,
      );

      const { wrapper, valueOptionsEnabled } = mountLauncherOptions(
        LauncherDebugExpertOptions,
        { valueOptionsEnabled: { [flag]: true } },
      );
      expect(checked(wrapper, `${testId}-enabled-checkbox`)).toBe(true);

      await wrapper
        .get(`[data-testid='${testId}-enabled-checkbox'] input`)
        .setValue(false);
      expect(valueOptionsEnabled[flag]).toBe(false);
      expect(wrapper.emitted(event)).toHaveLength(1);
    },
  );

  it("binds the MIDI, ignore trackers, and OSC fields to the form model", async () => {
    const { wrapper, launcherFormModel } = mountLauncherOptions(
      LauncherDebugExpertOptions,
      {
        valueOptionsEnabled: { midi: true, ignoreTrackers: true, osc: true },
        launcherFormModel: {
          midi: "device1",
          ignoreTrackers: "serial1",
          osc: "9000",
        },
      },
    );

    const midi = wrapper.get("[data-testid='midi-input']");
    expect((midi.element as HTMLInputElement).value).toBe("device1");
    await midi.setValue("device2");
    expect(launcherFormModel.midi).toBe("device2");

    const osc = wrapper.get("[data-testid='osc-input']");
    expect((osc.element as HTMLInputElement).value).toBe("9000");
    await osc.setValue("9001");
    expect(launcherFormModel.osc).toBe("9001");
  });

  it("renders the affinity editor only while the option is enabled", async () => {
    const off = mountLauncherOptions(LauncherDebugExpertOptions).wrapper;
    expect(off.find("[data-testid='affinity-editor']").exists()).toBe(false);

    const { wrapper, launchArgs } = mountLauncherOptions(
      LauncherDebugExpertOptions,
      {
        valueOptionsEnabled: { affinity: true },
        launchArgs: { affinity: "FF00" },
      },
    );
    expect(wrapper.find("[data-testid='affinity-editor']").exists()).toBe(true);

    // LauncherAffinityEditor は論理プロセッサ数の取得後にコア状態を同期する
    await flushPromises();
    expect(launchArgs.affinity).toBe("FF00");
  });

  it("labels the video decoding radio group and binds the selection", async () => {
    const { wrapper, launchArgs } = mountLauncherOptions(
      LauncherDebugExpertOptions,
      {
        launchArgs: { videoDecoding: "software" },
      },
    );

    const group = wrapper
      .get("[data-testid='video-decoding-default']")
      .element.closest("[role='radiogroup']");
    expect(group?.getAttribute("aria-label")).toBe("動画デコーディング");
    expect(checked(wrapper, "video-decoding-software")).toBe(true);

    await wrapper
      .get("[data-testid='video-decoding-hardware'] input")
      .setValue(true);
    expect(launchArgs.videoDecoding).toBe("hardware");
  });
});
