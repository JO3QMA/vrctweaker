import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import { ElMessageBox, ElSlider } from "element-plus";
import ConfigView from "../ConfigView.vue";
import { App } from "../../wails/app";
import { showToast } from "../../utils/showToast";
import * as elFormValidate from "../../utils/elFormValidate";
import type { VRChatConfigDTO } from "../../wails/app";

const router = createRouter({
  history: createWebHashHistory(),
  routes: [{ path: "/config", component: ConfigView }],
});

/** ElRadioButton の root label 要素を返す（exists チェック用） */
function radioLabel(wrapper: ReturnType<typeof mount>, testId: string) {
  return wrapper.find(`[data-testid="${testId}"]`);
}

/** ElRadioButton 内の native radio input を返す（checked / click 用） */
function radioInput(wrapper: ReturnType<typeof mount>, testId: string) {
  return wrapper.find(`[data-testid="${testId}"] input`);
}

/** ElInputNumber 内の native input を返す（value / disabled / setValue 用） */
function numInput(wrapper: ReturnType<typeof mount>, testId: string) {
  return wrapper.find(`[data-testid="${testId}"] input`);
}

/** ElInput の内側 input を返す */
function textInput(wrapper: ReturnType<typeof mount>, testId: string) {
  const root = wrapper.find(`[data-testid="${testId}"]`);
  if (root.exists()) {
    const inner = root.find("input");
    return inner.exists() ? inner : root;
  }
  const idMap: Record<string, string> = {
    "picture-output-folder-input": "picture-output-folder",
    "cache-directory-input": "cache-directory",
  };
  const byId = wrapper.find(`#${idMap[testId] ?? testId}`);
  if (byId.exists()) {
    const inner = byId.find("input");
    return inner.exists() ? inner : byId;
  }
  return root;
}

const sampleConfig: VRChatConfigDTO = {
  cameraResWidth: 1920,
  cameraResHeight: 1080,
  screenshotResWidth: 1920,
  screenshotResHeight: 1080,
  pictureOutputFolder: "C:\\Pictures\\VRChat",
  pictureOutputSplitByDate: true,
  fpvSteadycamFov: 55,
  cacheDirectory: "C:\\VRChat\\Cache",
  cacheSize: 30,
  cacheExpiryDelay: 30,
  disableRichPresence: false,
  particleLimiter: {
    configExists: true,
    limiterEnabled: { value: true, isSet: true, default: false },
    fields: [],
  },
  particleSave: {
    limiterEnabled: true,
    intValues: {},
    resetKeys: [],
  },
};

async function mountEditor() {
  vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
  vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
  await router.push("/config");
  await router.isReady();
  const wrapper = mount(ConfigView, { global: { plugins: [router] } });
  await flushPromises();
  await wrapper.find("[data-testid='create-config-btn']").trigger("click");
  await flushPromises();
  return wrapper;
}

describe("ConfigView", () => {
  it("renders page title", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    expect(wrapper.find(".page-title").text()).toBe("その他の設定");
  });

  it("shows create button when config does not exist", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    expect(wrapper.find("[data-testid='create-config-btn']").exists()).toBe(
      true,
    );
  });

  it("has camera resolution preset toggles", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(radioLabel(wrapper, "camera-preset-fhd").exists()).toBe(true);
    expect(radioLabel(wrapper, "camera-preset-wqhd").exists()).toBe(true);
    expect(radioLabel(wrapper, "camera-preset-4k").exists()).toBe(true);
    expect(radioLabel(wrapper, "camera-preset-8k").exists()).toBe(true);
    expect(radioLabel(wrapper, "camera-preset-custom").exists()).toBe(true);
  });

  it("has screenshot resolution preset toggles", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(radioLabel(wrapper, "screenshot-preset-fhd").exists()).toBe(true);
    expect(radioLabel(wrapper, "screenshot-preset-4k").exists()).toBe(true);
    expect(radioLabel(wrapper, "screenshot-preset-custom").exists()).toBe(true);
  });

  it("disables camera resolution inputs when preset is not custom", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    // FHD プリセットを選択（inner radio input に setValue で確実に変更）
    await radioInput(wrapper, "camera-preset-fhd").setValue(true);
    await wrapper.vm.$nextTick();

    // ElInputNumber 内の input で disabled を確認
    expect(
      (numInput(wrapper, "camera-width-input").element as HTMLInputElement)
        .disabled,
    ).toBe(true);
    expect(
      (numInput(wrapper, "camera-height-input").element as HTMLInputElement)
        .disabled,
    ).toBe(true);
  });

  it("enables camera resolution inputs when preset is custom", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    await radioInput(wrapper, "camera-preset-custom").setValue(true);
    await wrapper.vm.$nextTick();

    expect(
      (numInput(wrapper, "camera-width-input").element as HTMLInputElement)
        .disabled,
    ).toBe(false);
  });

  it("has save and delete buttons in editor", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(true);
    expect(wrapper.find("[data-testid='delete-config-btn']").exists()).toBe(
      true,
    );
  });

  it("has cache settings inputs", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(wrapper.find("[data-testid='cache-size-input']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='cache-expiry-input']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='cache-directory-input']").exists()).toBe(
      true,
    );
  });

  it("shows cache size and expiry default to 30", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    // ElInputNumber の内側 input で value を確認
    expect(
      (numInput(wrapper, "cache-size-input").element as HTMLInputElement).value,
    ).toBe("30");
    expect(
      (numInput(wrapper, "cache-expiry-input").element as HTMLInputElement)
        .value,
    ).toBe("30");
  });

  it("clamps cache size to 30 on blur when value is less than 30", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    const cacheInner = numInput(wrapper, "cache-size-input");
    await cacheInner.setValue(20);
    await cacheInner.trigger("blur");
    await wrapper.vm.$nextTick();

    expect((cacheInner.element as HTMLInputElement).value).toBe("30");
  });

  it("clamps cache expiry to 30 on blur when value is less than 30", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    const expiryInner = numInput(wrapper, "cache-expiry-input");
    await expiryInner.setValue(10);
    await expiryInner.trigger("blur");
    await wrapper.vm.$nextTick();

    expect((expiryInner.element as HTMLInputElement).value).toBe("30");
  });

  it("has Steadycam FOV slider and number input", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(wrapper.find("[data-testid='steadycam-fov-slider']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='steadycam-fov-input']").exists()).toBe(
      true,
    );
  });

  it("shows Steadycam FOV input as empty by default with placeholder 50", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    // ElInputNumber の内側 input で確認
    const fovInner = numInput(wrapper, "steadycam-fov-input")
      .element as HTMLInputElement;
    expect(fovInner.value).toBe("");
    expect(fovInner.placeholder).toBe("50");

    // ElSlider の modelValue がデフォルト値 (50) になっていることを確認
    const sliderComp = wrapper.findComponent(ElSlider);
    expect(sliderComp.props("modelValue")).toBe(50);
  });

  it("syncs Steadycam FOV slider and number input", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    const sliderComp = wrapper.findComponent(ElSlider);
    const fovInner = numInput(wrapper, "steadycam-fov-input");

    // スライダーの input イベントをエミット → 数値入力に反映
    await sliderComp.vm.$emit("input", 75);
    await wrapper.vm.$nextTick();
    expect((fovInner.element as HTMLInputElement).value).toBe("75");

    // 数値入力を変更 → スライダーに反映
    await fovInner.setValue("60");
    await fovInner.trigger("input");
    await wrapper.vm.$nextTick();
    expect(sliderComp.props("modelValue")).toBe(60);
  });

  it("clamps Steadycam FOV to 30-100 on blur", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    const fovInner = numInput(wrapper, "steadycam-fov-input");
    await fovInner.setValue(20);
    await fovInner.trigger("input");
    await fovInner.trigger("blur");
    await wrapper.vm.$nextTick();
    expect((fovInner.element as HTMLInputElement).value).toBe("30");
  });

  it("has rich presence toggle", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    expect(
      wrapper.find("[data-testid='disable-rich-presence-checkbox']").exists(),
    ).toBe(true);
  });

  it("sets aria-label on camera and screenshot resolution radio groups", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, {
      global: { plugins: [router] },
    });
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await wrapper.vm.$nextTick();

    const cam = wrapper
      .get("[data-testid='camera-preset-hd']")
      .element.closest("[role='radiogroup']");
    expect(cam?.getAttribute("aria-label")).toBe("カメラ解像度プリセット");

    const shot = wrapper
      .get("[data-testid='screenshot-preset-hd']")
      .element.closest("[role='radiogroup']");
    expect(shot?.getAttribute("aria-label")).toBe(
      "スクリーンショット解像度プリセット",
    );
  });
});

describe("ConfigView save and delete", () => {
  beforeEach(() => {
    vi.spyOn(App, "openDirectoryDialog").mockResolvedValue(null);
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("saves config and shows success alert", async () => {
    const wrapper = await mountEditor();

    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();

    expect(App.saveVRChatConfig).toHaveBeenCalled();
    expect(wrapper.text()).toContain("保存しました");
  });

  it("shows save error when App.saveVRChatConfig fails", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig")
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error("disk full"));
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await flushPromises();

    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();

    expect(wrapper.find(".el-alert--error").text()).toContain("disk full");
  });

  it("includes rich presence and split-by-date flags in save payload", async () => {
    const wrapper = await mountEditor();
    vi.mocked(App.saveVRChatConfig).mockClear();

    const richPresence = wrapper.find(
      "[data-testid='disable-rich-presence-checkbox'] input",
    );
    await richPresence.setValue(true);
    await wrapper.vm.$nextTick();

    const splitByDate = wrapper.find(
      "[data-testid='picture-split-by-date-checkbox'] input",
    );
    await splitByDate.setValue(false);
    await wrapper.vm.$nextTick();

    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();

    expect(App.saveVRChatConfig).toHaveBeenCalledWith(
      expect.objectContaining({
        disableRichPresence: true,
        pictureOutputSplitByDate: false,
      }),
    );
  });

  it("deletes config after confirmation", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    vi.spyOn(App, "deleteVRChatConfig").mockResolvedValue(undefined);
    const wrapper = await mountEditor();

    await wrapper.find("[data-testid='delete-config-btn']").trigger("click");
    await flushPromises();

    expect(App.deleteVRChatConfig).toHaveBeenCalled();
    expect(wrapper.find("[data-testid='create-config-btn']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(
      false,
    );
  });

  it("does not delete config when confirmation is cancelled", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockRejectedValue(new Error("cancel"));
    vi.spyOn(App, "deleteVRChatConfig").mockResolvedValue(undefined);
    const wrapper = await mountEditor();

    await wrapper.find("[data-testid='delete-config-btn']").trigger("click");
    await flushPromises();

    expect(App.deleteVRChatConfig).not.toHaveBeenCalled();
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(true);
  });

  it("shows delete error when App.deleteVRChatConfig fails", async () => {
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    vi.spyOn(App, "deleteVRChatConfig").mockRejectedValueOnce(
      new Error("permission denied"),
    );
    const wrapper = await mountEditor();

    await wrapper.find("[data-testid='delete-config-btn']").trigger("click");
    await flushPromises();

    expect(wrapper.find(".el-alert--error").text()).toContain(
      "permission denied",
    );
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(true);
  });
});

describe("ConfigView browse and load", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("browse picture output folder sets input value", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "openDirectoryDialog").mockResolvedValue(
      "D:\\VRChat\\Pictures",
    );
    const wrapper = await mountEditor();

    await wrapper
      .find("[data-testid='picture-output-folder-browse']")
      .trigger("click");
    await flushPromises();

    expect(
      (
        textInput(wrapper, "picture-output-folder-input")
          .element as HTMLInputElement
      ).value,
    ).toBe("D:\\VRChat\\Pictures");
  });

  it("browse cache directory sets input value", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "openDirectoryDialog").mockResolvedValue("D:\\VRChat\\Cache");
    const wrapper = await mountEditor();

    await wrapper
      .find("[data-testid='cache-directory-browse']")
      .trigger("click");
    await flushPromises();

    expect(
      (textInput(wrapper, "cache-directory-input").element as HTMLInputElement)
        .value,
    ).toBe("D:\\VRChat\\Cache");
  });

  it("loads existing config into editor on mount", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(true);
    vi.spyOn(App, "getVRChatConfig").mockResolvedValue(sampleConfig);
    await router.push("/config");
    await router.isReady();

    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();

    expect(App.getVRChatConfig).toHaveBeenCalled();
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(true);
    expect(wrapper.find("[data-testid='create-config-btn']").exists()).toBe(
      false,
    );
    expect(
      (numInput(wrapper, "camera-width-input").element as HTMLInputElement)
        .value,
    ).toBe("1920");
    expect(
      (numInput(wrapper, "camera-height-input").element as HTMLInputElement)
        .value,
    ).toBe("1080");
    expect(
      (
        textInput(wrapper, "picture-output-folder-input")
          .element as HTMLInputElement
      ).value,
    ).toBe(sampleConfig.pictureOutputFolder);
  });

  it("shows create button when getVRChatConfig fails on mount", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(true);
    vi.spyOn(App, "getVRChatConfig").mockRejectedValue(
      new Error("read failed"),
    );
    await router.push("/config");
    await router.isReady();

    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();

    expect(wrapper.find("[data-testid='create-config-btn']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(
      false,
    );
  });

  it("shows create error message when initial create fails", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockRejectedValueOnce(
      new Error("create failed"),
    );
    await router.push("/config");
    await router.isReady();

    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await flushPromises();

    expect(wrapper.find("[data-testid='create-config-btn']").exists()).toBe(
      true,
    );
    expect(wrapper.find("[data-testid='save-config-btn']").exists()).toBe(
      false,
    );
  });

  it("clamps cache values below minimum when saving", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();
    await wrapper.find("[data-testid='create-config-btn']").trigger("click");
    await flushPromises();
    vi.mocked(App.saveVRChatConfig).mockClear();

    const cacheInner = numInput(wrapper, "cache-size-input");
    await cacheInner.setValue(10);
    await cacheInner.trigger("blur");
    await wrapper.vm.$nextTick();

    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();

    expect(App.saveVRChatConfig).toHaveBeenCalledWith(
      expect.objectContaining({ cacheSize: 30 }),
    );
  });
});

describe("ConfigView disk usage", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders disk usage panels in photo and cache sections", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      resolvedPath: "/data/cache",
      directoryBytes: 1,
      limitBytes: 30_000_000_000,
      volumeTotalBytes: 100,
      volumeFreeBytes: 50,
    });
    const wrapper = await mountEditor();
    await flushPromises();
    expect(
      wrapper.find('[data-testid="disk-usage-panel-picture"]').exists(),
    ).toBe(true);
    expect(
      wrapper.find('[data-testid="disk-usage-panel-cache"]').exists(),
    ).toBe(true);
  });

  it("shows disk usage error in panel", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "getVRChatConfigDiskUsage").mockResolvedValue({
      resolvedPath: "C:\\Missing\\Cache",
      directoryBytes: 0,
      limitBytes: 30_000_000_000,
      volumeTotalBytes: 0,
      volumeFreeBytes: 0,
      error: "disk usage path does not exist",
    });
    const wrapper = await mountEditor();
    await flushPromises();
    expect(
      wrapper.find('[data-testid="disk-usage-error-cache"]').exists(),
    ).toBe(true);
  });
});

describe("ConfigView asset cache clear", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("skips asset cache clear when confirmation is cancelled", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "resolveVRChatAssetCachePath").mockResolvedValue(
      "C:\\VRChat\\Cache",
    );
    const clearSpy = vi
      .spyOn(App, "clearVRChatAssetCache")
      .mockResolvedValue(0);
    vi.spyOn(ElMessageBox, "confirm").mockRejectedValue("cancel");
    const wrapper = await mountEditor();

    await wrapper
      .find("[data-testid='asset-cache-clear-btn']")
      .trigger("click");
    await flushPromises();

    expect(App.resolveVRChatAssetCachePath).toHaveBeenCalled();
    expect(clearSpy).not.toHaveBeenCalled();
  });

  it("shows asset cache clear success count", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "resolveVRChatAssetCachePath").mockResolvedValue(
      "C:\\VRChat\\Cache",
    );
    vi.spyOn(App, "clearVRChatAssetCache").mockResolvedValue(12);
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const successSpy = vi
      .spyOn(showToast, "success")
      .mockImplementation(() => ({
        close: () => {},
      }));
    const wrapper = await mountEditor();

    await wrapper
      .find("[data-testid='asset-cache-clear-btn']")
      .trigger("click");
    await flushPromises();

    expect(App.clearVRChatAssetCache).toHaveBeenCalled();
    expect(successSpy).toHaveBeenCalled();
    const msg = String(successSpy.mock.calls[0]?.[0] ?? "");
    expect(msg).toContain("12");
  });

  it("does not save when form validation fails", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(true);
    vi.spyOn(App, "getVRChatConfig").mockResolvedValue(sampleConfig);
    const saveSpy = vi
      .spyOn(App, "saveVRChatConfig")
      .mockResolvedValue(undefined);
    const validateSpy = vi
      .spyOn(elFormValidate, "validateElForms")
      .mockResolvedValue(false);
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();
    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();
    expect(validateSpy).toHaveBeenCalled();
    expect(saveSpy).not.toHaveBeenCalled();
    validateSpy.mockRestore();
  });

  it("shows unity temp junction block when status is supported", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "getUnityTempJunctionStatus").mockResolvedValue({
      supported: true,
      kind: "normal",
      tempPath: "C:\\Users\\x\\AppData\\LocalLow\\Unity\\Temp",
      targetPath: "",
      candidatePath: "D:\\VRChatTweaker\\UnityTemp",
      available: true,
      unavailableReason: "",
      vrchatRunning: false,
    });
    const wrapper = await mountEditor();
    expect(wrapper.find("[data-testid='unity-temp-junction']").exists()).toBe(
      true,
    );
    expect(
      wrapper.find("[data-testid='unity-temp-recheck-btn']").exists(),
    ).toBe(true);
    const html = wrapper.html();
    expect(html.indexOf("asset-cache-clear-btn")).toBeGreaterThan(-1);
    expect(html.indexOf("unity-temp-junction")).toBeGreaterThan(
      html.indexOf("asset-cache-clear-btn"),
    );
  });

  it("refreshes unity temp status after saving a cache directory on another drive", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(true);
    vi.spyOn(App, "getVRChatConfig")
      .mockResolvedValueOnce(sampleConfig)
      .mockResolvedValue({
        ...sampleConfig,
        cacheDirectory: "D:\\VRChat\\Cache",
      });
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    const statusSpy = vi
      .spyOn(App, "getUnityTempJunctionStatus")
      .mockResolvedValueOnce({
        supported: true,
        kind: "normal",
        tempPath: "C:\\Users\\x\\AppData\\LocalLow\\Unity\\Temp",
        targetPath: "",
        candidatePath: "",
        available: false,
        unavailableReason: "same_drive",
        vrchatRunning: false,
      })
      .mockResolvedValue({
        supported: true,
        kind: "normal",
        tempPath: "C:\\Users\\x\\AppData\\LocalLow\\Unity\\Temp",
        targetPath: "",
        candidatePath: "D:\\VRChatTweaker\\UnityTemp",
        available: true,
        unavailableReason: "",
        vrchatRunning: false,
      });
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(ConfigView, { global: { plugins: [router] } });
    await flushPromises();
    expect(
      wrapper.find("[data-testid='unity-temp-unavailable-reason']").exists(),
    ).toBe(true);
    expect(statusSpy).toHaveBeenCalledTimes(1);

    await textInput(wrapper, "cache-directory-input").setValue(
      "D:\\VRChat\\Cache",
    );
    await wrapper.find("[data-testid='save-config-btn']").trigger("click");
    await flushPromises();

    expect(App.saveVRChatConfig).toHaveBeenCalled();
    expect(statusSpy.mock.calls.length).toBeGreaterThan(1);
    expect(
      wrapper.find("[data-testid='unity-temp-unavailable-reason']").exists(),
    ).toBe(false);
    expect(
      wrapper
        .find("[data-testid='unity-temp-create-btn']")
        .attributes("disabled"),
    ).toBeUndefined();
  });

  it("shows asset cache clear blocked when vrchat running", async () => {
    vi.spyOn(App, "vrchatConfigExists").mockResolvedValue(false);
    vi.spyOn(App, "saveVRChatConfig").mockResolvedValue(undefined);
    vi.spyOn(App, "resolveVRChatAssetCachePath").mockResolvedValue(
      "C:\\VRChat\\Cache",
    );
    vi.spyOn(App, "clearVRChatAssetCache").mockRejectedValue(
      new Error("vrchat is running"),
    );
    vi.spyOn(ElMessageBox, "confirm").mockResolvedValue(undefined as never);
    const wrapper = await mountEditor();

    await wrapper
      .find("[data-testid='asset-cache-clear-btn']")
      .trigger("click");
    await flushPromises();

    const alert = wrapper.find("[data-testid='asset-cache-clear-error']");
    expect(alert.exists()).toBe(true);
    expect(alert.text()).toMatch(/VRChat|起動|running/i);
  });
});
