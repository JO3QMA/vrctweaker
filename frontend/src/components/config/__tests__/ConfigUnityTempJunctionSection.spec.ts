import { afterEach, describe, expect, it, vi } from "vitest";
import { mount, flushPromises, type VueWrapper } from "@vue/test-utils";
import { ElMessageBox } from "element-plus";
import ConfigUnityTempJunctionSection from "../ConfigUnityTempJunctionSection.vue";
import { App } from "../../../wails/app";
import type { UnityTempJunctionStatusDTO } from "../../../wails/app";
import { showToast } from "../../../utils/showToast";
import { testI18n } from "../../../test/setupVitest";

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

const mounted: VueWrapper[] = [];

function mountSection() {
  const wrapper = mount(ConfigUnityTempJunctionSection);
  mounted.push(wrapper);
  return wrapper;
}

afterEach(() => {
  while (mounted.length > 0) {
    mounted.pop()?.unmount();
  }
  vi.restoreAllMocks();
  testI18n.global.locale.value = "ja";
});

describe("ConfigUnityTempJunctionSection", () => {
  it("hides when unsupported", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      supported: false,
      kind: "unsupported",
    });
    const wrapper = mountSection();
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-junction']").exists()).toBe(
      false,
    );
  });

  it("shows normal folder status and create button", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    const wrapper = mountSection();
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
    const wrapper = mountSection();
    await flushPromises();
    const btn = wrapper.find("[data-testid='unity-temp-create-btn']");
    expect(btn.attributes("disabled")).toBeDefined();
    expect(
      wrapper.find("[data-testid='unity-temp-unavailable-reason']").text(),
    ).toContain("別ドライブに設定して保存すると利用できます");
  });

  it("does not tell the user to change drives when the cache cannot be read", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      available: false,
      unavailableReason: "cache_unreadable",
      candidatePath: "",
    });
    const wrapper = mountSection();
    await flushPromises();
    const reason = wrapper.find(
      "[data-testid='unity-temp-unavailable-reason']",
    );
    expect(reason.text()).toContain("キャッシュ設定を読み込めませんでした");
    expect(reason.text()).not.toContain(
      "別ドライブに設定して保存すると利用できます",
    );
  });

  it("does not tell the user to change drives when the cache path is unsafe", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      available: false,
      unavailableReason: "unsafe_cache",
      candidatePath: "",
    });
    const wrapper = mountSection();
    await flushPromises();
    const reason = wrapper.find(
      "[data-testid='unity-temp-unavailable-reason']",
    );
    expect(reason.text()).toContain(
      "キャッシュ先のパスが安全でないため利用できません",
    );
    expect(reason.text()).not.toContain(
      "別ドライブに設定して保存すると利用できます",
    );
  });

  it("blocks actions while VRChat is running", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      vrchatRunning: true,
    });
    const wrapper = mountSection();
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
    const wrapper = mountSection();
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
    expect(
      wrapper.find("[data-testid='unity-temp-status-path']").text(),
    ).toContain("リンク先: D:\\VRChatTweaker\\UnityTemp");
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
    const wrapper = mountSection();
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("リンク先が見つかりません");
    expect(
      wrapper.find("[data-testid='unity-temp-status-path']").text(),
    ).toContain("リンク先: D:\\missing");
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
    const wrapper = mountSection();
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
    const wrapper = mountSection();
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    const message = confirmSpy.mock.calls[0]?.[0] as {
      children?: unknown;
      props?: { style?: { whiteSpace?: string; wordBreak?: string } };
    };
    expect(message?.props?.style?.whiteSpace).toBe("pre-line");
    expect(message?.props?.style?.wordBreak).toBe("break-all");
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
    const wrapper = mountSection();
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
    const wrapper = mountSection();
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

  it("aligns the subsection title with other config subheads", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    const wrapper = mountSection();
    await flushPromises();
    const title = wrapper.find("h3.unity-temp-junction-title");
    expect(title.exists()).toBe(true);
    expect(title.classes()).toContain("text-body-sm");
    expect(title.classes()).not.toContain("text-body");
  });

  it("rechecks status from the refresh button", async () => {
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce({
        ...normalStatus,
        vrchatRunning: true,
      })
      .mockResolvedValueOnce(normalStatus);
    const wrapper = mountSection();
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-recheck-btn']").text(),
    ).toContain("状態を再確認");
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeDefined();
    await wrapper
      .find("[data-testid='unity-temp-recheck-btn']")
      .trigger("click");
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    expect(
      wrapper.find("[data-testid='unity-temp-vrchat-running']").exists(),
    ).toBe(false);
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeUndefined();
  });

  it("refreshes status on window focus and removes the listener on unmount", async () => {
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValue(normalStatus);
    const wrapper = mountSection();
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(1);
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    wrapper.unmount();
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
  });

  it("clears a later status error after a successful recheck", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockRejectedValueOnce(new Error("unity temp junction failed"))
      .mockResolvedValueOnce(normalStatus);
    const wrapper = mountSection();
    await flushPromises();
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-error']").text()).toContain(
      "Unity一時フォルダの状態を取得できませんでした",
    );
    await wrapper
      .find("[data-testid='unity-temp-recheck-btn']")
      .trigger("click");
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-error']").exists()).toBe(
      false,
    );
  });

  it("clears an action error when recheck succeeds", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue(normalStatus);
    vi.spyOn(App, "createUnityTempJunction").mockRejectedValue(
      new Error("unity temp vrchat is running"),
    );
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const wrapper = mountSection();
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-error']").text()).toContain(
      "VRChatが起動中",
    );
    await wrapper
      .find("[data-testid='unity-temp-recheck-btn']")
      .trigger("click");
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-error']").exists()).toBe(
      false,
    );
  });

  it("shows retry UI when the first status load fails", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockRejectedValue(
      new Error("unity temp junction failed"),
    );
    const wrapper = mountSection();
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-junction']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='unity-temp-error']").text()).toContain(
      "Unity一時フォルダの状態を取得できませんでした",
    );
    expect(
      wrapper.find("[data-testid='unity-temp-error']").text(),
    ).not.toContain("変更に失敗しました");
    expect(
      wrapper.find("[data-testid='unity-temp-recheck-btn']").exists(),
    ).toBe(true);
    expect(wrapper.find("[data-testid='unity-temp-create-btn']").exists()).toBe(
      false,
    );
  });

  it("shows a regular file path without a link-target prefix", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      kind: "other",
      targetPath: "",
    });
    const wrapper = mountSection();
    await flushPromises();
    const path = wrapper.find("[data-testid='unity-temp-status-path']").text();
    expect(path).toBe(normalStatus.tempPath);
    expect(path).not.toContain("リンク先:");
  });

  it("does not refetch on focus after an unsupported status", async () => {
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValue({
        ...normalStatus,
        supported: false,
        kind: "unsupported",
      });
    mountSection();
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(1);
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(1);
  });

  it("clears a running action error after locale change and VRChat exit", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockResolvedValueOnce({
        ...normalStatus,
        vrchatRunning: true,
      })
      .mockResolvedValueOnce(normalStatus);
    vi.spyOn(App, "createUnityTempJunction").mockRejectedValue(
      new Error("unity temp vrchat is running"),
    );
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const wrapper = mountSection();
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    testI18n.global.locale.value = "en";
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-vrchat-running']").text(),
    ).toContain("Cannot change this while VRChat is running");
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(wrapper.find("[data-testid='unity-temp-error']").exists()).toBe(
      false,
    );
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeUndefined();
  });

  it("shows a non-junction reparse without create or remove actions", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      ...normalStatus,
      kind: "other",
      targetPath: "D:\\elsewhere",
    });
    const wrapper = mountSection();
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション以外のリンク");
    expect(wrapper.find("[data-testid='unity-temp-create-btn']").exists()).toBe(
      false,
    );
    expect(wrapper.find("[data-testid='unity-temp-remove-btn']").exists()).toBe(
      false,
    );
    expect(
      wrapper.find("[data-testid='unity-temp-recheck-btn']").exists(),
    ).toBe(true);
  });

  it("refreshes status after create even if a focus fetch is in flight", async () => {
    let resolveFocus: ((value: UnityTempJunctionStatusDTO) => void) | undefined;
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockImplementationOnce(
        () =>
          new Promise<UnityTempJunctionStatusDTO>((resolve) => {
            resolveFocus = resolve;
          }),
      )
      .mockResolvedValueOnce({
        ...normalStatus,
        kind: "junction",
        targetPath: "D:\\VRChatTweaker\\UnityTemp",
      });
    vi.spyOn(App, "createUnityTempJunction").mockResolvedValue(undefined);
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    vi.spyOn(showToast, "success").mockImplementation(() => ({
      close: () => {},
    }));
    const wrapper = mountSection();
    await flushPromises();
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    resolveFocus?.(normalStatus);
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(3);
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
  });

  it("queues a follow-up refresh after an in-flight fetch", async () => {
    let resolveRefresh:
      ((value: UnityTempJunctionStatusDTO) => void) | undefined;
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockImplementationOnce(
        () =>
          new Promise<UnityTempJunctionStatusDTO>((resolve) => {
            resolveRefresh = resolve;
          }),
      )
      .mockResolvedValueOnce({
        ...normalStatus,
        kind: "junction",
        targetPath: "D:\\VRChatTweaker\\UnityTemp",
      });
    const wrapper = mountSection();
    await flushPromises();
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    resolveRefresh?.(normalStatus);
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(3);
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
  });

  it("clears a stale running error after VRChat exits", async () => {
    vi.spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockResolvedValueOnce({
        ...normalStatus,
        vrchatRunning: true,
      })
      .mockResolvedValueOnce(normalStatus);
    vi.spyOn(App, "createUnityTempJunction").mockRejectedValue(
      new Error("unity temp vrchat is running"),
    );
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const wrapper = mountSection();
    await flushPromises();
    await wrapper
      .find("[data-testid='unity-temp-create-btn']")
      .trigger("click");
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-vrchat-running']").exists(),
    ).toBe(true);
    expect(wrapper.find("[data-testid='unity-temp-error']").exists()).toBe(
      false,
    );
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-vrchat-running']").exists(),
    ).toBe(false);
    expect(wrapper.find("[data-testid='unity-temp-error']").exists()).toBe(
      false,
    );
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeUndefined();
  });

  it("waits for a queued refresh before refreshStatus resolves", async () => {
    let resolveFocus: ((value: UnityTempJunctionStatusDTO) => void) | undefined;
    let resolveQueued:
      ((value: UnityTempJunctionStatusDTO) => void) | undefined;
    vi.spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockImplementationOnce(
        () =>
          new Promise<UnityTempJunctionStatusDTO>((resolve) => {
            resolveFocus = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise<UnityTempJunctionStatusDTO>((resolve) => {
            resolveQueued = resolve;
          }),
      );
    const wrapper = mountSection();
    await flushPromises();
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    let settled = false;
    const pending = (
      wrapper.vm as unknown as { refreshStatus: () => Promise<void> }
    )
      .refreshStatus()
      .then(() => {
        settled = true;
      });
    await flushPromises();
    expect(settled).toBe(false);
    resolveFocus?.(normalStatus);
    await flushPromises();
    expect(settled).toBe(false);
    resolveQueued?.({
      ...normalStatus,
      kind: "junction",
      targetPath: "D:\\VRChatTweaker\\UnityTemp",
    });
    await pending;
    expect(settled).toBe(true);
    expect(
      wrapper.find("[data-testid='unity-temp-status-tag']").text(),
    ).toContain("ジャンクション設定済み");
  });

  it("skips overlapping status refreshes", async () => {
    let resolveRefresh:
      ((value: UnityTempJunctionStatusDTO) => void) | undefined;
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce(normalStatus)
      .mockImplementationOnce(
        () =>
          new Promise<UnityTempJunctionStatusDTO>((resolve) => {
            resolveRefresh = resolve;
          }),
      )
      .mockResolvedValue(normalStatus);
    const wrapper = mountSection();
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(1);
    window.dispatchEvent(new Event("focus"));
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    window.dispatchEvent(new Event("focus"));
    await wrapper
      .find("[data-testid='unity-temp-recheck-btn']")
      .trigger("click");
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(2);
    resolveRefresh?.(normalStatus);
    await flushPromises();
    expect(statusSpy).toHaveBeenCalledTimes(3);
    wrapper.unmount();
  });
});
