import { afterEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { ElMessageBox } from "element-plus";
import ConfigUnityTempJunctionSection from "../ConfigUnityTempJunctionSection.vue";
import { App } from "../../../wails/app";
import type { UnityTempJunctionStatusDTO } from "../../../wails/app";
import { showToast } from "../../../utils/showToast";

const normalStatus: UnityTempJunctionStatusDTO = {
  supported: true,
  kind: "normal",
  tempPath: "C:\\Users\\x\\AppData\\LocalLow\\Unity\\Temp",
  targetPath: "",
  candidatePath: "D:\\VRChatTweaker\\UnityTemp",
  available: true,
  unavailableReason: "",
  vrchatRunning: false,
};

afterEach(() => {
  vi.restoreAllMocks();
});

describe("ConfigUnityTempJunctionSection", () => {
  it("hides when unsupported", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      supported: false,
      kind: "unsupported",
    });
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-junction']").exists()).toBe(
      false,
    );
  });

  it("shows normal folder status and create button", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("通常フォルダ");
    expect(
      wrapper.find("[data-testid='unity-temp-status-path']").text(),
    ).toContain("LocalLow");
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeUndefined();
    expect(wrapper.find("[data-testid='unity-temp-warning']").text()).toContain(
      "他のUnity製アプリ",
    );
  });

  it("disables create when cache is unset or same drive", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      available: false,
      unavailableReason: "same_drive",
      candidatePath: "",
    });
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    const btn = wrapper.find("[data-testid='unity-temp-create-btn']");
    expect(btn.attributes("disabled")).toBeDefined();
    expect(
      wrapper.find("[data-testid='unity-temp-unavailable-reason']").text(),
    ).toContain("別ドライブ");
  });

  it("blocks actions while VRChat is running", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      vrchatRunning: true,
    });
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-vrchat-running']").text(),
    ).toContain("VRChatが起動中");
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeDefined();
  });

  it("shows junction target and restore button", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      kind: "junction",
      targetPath: "D:\\VRChatTweaker\\UnityTemp",
    });
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
    expect(
      wrapper.find("[data-testid='unity-temp-status-path']").text(),
    ).toContain("D:\\VRChatTweaker\\UnityTemp");
    expect(wrapper.find("[data-testid='unity-temp-remove-btn']").exists()).toBe(
      true,
    );
  });

  it("shows broken junction restore path", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      kind: "broken",
      targetPath: "D:\\missing",
    });
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("リンク先が見つかりません");
    expect(wrapper.find("[data-testid='unity-temp-remove-btn']").exists()).toBe(
      true,
    );
  });

  it("skips create when confirmation is cancelled", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    const createSpy = vi
      .spyOn(App, "createUnityTempJunction")
      .mockResolvedValue(undefined);
    vi.spyOn(ElMessageBox, "confirm").mockRejectedValue("cancel");
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    expect(createSpy).not.toHaveBeenCalled();
  });

  it("shows create confirm paths on separate lines", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    const confirmSpy = vi
      .spyOn(ElMessageBox, "confirm")
      .mockRejectedValue("cancel");
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    const message = confirmSpy.mock.calls[0]?.[0] as {
      children?: unknown;
      props?: { style?: { whiteSpace?: string } };
    };
    expect(message?.props?.style?.whiteSpace).toBe("pre-line");
    expect(String(message?.children ?? "")).toContain(
      "C:\\Users\\x\\AppData\\LocalLow\\Unity\\Temp",
    );
    expect(String(message?.children ?? "")).toContain(
      "D:\\VRChatTweaker\\UnityTemp",
    );
    expect(String(message?.children ?? "")).toContain("\n");
  });

  it("creates junction after confirmation", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockResolvedValueOnce({
        ...normalStatus,
        kind: "junction",
        targetPath: "D:\\VRChatTweaker\\UnityTemp",
      });
    const createSpy = vi
      .spyOn(App, "createUnityTempJunction")
      .mockResolvedValue(undefined);
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    vi.spyOn(showToast, "success").mockImplementation(() => ({
      close: () => {},
    }));
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    expect(createSpy).toHaveBeenCalled();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
  });

  it("maps running error without showing raw backend text", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    vi.spyOn(App, "createUnityTempJunction").mockRejectedValue(
      new Error("unity temp vrchat is running"),
    );
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const wrapper = mount(ConfigUnityTempJunctionSection);
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    const alert = wrapper.find("[data-testid='unity-temp-error']");
    expect(alert.exists()).toBe(true);
    expect(alert.text()).toContain("VRChatが起動中");
    expect(alert.text()).not.toContain("unity temp vrchat is running");
  });
});
