import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { ElDatePicker, ElProgress } from "element-plus";
import { ref } from "vue";
import GalleryView from "../GalleryView.vue";
import * as galleryThumbnailCache from "../galleryThumbnailCache";
import { App, type ScreenshotDTO, type VRChatConfigDTO } from "../../wails/app";

/** jsdom ではスクロール計測が安定しないため、十分な行を可視として返す。 */
const MOCK_VIRTUAL_ROW_HEIGHT = 48;
const MOCK_VIRTUAL_ROW_COUNT = 48;

vi.mock("@tanstack/vue-virtual", async (importOriginal) => {
  const actual = await importOriginal<typeof import("@tanstack/vue-virtual")>();
  return {
    ...actual,
    useVirtualizer: () =>
      ref({
        getVirtualItems: () =>
          Array.from({ length: MOCK_VIRTUAL_ROW_COUNT }, (_, index) => ({
            key: index,
            index,
            start: index * MOCK_VIRTUAL_ROW_HEIGHT,
            end: (index + 1) * MOCK_VIRTUAL_ROW_HEIGHT,
            size: MOCK_VIRTUAL_ROW_HEIGHT,
            lane: 0,
          })),
        getTotalSize: () => MOCK_VIRTUAL_ROW_COUNT * MOCK_VIRTUAL_ROW_HEIGHT,
        measure: () => {},
      }),
  };
});

const {
  mockScreenshots,
  mockSearchScreenshots,
  mockScanScreenshotDir,
  mockIsGalleryScanning,
  mockGetVRChatConfig,
  mockDefaultVRChatPictureFolder,
  mockJoinWorldFromScreenshot,
  mockScreenshotThumbnailDataURL,
  mockOpenScreenshotExternally,
  mockRevealScreenshotInFileManager,
  mockGetScreenshotImageDimensions,
  mockEstimateScreenshotExport,
  mockExportScreenshotForSharing,
  mockScreenshotPlaybackDataURL,
  mockNavigateToUserProfile,
  mockShowToastError,
  mockShowToastWarning,
} = vi.hoisted(() => ({
  mockScreenshots: vi.fn(),
  mockSearchScreenshots: vi.fn(),
  mockScanScreenshotDir: vi.fn(),
  mockIsGalleryScanning: vi.fn(),
  mockGetVRChatConfig: vi.fn(),
  mockDefaultVRChatPictureFolder: vi.fn(),
  mockJoinWorldFromScreenshot: vi.fn(),
  mockScreenshotThumbnailDataURL: vi.fn(),
  mockOpenScreenshotExternally: vi.fn(),
  mockRevealScreenshotInFileManager: vi.fn(),
  mockGetScreenshotImageDimensions: vi.fn(),
  mockEstimateScreenshotExport: vi.fn(),
  mockExportScreenshotForSharing: vi.fn(),
  mockScreenshotPlaybackDataURL: vi.fn(),
  mockNavigateToUserProfile: vi.fn().mockResolvedValue(undefined),
  mockShowToastError: vi.fn(),
  mockShowToastWarning: vi.fn(),
}));

vi.mock("../../utils/showToast", () => ({
  showToast: {
    error: mockShowToastError,
    success: vi.fn(),
    warning: mockShowToastWarning,
  },
}));

vi.mock("vue-router", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("../../utils/userProfileNavigation", () => ({
  navigateToUserProfile: mockNavigateToUserProfile,
}));

vi.mock("../../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      screenshots: mockScreenshots,
      searchScreenshots: mockSearchScreenshots,
      scanScreenshotDir: mockScanScreenshotDir,
      isGalleryScanning: mockIsGalleryScanning,
      getVRChatConfig: mockGetVRChatConfig,
      defaultVRChatPictureFolder: mockDefaultVRChatPictureFolder,
      joinWorldFromScreenshot: mockJoinWorldFromScreenshot,
      screenshotThumbnailDataURL: mockScreenshotThumbnailDataURL,
      openScreenshotExternally: mockOpenScreenshotExternally,
      revealScreenshotInFileManager: mockRevealScreenshotInFileManager,
      getScreenshotImageDimensions: mockGetScreenshotImageDimensions,
      estimateScreenshotExport: mockEstimateScreenshotExport,
      exportScreenshotForSharing: mockExportScreenshotForSharing,
      screenshotPlaybackDataURL: mockScreenshotPlaybackDataURL,
      estimateGalleryAnimation: vi.fn(),
      createGalleryAnimation: vi.fn(),
      cancelGalleryAnimationEstimate: vi.fn().mockResolvedValue(undefined),
      screenshotExportPreviewDataURL: vi.fn().mockResolvedValue(""),
      revealExportedFile: vi.fn(),
      openDirectoryDialog: vi.fn().mockResolvedValue(""),
    },
  };
});

const sampleShot: ScreenshotDTO = {
  id: "s1",
  filePath: "C:/VRChat/2024/shot.png",
  worldId: "wrld_abc",
  worldName: "Test World",
  takenAt: "2024-01-15T12:00:00Z",
  fileSizeBytes: 12345,
};

const defaultConfig: VRChatConfigDTO = {
  cameraResWidth: 1920,
  cameraResHeight: 1080,
  screenshotResWidth: 1920,
  screenshotResHeight: 1080,
  pictureOutputFolder: "C:/Pictures/VRChat",
  pictureOutputSplitByDate: true,
  fpvSteadycamFov: 90,
  cacheDirectory: "",
  cacheSize: 0,
  cacheExpiryDelay: 0,
  disableRichPresence: undefined,
  particleLimiter: {
    configExists: true,
    limiterEnabled: { value: false, isSet: false, default: false },
    fields: [],
  },
  particleSave: {
    limiterEnabled: false,
    intValues: {},
    resetKeys: [],
  },
};

describe("GalleryView", () => {
  let host: HTMLDivElement;
  let wailsEventListeners: Record<string, (data?: unknown) => void>;

  beforeEach(() => {
    wailsEventListeners = {};
    Object.defineProperty(window, "runtime", {
      configurable: true,
      enumerable: true,
      value: {
        EventsOn: (eventName: string, cb: (data?: unknown) => void) => {
          wailsEventListeners[eventName] = cb;
          return () => {
            delete wailsEventListeners[eventName];
          };
        },
      },
    });

    host = document.createElement("div");
    host.style.width = "960px";
    host.style.height = "800px";
    host.style.display = "flex";
    host.style.flexDirection = "column";
    document.body.appendChild(host);

    vi.clearAllMocks();
    mockScreenshots.mockResolvedValue([sampleShot]);
    mockSearchScreenshots.mockResolvedValue([sampleShot]);
    mockIsGalleryScanning.mockResolvedValue(false);
    mockScanScreenshotDir.mockImplementation((_path: string) =>
      Promise.resolve(3).then((count) => {
        queueMicrotask(() => {
          wailsEventListeners["gallery:scan-done"]?.({ count });
        });
        return count;
      }),
    );
    mockGetVRChatConfig.mockResolvedValue({ ...defaultConfig });
    mockDefaultVRChatPictureFolder.mockResolvedValue("C:/Temp/Pictures/VRChat");
    mockJoinWorldFromScreenshot.mockResolvedValue(undefined);
    mockScreenshotThumbnailDataURL.mockResolvedValue(
      "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0aHBwgJC4nICIsIxwcKDcpLDAxNDQ0Hyc5PTgyPC4zNDL/wAARCAABAAEDAREAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAr/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCwAA8A/9k=",
    );
    mockOpenScreenshotExternally.mockResolvedValue(undefined);
    mockRevealScreenshotInFileManager.mockResolvedValue(undefined);
    mockGetScreenshotImageDimensions.mockResolvedValue({
      width: 1920,
      height: 1080,
    });
    mockEstimateScreenshotExport.mockResolvedValue({
      width: 1920,
      height: 1080,
      byteSize: 500_000,
      jpegQuality: 85,
    });
    mockExportScreenshotForSharing.mockResolvedValue({
      outputPath: "C:/VRChat/vrctweaker-exports/shot_export.jpg",
      width: 1920,
      height: 1080,
      byteSize: 500_000,
      jpegQuality: 85,
    });
    mockScreenshotPlaybackDataURL.mockResolvedValue(
      "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
    );
  });

  afterEach(() => {
    vi.useRealTimers();
    Reflect.deleteProperty(window, "runtime");
    host.remove();
  });

  it("shows loading panel with spinner while screenshots load", async () => {
    let resolveLoad!: (v: ScreenshotDTO[]) => void;
    mockScreenshots.mockReturnValue(
      new Promise<ScreenshotDTO[]>((resolve) => {
        resolveLoad = resolve;
      }),
    );
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    expect(wrapper.find('[data-testid="gallery-loading"]').exists()).toBe(true);
    expect(wrapper.find(".is-loading").exists()).toBe(true);

    resolveLoad([]);
    await flushPromises();
    expect(wrapper.find('[data-testid="gallery-loading"]').exists()).toBe(
      false,
    );
  });

  it("shows empty state with sync action when list is empty and no filters", async () => {
    mockScreenshots.mockResolvedValue([]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    expect(wrapper.find('[data-testid="gallery-empty"]').exists()).toBe(true);
    expect(wrapper.find('[data-testid="gallery-empty-sync"]').exists()).toBe(
      true,
    );
    expect(wrapper.find('[data-testid="gallery-empty-hint"]').exists()).toBe(
      true,
    );
    expect(
      wrapper.find('[data-testid="gallery-empty-clear-filters"]').exists(),
    ).toBe(false);
  });

  it("shows filtered empty state with clear filters when search has no results", async () => {
    mockScreenshots.mockResolvedValue([]);
    mockSearchScreenshots.mockResolvedValue([]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("wrld_none");
    await filterInput.trigger("keyup.enter");
    await flushPromises();

    expect(wrapper.find('[data-testid="gallery-empty"]').exists()).toBe(true);
    expect(
      wrapper.find('[data-testid="gallery-empty-clear-filters"]').exists(),
    ).toBe(true);
    expect(wrapper.find('[data-testid="gallery-empty-sync"]').exists()).toBe(
      false,
    );
  });

  it("empty sync action triggers scanFolder", async () => {
    mockScreenshots.mockResolvedValue([]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find('[data-testid="gallery-empty-sync"]').trigger("click");
    await flushPromises();

    expect(mockScanScreenshotDir).toHaveBeenCalledWith("C:/Pictures/VRChat");
  });

  it("loads all screenshots on mount via App.screenshots", async () => {
    mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(mockIsGalleryScanning).toHaveBeenCalled();
    expect(mockScreenshots).toHaveBeenCalledWith("");
    expect(mockSearchScreenshots).not.toHaveBeenCalled();
  });

  it("shows scan progress on mount when IsGalleryScanning is true", async () => {
    mockIsGalleryScanning.mockResolvedValue(true);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(wrapper.find('[data-testid="gallery-scan-progress"]').exists()).toBe(
      true,
    );
  });

  it("gallery:scan-done triggers list reload", async () => {
    mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();
    wailsEventListeners["gallery:scan-done"]?.({ count: 2 });
    await flushPromises();
    expect(mockScreenshots).toHaveBeenCalledWith("");
  });

  it("debounces reload when gallery:screenshots-changed fires", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    wailsEventListeners["gallery:screenshots-changed"]?.();
    expect(mockScreenshots).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();
    expect(mockScreenshots).toHaveBeenCalledWith("");

    mockScreenshots.mockClear();
    wailsEventListeners["gallery:screenshots-changed"]?.();
    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();
    expect(mockScreenshots).toHaveBeenCalledTimes(1);
  });

  it("debounced reload from gallery:screenshots-changed respects active world filter", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    // ElInput は data-testid を inner input に転送するため直接セレクタで取得
    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("wrld_filtered");
    await filterInput.trigger("keyup.enter");
    await flushPromises();
    mockScreenshots.mockClear();
    mockSearchScreenshots.mockClear();

    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();

    expect(mockSearchScreenshots).toHaveBeenCalledWith({
      worldId: "wrld_filtered",
    });
    expect(mockScreenshots).not.toHaveBeenCalled();
  });

  it("clears pending gallery:screenshots-changed debounce on unmount", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    wailsEventListeners["gallery:screenshots-changed"]?.();
    wrapper.unmount();
    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();

    expect(mockScreenshots).not.toHaveBeenCalled();
  });

  it("keeps the gallery grid mounted during background refresh", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(wrapper.find("[data-testid='gallery-grid-scroll']").exists()).toBe(
      true,
    );

    // バックグラウンド更新が保留中でも loading でグリッドを差し替えず維持する（#27）
    mockScreenshots.mockReturnValue(new Promise<ScreenshotDTO[]>(() => {}));
    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();

    expect(wrapper.find(".loading").exists()).toBe(false);
    expect(wrapper.find("[data-testid='gallery-grid-scroll']").exists()).toBe(
      true,
    );
    vi.useRealTimers();
  });

  it("discards a stale background gallery load after a foreground load", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    // バックグラウンド更新を保留にし、その後にフィルタ入力（新世代）を完了させる
    let resolveBg!: (v: ScreenshotDTO[]) => void;
    mockScreenshots.mockReturnValue(
      new Promise<ScreenshotDTO[]>((res) => {
        resolveBg = res;
      }),
    );
    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(debounceMs);

    const newerShot: ScreenshotDTO = {
      ...sampleShot,
      id: "s2",
      filePath: "C:/VRChat/2024/new.png",
    };
    mockSearchScreenshots.mockResolvedValue([newerShot]);
    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("wrld_new");
    await filterInput.trigger("keyup.enter");
    await flushPromises();

    // 古いバックグラウンド応答が後から届いても上書きしない
    resolveBg([sampleShot]);
    await flushPromises();

    expect(wrapper.find('img[alt="new.png"]').exists()).toBe(true);
    expect(wrapper.find('img[alt="shot.png"]').exists()).toBe(false);
    vi.useRealTimers();
  });

  it("keeps the existing grid when a background refresh fails", async () => {
    vi.useFakeTimers();
    const debounceMs = 400;
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(wrapper.find("[data-testid='gallery-grid-scroll']").exists()).toBe(
      true,
    );

    mockScreenshots.mockRejectedValue(new Error("boom"));
    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(debounceMs);
    await flushPromises();

    // バックグラウンド更新の失敗ではグリッドを維持し、エラーのみ表示する（#27）
    expect(wrapper.find("[data-testid='gallery-grid-scroll']").exists()).toBe(
      true,
    );
    expect(wrapper.find(".el-alert").exists()).toBe(true);
    vi.useRealTimers();
  });

  it("fetches thumbnail data URLs via App.screenshotThumbnailDataURL", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    expect(mockScreenshotThumbnailDataURL).toHaveBeenCalledWith(sampleShot.id);
    const img = wrapper.find(".thumbnail");
    expect(img.attributes("src") ?? "").toContain("data:image/jpeg;base64,");
  });

  it("renders virtualized grid scroll container when list is non-empty", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();
    expect(wrapper.find("[data-testid='gallery-grid-scroll']").exists()).toBe(
      true,
    );
  });

  it("searches when World ID filter is submitted with Enter", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    // ElInput は data-testid を inner input に転送するため直接セレクタで取得
    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("wrld_test");
    await filterInput.trigger("keyup.enter");
    await flushPromises();

    expect(mockSearchScreenshots).toHaveBeenCalledWith({
      worldId: "wrld_test",
    });
  });

  it("searches by world name when input does not start with wrld_", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockSearchScreenshots.mockClear();

    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("Test World");
    await filterInput.trigger("keyup.enter");
    await flushPromises();

    expect(mockSearchScreenshots).toHaveBeenCalledWith({
      worldName: "Test World",
    });
  });

  it("debounces date range filter and calls searchScreenshots", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockSearchScreenshots.mockClear();

    const datePicker = wrapper.findComponent(ElDatePicker);
    await datePicker.setValue(["2025-06-01", "2025-06-02"]);
    await vi.advanceTimersByTimeAsync(450);
    await flushPromises();

    expect(mockSearchScreenshots).toHaveBeenCalledWith({
      dateFrom: "2025-06-01",
      dateTo: "2025-06-02",
    });
  });

  it("keeps date group headers when date range filter is active", async () => {
    vi.useFakeTimers();
    mockSearchScreenshots.mockResolvedValue([
      {
        ...sampleShot,
        id: "ss-a",
        takenAt: "2025-06-01T12:00:00Z",
      },
      {
        ...sampleShot,
        id: "ss-b",
        takenAt: "2025-06-02T18:30:00Z",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockSearchScreenshots.mockClear();

    const datePicker = wrapper.findComponent(ElDatePicker);
    await datePicker.setValue(["2025-06-01", "2025-06-02"]);
    await vi.advanceTimersByTimeAsync(450);
    await flushPromises();
    await flushPromises();

    expect(
      wrapper.findAll("[data-testid='gallery-group-header']").length,
    ).toBeGreaterThan(0);
  });

  it("debounces realtime filter and calls searchScreenshots", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();
    mockSearchScreenshots.mockClear();

    // ElInput は data-testid を inner input に転送するため直接セレクタで取得
    const filterInput = wrapper.find("[data-testid='gallery-world-filter']");
    await filterInput.setValue("wrld_slow");
    await wrapper.vm.$nextTick();

    expect(mockSearchScreenshots).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(450);
    await flushPromises();

    expect(mockSearchScreenshots).toHaveBeenCalledWith({
      worldId: "wrld_slow",
    });
  });

  it("disables Scan Folder while getVRChatConfig is pending", async () => {
    let resolveConfig!: (value: VRChatConfigDTO) => void;
    mockGetVRChatConfig.mockImplementation(
      () =>
        new Promise<VRChatConfigDTO>((resolve) => {
          resolveConfig = resolve;
        }),
    );
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    void wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await wrapper.vm.$nextTick();

    const btn = wrapper.find("[data-testid='gallery-scan-folder']");
    expect(btn.attributes("disabled")).toBeDefined();

    resolveConfig({ ...defaultConfig });
    await flushPromises();
    expect(mockScanScreenshotDir).toHaveBeenCalledWith("C:/Pictures/VRChat");
  });

  it("Scan Folder loads config, scans directory, then refreshes list", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    expect(mockGetVRChatConfig).toHaveBeenCalled();
    expect(mockScanScreenshotDir).toHaveBeenCalledWith("C:/Pictures/VRChat");
    expect(mockScreenshots.mock.calls.length).toBeGreaterThanOrEqual(1);
  });

  it("shows determinate progress and current file when gallery:scan-progress fires during scan", async () => {
    let resolveScan!: (n: number) => void;
    mockScanScreenshotDir.mockImplementation(
      () =>
        new Promise<number>((resolve) => {
          resolveScan = (n: number) => {
            queueMicrotask(() => {
              wailsEventListeners["gallery:scan-done"]?.({ count: n });
            });
            resolve(n);
          };
        }),
    );

    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(wailsEventListeners["gallery:scan-progress"]).toBeDefined();

    void wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    const panel = wrapper.find('[data-testid="gallery-scan-progress"]');
    expect(panel.exists()).toBe(true);

    wailsEventListeners["gallery:scan-progress"]?.({
      phase: "importing",
      current: 1,
      total: 2,
      item: "VRChat_foo.png",
    });
    await wrapper.vm.$nextTick();

    expect(panel.text()).toContain("VRChat_foo.png");
    expect(panel.text()).toContain("1 / 2");
    // el-progress を使用しているため native <progress> ではなく el-progress の存在を確認
    expect(panel.find(".el-progress").exists()).toBe(true);

    resolveScan(1);
    await flushPromises();
  });

  it("indeterminate scan progress el-progress does not use invalid status striped", async () => {
    let resolveScan!: (n: number) => void;
    mockScanScreenshotDir.mockImplementation(
      () =>
        new Promise<number>((resolve) => {
          resolveScan = (n: number) => {
            queueMicrotask(() => {
              wailsEventListeners["gallery:scan-done"]?.({ count: n });
            });
            resolve(n);
          };
        }),
    );

    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    void wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    const panel = wrapper.find('[data-testid="gallery-scan-progress"]');
    expect(panel.exists()).toBe(true);

    wailsEventListeners["gallery:scan-progress"]?.({
      phase: "listing",
      current: 3,
      total: 0,
    });
    await wrapper.vm.$nextTick();

    const progress = panel.findComponent(ElProgress);
    expect(progress.exists()).toBe(true);
    expect(progress.props("status")).not.toBe("striped");
    expect(progress.props("striped")).toBe(true);

    resolveScan(0);
    await flushPromises();
  });

  it("uses default Pictures/VRChat when picture output folder is empty", async () => {
    mockGetVRChatConfig.mockResolvedValue({
      ...defaultConfig,
      pictureOutputFolder: "",
    });
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    expect(mockDefaultVRChatPictureFolder).toHaveBeenCalled();
    expect(mockScanScreenshotDir).toHaveBeenCalledWith(
      "C:/Temp/Pictures/VRChat",
    );
    expect(mockScreenshots.mock.calls.length).toBeGreaterThanOrEqual(1);
  });

  it("shows scan error when scanScreenshotDir rejects", async () => {
    mockScanScreenshotDir.mockRejectedValue(new Error("directory scan failed"));
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    await wrapper.vm.$nextTick();

    expect(mockScreenshots).not.toHaveBeenCalled();
    // el-alert でスキャンエラーを表示（role="alert" 要素で確認）
    const alert = wrapper.find('[role="alert"]');
    expect(alert.exists()).toBe(true);
    expect(alert.text()).toContain("directory scan failed");
    // 初期ロード済みのギャラリーはエラー後も表示されたまま
    expect(wrapper.find('[data-testid="gallery-grid-scroll"]').exists()).toBe(
      true,
    );
  });

  it("falls back to default folder when getVRChatConfig rejects", async () => {
    mockGetVRChatConfig.mockRejectedValue(new Error("config read failed"));
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    expect(mockDefaultVRChatPictureFolder).toHaveBeenCalled();
    expect(mockScanScreenshotDir).toHaveBeenCalledWith(
      "C:/Temp/Pictures/VRChat",
    );
    expect(mockScreenshots.mock.calls.length).toBeGreaterThanOrEqual(1);
  });

  it("falls back to default folder when config.json is missing (Go error shape)", async () => {
    mockGetVRChatConfig.mockRejectedValue(
      new Error("config.json does not exist: no such file"),
    );
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    mockScreenshots.mockClear();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    expect(mockDefaultVRChatPictureFolder).toHaveBeenCalled();
    expect(mockScanScreenshotDir).toHaveBeenCalledWith(
      "C:/Temp/Pictures/VRChat",
    );
    expect(mockScreenshots.mock.calls.length).toBeGreaterThanOrEqual(1);
  });

  it("shows scan error when default folder path cannot be resolved", async () => {
    mockGetVRChatConfig.mockResolvedValue({
      ...defaultConfig,
      pictureOutputFolder: "",
    });
    mockDefaultVRChatPictureFolder.mockResolvedValue("  ");
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find("[data-testid='gallery-scan-folder']").trigger("click");
    await flushPromises();

    expect(mockScanScreenshotDir).not.toHaveBeenCalled();
    expect(wrapper.text()).toMatch(/ピクチャ|マイ ピクチャ|解決できません/);
  });

  it("shows file basename in detail when an item is selected", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    expect(wrapper.text()).toContain("shot.png");
    expect(wrapper.text()).toContain("ファイルサイズ");
    expect(wrapper.text()).toMatch(/12(\.0)? KB/);
  });

  it("disables world join when the selected screenshot has a blank world id", async () => {
    mockScreenshots.mockResolvedValue([{ ...sampleShot, worldId: "   " }]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    const joinButton = wrapper.find(".detail-panel-action-btn--last");
    expect((joinButton.element as HTMLButtonElement).disabled).toBe(true);
    expect(joinButton.attributes("title")).toBe("World IDがありません");

    await joinButton.trigger("click");
    await flushPromises();
    expect(mockJoinWorldFromScreenshot).not.toHaveBeenCalled();
  });

  it("joins the selected world when the world id is present", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    const joinButton = wrapper.find(".detail-panel-action-btn--last");
    expect((joinButton.element as HTMLButtonElement).disabled).toBe(false);
    expect(joinButton.attributes("title")).toBe("このワールドへJoin");

    await joinButton.trigger("click");
    await flushPromises();
    expect(mockJoinWorldFromScreenshot).toHaveBeenCalledWith(sampleShot.id);
  });

  it("shows enrichment participants as a linked list in detail", async () => {
    mockScreenshots.mockResolvedValue([
      {
        ...sampleShot,
        enrichmentParticipants: [
          { displayName: "Alice" },
          { displayName: "Bob", vrcUserId: "usr_test_bob" },
        ],
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    expect(
      wrapper.find('[data-testid="gallery-detail-participants"]').exists(),
    ).toBe(true);
    expect(wrapper.text()).toContain("Alice");
    expect(wrapper.text()).toContain("Bob");
    expect(wrapper.text()).not.toContain("usr_test_bob");

    const link = wrapper.find('[data-testid="gallery-participant-link-1"]');
    expect(link.exists()).toBe(true);
    await link.trigger("click");
    expect(mockNavigateToUserProfile).toHaveBeenCalledWith(
      expect.anything(),
      "usr_test_bob",
      "Bob",
    );
  });

  it("shows detail preview image data URL when an item is selected", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    const img = wrapper.find('[data-testid="gallery-detail-preview"]');
    expect(img.exists()).toBe(true);
    expect(img.attributes("src") ?? "").toContain("data:image/jpeg;base64,");
  });

  it("opens screenshot file via App when path button is clicked", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    await wrapper
      .find('[data-testid="gallery-detail-open-file"]')
      .trigger("click");
    await flushPromises();

    expect(mockOpenScreenshotExternally).toHaveBeenCalledWith(sampleShot.id);
  });

  it("reveals folder via App when folder button is clicked", async () => {
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await wrapper.vm.$nextTick();

    await wrapper
      .find('[data-testid="gallery-detail-open-folder"]')
      .trigger("click");
    await flushPromises();

    expect(mockRevealScreenshotInFileManager).toHaveBeenCalledWith(
      sampleShot.id,
    );
  });

  it("renders flat date group headers for multiple screenshots", async () => {
    const june15: ScreenshotDTO = {
      ...sampleShot,
      id: "s-a",
      filePath: "C:/a.png",
      takenAt: "2024-06-15T10:00:00Z",
    };
    const june1: ScreenshotDTO = {
      ...sampleShot,
      id: "s-b",
      filePath: "C:/b.png",
      takenAt: "2024-06-01T10:00:00Z",
    };
    mockScreenshots.mockResolvedValue([june15, june1]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    const txt = wrapper.text();
    expect(txt).toContain("2024年");
    expect(txt).toContain("6月15日");
    expect(txt).toContain("6月1日");
    expect(
      wrapper.findAll("[data-testid='gallery-group-header']").length,
    ).toBeGreaterThan(0);
    const grid = wrapper.find("[data-testid='gallery-grid-scroll']");
    Object.defineProperty(grid.element, "clientHeight", {
      value: 600,
      configurable: true,
    });
    Object.defineProperty(grid.element, "scrollTop", {
      value: 0,
      writable: true,
      configurable: true,
    });
    await grid.trigger("scroll");
    await wrapper.vm.$nextTick();
    // Sticky overlay stays mounted (v-show) but hidden while the in-list header is visible.
    expect(
      wrapper.find("[data-testid='gallery-sticky-header']").isVisible(),
    ).toBe(false);
  });

  it("debounced scroll schedules thumbnail cache prune", async () => {
    vi.useFakeTimers();
    const pruneSpy = vi.spyOn(galleryThumbnailCache, "pruneThumbnailUrlMap");
    try {
      const wrapper = mount(GalleryView, { attachTo: host });
      await flushPromises();
      await flushPromises();

      await wrapper
        .find("[data-testid='gallery-grid-scroll']")
        .trigger("scroll");
      const callsAfterScroll = pruneSpy.mock.calls.length;
      await vi.advanceTimersByTimeAsync(150);
      expect(pruneSpy.mock.calls.length).toBeGreaterThan(callsAfterScroll);
    } finally {
      pruneSpy.mockRestore();
      vi.useRealTimers();
    }
  });

  it("shows over-8K toast and does not open export dialog", async () => {
    mockGetScreenshotImageDimensions.mockResolvedValue({
      width: 8000,
      height: 8000,
    });
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await flushPromises();

    await wrapper.find(".grid-item").trigger("click");
    await flushPromises();

    const exportBtn = wrapper.find("[data-testid='gallery-detail-export']");
    await exportBtn.trigger("click");
    await flushPromises();

    expect(mockGetScreenshotImageDimensions).toHaveBeenCalled();
    expect(mockShowToastError).toHaveBeenCalled();
    expect(wrapper.find("[data-testid='gallery-export-dialog']").exists()).toBe(
      false,
    );
  });

  it("shows nearby and animation actions after selecting shots", async () => {
    mockScreenshots.mockResolvedValue([
      sampleShot,
      {
        ...sampleShot,
        id: "s2",
        filePath: "C:/VRChat/2024/shot2.png",
        takenAt: "2024-01-15T12:03:00Z",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-toolbar"]').exists(),
    ).toBe(true);
    expect(
      wrapper
        .find('[data-testid="gallery-create-animation"]')
        .attributes("disabled"),
    ).toBeDefined();
    await wrapper
      .find('[data-testid="gallery-select-nearby"]')
      .trigger("click");
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-count"]').text(),
    ).toContain("2");
    expect(
      wrapper
        .find('[data-testid="gallery-create-animation"]')
        .attributes("disabled"),
    ).toBeUndefined();
    expect(wrapper.find(".grid-item.checked").exists()).toBe(true);
    expect(
      wrapper
        .find('[data-testid="gallery-nearby-window"]')
        .find("[aria-label]")
        .attributes("aria-label"),
    ).toBeTruthy();
  });

  it("clears the multi-selection from the toolbar", async () => {
    mockScreenshots.mockResolvedValue([
      sampleShot,
      {
        ...sampleShot,
        id: "s2",
        filePath: "C:/VRChat/2024/shot2.png",
        takenAt: "2024-01-15T12:03:00Z",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await wrapper.find('[data-testid="gallery-select-s2"]').setValue(true);
    await flushPromises();
    await wrapper
      .find('[data-testid="gallery-clear-selection"]')
      .trigger("click");
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-toolbar"]').exists(),
    ).toBe(false);
    expect(wrapper.find(".grid-item.checked").exists()).toBe(false);
  });

  it("does not select more than 30 shots for animation", async () => {
    mockScreenshots.mockResolvedValue(
      Array.from({ length: 31 }, (_, i) => ({
        ...sampleShot,
        id: `s${i + 1}`,
        filePath: `C:/VRChat/2024/shot${i + 1}.png`,
        takenAt: `2024-01-15T12:${String(i).padStart(2, "0")}:00Z`,
      })),
    );
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    for (let i = 1; i <= 30; i++) {
      await wrapper.find(`[data-testid="gallery-select-s${i}"]`).setValue(true);
    }
    await flushPromises();
    const extra = wrapper.find('[data-testid="gallery-select-s31"]');
    await extra.setValue(true);
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-count"]').text(),
    ).toContain("30");
    expect(mockShowToastWarning).toHaveBeenCalled();
    expect((extra.element as HTMLInputElement).checked).toBe(false);
  });

  it("hides export for a selected GIF", async () => {
    mockScreenshots.mockResolvedValue([
      {
        ...sampleShot,
        id: "gif1",
        filePath: "C:/VRChat/2024/anim.gif",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find(".grid-item").trigger("click");
    await flushPromises();
    expect(wrapper.find("[data-testid='gallery-detail-export']").exists()).toBe(
      false,
    );
  });

  it("does not add gif files when selecting nearby shots", async () => {
    mockScreenshots.mockResolvedValue([
      sampleShot,
      {
        ...sampleShot,
        id: "gif1",
        filePath: "C:/VRChat/2024/anim.gif",
        takenAt: "2024-01-15T12:01:00Z",
      },
      {
        ...sampleShot,
        id: "s2",
        filePath: "C:/VRChat/2024/shot2.png",
        takenAt: "2024-01-15T12:03:00Z",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await wrapper
      .find('[data-testid="gallery-select-nearby"]')
      .trigger("click");
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-count"]').text(),
    ).toContain("2");
    expect(
      (
        wrapper.find('[data-testid="gallery-select-gif1"]')
          .element as HTMLInputElement
      ).checked,
    ).toBe(false);
  });

  it("does not allow selecting a GIF for animation", async () => {
    mockScreenshots.mockResolvedValue([
      sampleShot,
      {
        ...sampleShot,
        id: "gif1",
        filePath: "C:/VRChat/2024/anim.gif",
        takenAt: "2024-01-15T12:01:00Z",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    const gifCheck = wrapper.find('[data-testid="gallery-select-gif1"]');
    expect((gifCheck.element as HTMLInputElement).disabled).toBe(true);
    await gifCheck.setValue(true);
    await flushPromises();
    expect(
      wrapper.find('[data-testid="gallery-select-toolbar"]').exists(),
    ).toBe(false);
  });

  it("shows a GIF badge and plays animation in the detail preview", async () => {
    mockScreenshots.mockResolvedValue([
      {
        ...sampleShot,
        id: "gif1",
        filePath: "C:/VRChat/2024/anim.gif",
      },
    ]);
    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    expect(wrapper.find('[data-testid="gallery-gif-badge"]').exists()).toBe(
      true,
    );
    await wrapper.find(".grid-item").trigger("click");
    await flushPromises();
    expect(mockScreenshotPlaybackDataURL).toHaveBeenCalledWith("gif1");
    const img = wrapper.find('[data-testid="gallery-detail-preview"]');
    expect(img.attributes("src")).toContain("data:image/gif");
  });

  it("selects the saved gif in the detail panel", async () => {
    const shot2: ScreenshotDTO = {
      ...sampleShot,
      id: "s2",
      filePath: "C:/VRChat/2024/shot2.png",
      takenAt: "2024-01-15T12:03:00Z",
    };
    const gifShot: ScreenshotDTO = {
      ...sampleShot,
      id: "gif-saved",
      filePath: "C:/VRChat/vrctweaker-exports/animation.gif",
      takenAt: "2024-01-15T12:10:00Z",
    };
    mockScreenshots
      .mockResolvedValueOnce([sampleShot, shot2])
      .mockResolvedValue([sampleShot, shot2, gifShot]);
    vi.mocked(App.estimateGalleryAnimation).mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
    } as Awaited<ReturnType<typeof App.estimateGalleryAnimation>>);
    vi.mocked(App.createGalleryAnimation).mockResolvedValue({
      outputPath: gifShot.filePath,
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
      screenshot: gifShot,
    } as Awaited<ReturnType<typeof App.createGalleryAnimation>>);
    mockScreenshotPlaybackDataURL.mockResolvedValue(
      "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
    );

    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await wrapper.find('[data-testid="gallery-select-s2"]').setValue(true);
    await flushPromises();
    await wrapper
      .find('[data-testid="gallery-create-animation"]')
      .trigger("click");
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement | null;
    expect(save).toBeTruthy();
    save?.click();
    await flushPromises();
    expect(mockScreenshotPlaybackDataURL).toHaveBeenCalledWith("gif-saved");
    expect(
      wrapper.find('[data-testid="gallery-detail-preview"]').exists(),
    ).toBe(true);
  });

  it("keeps the saved gif selected when a newer gallery reload wins", async () => {
    vi.useFakeTimers();
    const shot2: ScreenshotDTO = {
      ...sampleShot,
      id: "s2",
      filePath: "C:/VRChat/2024/shot2.png",
      takenAt: "2024-01-15T12:03:00Z",
    };
    const gifShot: ScreenshotDTO = {
      ...sampleShot,
      id: "gif-saved",
      filePath: "C:/VRChat/vrctweaker-exports/animation.gif",
      takenAt: "2024-01-15T12:10:00Z",
    };
    let resolveStaleReload: ((value: ScreenshotDTO[]) => void) | undefined;
    let resolveFreshReload: ((value: ScreenshotDTO[]) => void) | undefined;
    mockScreenshots
      .mockResolvedValueOnce([sampleShot, shot2])
      .mockImplementationOnce(
        () =>
          new Promise<ScreenshotDTO[]>((resolve) => {
            resolveStaleReload = resolve;
          }),
      )
      .mockImplementationOnce(
        () =>
          new Promise<ScreenshotDTO[]>((resolve) => {
            resolveFreshReload = resolve;
          }),
      );
    vi.mocked(App.estimateGalleryAnimation).mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
    } as Awaited<ReturnType<typeof App.estimateGalleryAnimation>>);
    vi.mocked(App.createGalleryAnimation).mockResolvedValue({
      outputPath: gifShot.filePath,
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
      screenshot: gifShot,
    } as Awaited<ReturnType<typeof App.createGalleryAnimation>>);
    mockScreenshotPlaybackDataURL.mockResolvedValue(
      "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
    );

    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await wrapper.find('[data-testid="gallery-select-s2"]').setValue(true);
    await flushPromises();
    await wrapper
      .find('[data-testid="gallery-create-animation"]')
      .trigger("click");
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement | null;
    save?.click();
    await flushPromises();
    wailsEventListeners["gallery:screenshots-changed"]?.();
    await vi.advanceTimersByTimeAsync(400);
    await flushPromises();
    resolveStaleReload?.([sampleShot, shot2]);
    await flushPromises();
    resolveFreshReload?.([sampleShot, shot2, gifShot]);
    await flushPromises();
    expect(mockScreenshotPlaybackDataURL).toHaveBeenCalledWith("gif-saved");
    expect(
      wrapper.find('[data-testid="gallery-detail-preview"]').exists(),
    ).toBe(true);
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("cancels the watcher reload scheduled before the saved gif is selected", async () => {
    vi.useFakeTimers();
    const shot2: ScreenshotDTO = {
      ...sampleShot,
      id: "s2",
      filePath: "C:/VRChat/2024/shot2.png",
      takenAt: "2024-01-15T12:03:00Z",
    };
    const gifShot: ScreenshotDTO = {
      ...sampleShot,
      id: "gif-saved",
      filePath: "C:/VRChat/vrctweaker-exports/animation.gif",
      takenAt: "2024-01-15T12:10:00Z",
    };
    let resolveCreate:
      | ((
          value: Awaited<ReturnType<typeof App.createGalleryAnimation>>,
        ) => void)
      | undefined;
    mockScreenshots
      .mockResolvedValueOnce([sampleShot, shot2])
      .mockResolvedValue([sampleShot, shot2, gifShot]);
    vi.mocked(App.estimateGalleryAnimation).mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
    } as Awaited<ReturnType<typeof App.estimateGalleryAnimation>>);
    vi.mocked(App.createGalleryAnimation).mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveCreate = resolve;
        }),
    );
    mockScreenshotPlaybackDataURL.mockResolvedValue(
      "data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7",
    );

    const wrapper = mount(GalleryView, { attachTo: host });
    await flushPromises();
    await wrapper.find('[data-testid="gallery-select-s1"]').setValue(true);
    await wrapper.find('[data-testid="gallery-select-s2"]').setValue(true);
    await flushPromises();
    await wrapper
      .find('[data-testid="gallery-create-animation"]')
      .trigger("click");
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement | null;
    save?.click();
    await flushPromises();
    wailsEventListeners["gallery:screenshots-changed"]?.();
    resolveCreate?.({
      outputPath: gifShot.filePath,
      width: 720,
      height: 405,
      byteSize: 900_000,
      frameCount: 2,
      exceedsXLimit: false,
      screenshot: gifShot,
    } as Awaited<ReturnType<typeof App.createGalleryAnimation>>);
    await flushPromises();
    const callsAfterSave = mockScreenshots.mock.calls.length;
    await vi.advanceTimersByTimeAsync(400);
    await flushPromises();
    expect(mockScreenshots.mock.calls.length).toBe(callsAfterSave);
    expect(mockScreenshotPlaybackDataURL).toHaveBeenCalledWith("gif-saved");
    wrapper.unmount();
    vi.useRealTimers();
  });
});
