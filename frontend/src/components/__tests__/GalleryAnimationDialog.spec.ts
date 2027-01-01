import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import GalleryAnimationDialog from "../GalleryAnimationDialog.vue";
import type { ScreenshotDTO } from "../../wails/app";
import ja from "../../i18n/locales/ja.json";

const {
  mockEstimate,
  mockCreate,
  mockCancelEstimate,
  mockPreview,
  mockThumb,
  mockToastSuccess,
  mockToastError,
} = vi.hoisted(() => ({
  mockEstimate: vi.fn(),
  mockCreate: vi.fn(),
  mockCancelEstimate: vi.fn(),
  mockPreview: vi.fn(),
  mockThumb: vi.fn(),
  mockToastSuccess: vi.fn(),
  mockToastError: vi.fn(),
}));

vi.mock("../../utils/showToast", () => ({
  showToast: {
    success: mockToastSuccess,
    error: mockToastError,
    warning: vi.fn(),
    info: vi.fn(),
  },
}));

vi.mock("../../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      estimateGalleryAnimation: mockEstimate,
      createGalleryAnimation: mockCreate,
      cancelGalleryAnimationEstimate: mockCancelEstimate,
      screenshotExportPreviewDataURL: mockPreview,
      screenshotThumbnailDataURL: mockThumb,
    },
  };
});

const i18n = createI18n({
  legacy: false,
  locale: "ja",
  messages: { ja },
});

const frames: ScreenshotDTO[] = [
  {
    id: "a",
    filePath: "C:/VRChat/a.png",
    worldId: "",
    worldName: "",
    takenAt: "2024-01-15T12:00:02Z",
  },
  {
    id: "b",
    filePath: "C:/VRChat/b.png",
    worldId: "",
    worldName: "",
    takenAt: "2024-01-15T12:00:00Z",
  },
  {
    id: "c",
    filePath: "C:/VRChat/c.png",
    worldId: "",
    worldName: "",
    takenAt: "2024-01-15T12:00:04Z",
  },
];

function loopSwitchOff(): void {
  const loopSwitch = document.querySelector(
    '[data-testid="gallery-animation-loop"]',
  ) as HTMLElement | null;
  loopSwitch?.click();
}

async function changeIntervalTo01(): Promise<void> {
  const select = document.querySelector(
    '[data-testid="gallery-animation-interval"]',
  ) as HTMLElement | null;
  select?.click();
  await flushPromises();
  const option = [
    ...document.querySelectorAll(".el-select-dropdown__item"),
  ].find((el) => el.textContent?.includes("0.1")) as HTMLElement | undefined;
  option?.click();
  await flushPromises();
}

describe("GalleryAnimationDialog", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockPreview.mockResolvedValue("data:image/jpeg;base64,xx");
    mockThumb.mockResolvedValue("data:image/jpeg;base64,yy");
    mockCancelEstimate.mockResolvedValue(undefined);
    mockEstimate.mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 1_000_000,
      frameCount: 3,
      exceedsXLimit: false,
    });
    mockCreate.mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 1_000_000,
      frameCount: 3,
      exceedsXLimit: false,
      screenshot: { id: "gif", filePath: "C:/VRChat/anim.gif" },
    });
  });

  afterEach(() => {
    document.body.innerHTML = "";
  });

  it("shows preview, estimate, and X guideline", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-dialog"]'),
    ).toBeTruthy();
    expect(mockEstimate).toHaveBeenCalled();
    expect(
      document.querySelector('[data-testid="gallery-animation-estimate"]')
        ?.textContent,
    ).toContain("X投稿目安:15MB以下");
    expect(
      document.querySelector('[data-testid="gallery-animation-estimate"]')
        ?.textContent,
    ).toContain("977KB");
    wrapper.unmount();
  });

  it("formats sizes under 1KB as bytes", async () => {
    mockEstimate.mockResolvedValue({
      width: 720,
      height: 405,
      byteSize: 512,
      frameCount: 3,
      exceedsXLimit: false,
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-estimate"]')
        ?.textContent,
    ).toContain("512B");
    wrapper.unmount();
  });

  it("restarts from the first frame after a non-looping playback ends", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const loopSwitch = document.querySelector(
      '[data-testid="gallery-animation-loop"]',
    ) as HTMLElement | null;
    loopSwitch?.click();
    await flushPromises();
    await vi.advanceTimersByTimeAsync(200 * 4);
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("3 / 3");
    const play = document.querySelector(
      '[data-testid="gallery-animation-play"]',
    ) as HTMLButtonElement | null;
    play?.click();
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("1 / 3");
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("jumps preview when a strip frame is clicked", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const third = document.querySelector(
      '[data-testid="gallery-animation-frame-c"]',
    ) as HTMLElement | null;
    third?.click();
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("3 / 3");
    wrapper.unmount();
  });

  it("debounces estimate requests after option changes", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const callsAfterOpen = mockEstimate.mock.calls.length;
    await changeIntervalTo01();
    expect(mockEstimate.mock.calls.length).toBe(callsAfterOpen);
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    expect(mockEstimate.mock.calls.length).toBeGreaterThan(callsAfterOpen);
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("does not drop below two frames", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames.slice(0, 2) },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const remove = document.querySelector(
      '[data-testid="gallery-animation-remove-b"]',
    ) as HTMLButtonElement | null;
    expect(remove?.disabled).toBe(true);
    wrapper.unmount();
  });

  it("saves to gallery and emits saved", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement;
    save.click();
    await flushPromises();
    expect(mockCreate).toHaveBeenCalled();
    expect(mockToastSuccess).toHaveBeenCalled();
    expect(wrapper.emitted("saved")).toBeTruthy();
    wrapper.unmount();
  });

  it("does not estimate after the dialog closes during debounce", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const callsAfterOpen = mockEstimate.mock.calls.length;
    await changeIntervalTo01();
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    expect(mockEstimate.mock.calls.length).toBe(callsAfterOpen);
    expect(mockCancelEstimate).toHaveBeenCalled();
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("loads strip thumbnails in parallel", async () => {
    let resolveFirst: ((value: string) => void) | undefined;
    mockPreview.mockImplementation((id: string) => {
      if (id === "b") {
        return new Promise<string>((resolve) => {
          resolveFirst = resolve;
        });
      }
      return Promise.resolve("data:image/jpeg;base64,xx");
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(mockPreview).toHaveBeenCalledWith("b", 480);
    expect(mockPreview).toHaveBeenCalledWith("a", 480);
    expect(mockPreview).toHaveBeenCalledWith("c", 480);
    resolveFirst?.("data:image/jpeg;base64,bb");
    await flushPromises();
    wrapper.unmount();
  });

  it("continues loading remaining thumbs when preview and fallback both fail", async () => {
    mockPreview.mockRejectedValue(new Error("preview failed"));
    mockThumb.mockImplementation((id: string) => {
      if (id === "b") return Promise.reject(new Error("thumb failed"));
      return Promise.resolve("data:image/jpeg;base64,yy");
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(mockThumb).toHaveBeenCalledWith("b");
    expect(mockThumb).toHaveBeenCalledWith("a");
    expect(mockThumb).toHaveBeenCalledWith("c");
    wrapper.unmount();
  });

  it("does not reorder frames after a cancelled drag", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const first = document.querySelector(
      '[data-testid="gallery-animation-frame-b"]',
    ) as HTMLElement | null;
    const third = document.querySelector(
      '[data-testid="gallery-animation-frame-c"]',
    ) as HTMLElement | null;
    first?.dispatchEvent(new Event("dragstart", { bubbles: true }));
    first?.dispatchEvent(new Event("dragend", { bubbles: true }));
    third?.dispatchEvent(new Event("drop", { bubbles: true }));
    await flushPromises();
    const ids = [
      ...document.querySelectorAll(".gallery-animation-strip-item"),
    ].map((el) => el.getAttribute("data-testid"));
    expect(ids).toEqual([
      "gallery-animation-frame-b",
      "gallery-animation-frame-a",
      "gallery-animation-frame-c",
    ]);
    wrapper.unmount();
  });

  it("keeps the current preview when an earlier frame is removed", async () => {
    const four: ScreenshotDTO[] = [
      ...frames,
      {
        id: "d",
        filePath: "C:/VRChat/d.png",
        worldId: "",
        worldName: "",
        takenAt: "2024-01-15T12:00:06Z",
      },
    ];
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: four },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const third = document.querySelector(
      '[data-testid="gallery-animation-frame-c"]',
    ) as HTMLElement | null;
    third?.click();
    await flushPromises();
    const removeFirst = document.querySelector(
      '[data-testid="gallery-animation-remove-b"]',
    ) as HTMLButtonElement | null;
    removeFirst?.click();
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("2 / 3");
    wrapper.unmount();
  });

  it("waits for the current frame thumbnail before starting playback", async () => {
    vi.useFakeTimers();
    let resolveFirst: ((value: string) => void) | undefined;
    mockPreview.mockImplementation((id: string) => {
      if (id === "b") {
        return new Promise<string>((resolve) => {
          resolveFirst = resolve;
        });
      }
      return Promise.resolve("data:image/jpeg;base64,xx");
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    await vi.advanceTimersByTimeAsync(400);
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("1 / 3");
    resolveFirst?.("data:image/jpeg;base64,bb");
    await flushPromises();
    await vi.advanceTimersByTimeAsync(200);
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("2 / 3");
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("does not restart playback after the dialog closes", async () => {
    vi.useFakeTimers();
    const pending: Array<(value: string) => void> = [];
    mockPreview.mockImplementation(
      () =>
        new Promise<string>((resolve) => {
          pending.push(resolve);
        }),
    );
    const setIntervalSpy = vi.spyOn(globalThis, "setInterval");
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    const callsAfterClose = setIntervalSpy.mock.calls.length;
    pending.forEach((resolve) => resolve("data:image/jpeg;base64,xx"));
    await flushPromises();
    expect(setIntervalSpy.mock.calls.length).toBe(callsAfterClose);
    wrapper.unmount();
    setIntervalSpy.mockRestore();
    vi.useRealTimers();
  });

  it("reloads thumbnails after the dialog is closed and opened again", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const firstCalls = mockPreview.mock.calls.length;
    expect(firstCalls).toBeGreaterThan(0);
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    await wrapper.setProps({ modelValue: true });
    await flushPromises();
    expect(mockPreview.mock.calls.length).toBeGreaterThan(firstCalls);
    wrapper.unmount();
  });

  it("does not render an empty image src while thumbs are missing", async () => {
    mockPreview.mockImplementation(() => new Promise(() => {}));
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const imgs = [
      ...document.querySelectorAll(".gallery-animation-strip-img"),
    ] as HTMLImageElement[];
    expect(imgs.every((img) => img.getAttribute("src"))).toBe(true);
    wrapper.unmount();
  });

  it("clears a stale X-limit warning while a new estimate is pending", async () => {
    vi.useFakeTimers();
    mockEstimate.mockResolvedValue({
      width: 1080,
      height: 608,
      byteSize: 18_000_000,
      frameCount: 3,
      exceedsXLimit: true,
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeTruthy();
    await changeIntervalTo01();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeFalsy();
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("estimates once when the dialog is reopened", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    mockEstimate.mockClear();
    await wrapper.setProps({ modelValue: true });
    await flushPromises();
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    expect(mockEstimate).toHaveBeenCalledTimes(1);
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("does not re-estimate when only the loop switch changes", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const callsAfterOpen = mockEstimate.mock.calls.length;
    loopSwitchOff();
    await flushPromises();
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    expect(mockEstimate.mock.calls.length).toBe(callsAfterOpen);
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("cancels an in-flight estimate when saving starts", async () => {
    let resolveEstimate:
      | ((value: {
          width: number;
          height: number;
          byteSize: number;
          frameCount: number;
          exceedsXLimit: boolean;
        }) => void)
      | undefined;
    mockEstimate.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveEstimate = resolve;
        }),
    );
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement;
    save.click();
    await flushPromises();
    expect(mockCancelEstimate).toHaveBeenCalled();
    resolveEstimate?.({
      width: 720,
      height: 405,
      byteSize: 1_000_000,
      frameCount: 3,
      exceedsXLimit: false,
    });
    await flushPromises();
    wrapper.unmount();
  });

  it("re-estimates after a failed save", async () => {
    mockCreate.mockRejectedValueOnce(new Error("save failed"));
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const callsAfterOpen = mockEstimate.mock.calls.length;
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement;
    save.click();
    await flushPromises();
    expect(mockToastError).toHaveBeenCalled();
    expect(mockEstimate.mock.calls.length).toBeGreaterThan(callsAfterOpen);
    wrapper.unmount();
  });

  it("shows each thumbnail as soon as that frame finishes loading", async () => {
    let resolveRest: ((value: string) => void) | undefined;
    mockPreview.mockImplementation((id: string) => {
      if (id === "b") return Promise.resolve("data:image/jpeg;base64,bb");
      return new Promise<string>((resolve) => {
        resolveRest = resolve;
      });
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const first = document.querySelector(
      '[data-testid="gallery-animation-frame-b"] img',
    ) as HTMLImageElement | null;
    expect(first?.getAttribute("src")).toContain("base64,bb");
    resolveRest?.("data:image/jpeg;base64,xx");
    await flushPromises();
    wrapper.unmount();
  });

  it("keeps a clicked strip frame until the next interval", async () => {
    vi.useFakeTimers();
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    await vi.advanceTimersByTimeAsync(150);
    const third = document.querySelector(
      '[data-testid="gallery-animation-frame-c"]',
    ) as HTMLElement | null;
    third?.click();
    await flushPromises();
    await vi.advanceTimersByTimeAsync(100);
    expect(
      document.querySelector('[data-testid="gallery-animation-frame-label"]')
        ?.textContent,
    ).toContain("3 / 3");
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("reorders frames by dropping before the target frame", async () => {
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const from = document.querySelector(
      '[data-testid="gallery-animation-frame-b"]',
    ) as HTMLElement;
    const to = document.querySelector(
      '[data-testid="gallery-animation-frame-c"]',
    ) as HTMLElement;
    const transfer = {
      data: "",
      setData(_type: string, value: string) {
        this.data = value;
      },
      effectAllowed: "none",
    };
    from.dispatchEvent(
      Object.assign(new Event("dragstart", { bubbles: true }), {
        dataTransfer: transfer,
      }),
    );
    to.dispatchEvent(new Event("drop", { bubbles: true }));
    await flushPromises();
    const ids = [
      ...document.querySelectorAll("[data-testid^='gallery-animation-frame-']"),
    ]
      .map((el) => el.getAttribute("data-testid"))
      .filter((id) => id && !id.includes("label"));
    expect(ids).toEqual([
      "gallery-animation-frame-a",
      "gallery-animation-frame-b",
      "gallery-animation-frame-c",
    ]);
    expect(transfer.data).toBe("0");
    wrapper.unmount();
  });

  it("ignores a stale estimate that finishes during the debounce", async () => {
    vi.useFakeTimers();
    let resolveFirst:
      | ((value: {
          width: number;
          height: number;
          byteSize: number;
          frameCount: number;
          exceedsXLimit: boolean;
        }) => void)
      | undefined;
    mockEstimate.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          resolveFirst = resolve;
        }),
    );
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    await changeIntervalTo01();
    resolveFirst?.({
      width: 1080,
      height: 608,
      byteSize: 18_000_000,
      frameCount: 3,
      exceedsXLimit: true,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeFalsy();
    expect(mockCancelEstimate).toHaveBeenCalled();
    wrapper.unmount();
    vi.useRealTimers();
  });

  it("hides a previous over-limit warning when the dialog reopens", async () => {
    mockEstimate.mockResolvedValueOnce({
      width: 1080,
      height: 608,
      byteSize: 18_000_000,
      frameCount: 3,
      exceedsXLimit: true,
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeTruthy();
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    mockEstimate.mockImplementation(() => new Promise(() => undefined));
    await wrapper.setProps({ modelValue: true });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeFalsy();
    wrapper.unmount();
  });

  it("keeps the dialog open while a save is in progress", async () => {
    let resolveCreate:
      | ((value: {
          width: number;
          height: number;
          byteSize: number;
          frameCount: number;
          exceedsXLimit: boolean;
          screenshot: { id: string; filePath: string };
        }) => void)
      | undefined;
    mockCreate.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveCreate = resolve;
        }),
    );
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement;
    save.click();
    await flushPromises();
    const close = document.querySelector(
      ".el-dialog__headerbtn",
    ) as HTMLButtonElement | null;
    close?.click();
    await flushPromises();
    expect(wrapper.props("modelValue")).toBe(true);
    resolveCreate?.({
      width: 720,
      height: 405,
      byteSize: 1_000_000,
      frameCount: 3,
      exceedsXLimit: false,
      screenshot: { id: "gif", filePath: "C:/VRChat/anim.gif" },
    });
    await flushPromises();
    expect(wrapper.emitted("saved")).toBeTruthy();
    wrapper.unmount();
  });

  it("does not emit saved if the dialog closed before save finished", async () => {
    let resolveCreate:
      | ((value: {
          width: number;
          height: number;
          byteSize: number;
          frameCount: number;
          exceedsXLimit: boolean;
          screenshot: { id: string; filePath: string };
        }) => void)
      | undefined;
    mockCreate.mockImplementation(
      () =>
        new Promise((resolve) => {
          resolveCreate = resolve;
        }),
    );
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    const save = document.querySelector(
      '[data-testid="gallery-animation-save"]',
    ) as HTMLButtonElement;
    save.click();
    await flushPromises();
    await wrapper.setProps({ modelValue: false });
    await flushPromises();
    resolveCreate?.({
      width: 720,
      height: 405,
      byteSize: 1_000_000,
      frameCount: 3,
      exceedsXLimit: false,
      screenshot: { id: "gif", filePath: "C:/VRChat/anim.gif" },
    });
    await flushPromises();
    expect(wrapper.emitted("saved")).toBeFalsy();
    expect(mockToastSuccess).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it("warns when the estimate exceeds 15MB", async () => {
    mockEstimate.mockResolvedValue({
      width: 1080,
      height: 608,
      byteSize: 18_000_000,
      frameCount: 3,
      exceedsXLimit: true,
    });
    const wrapper = mount(GalleryAnimationDialog, {
      props: { modelValue: true, screenshots: frames },
      global: { plugins: [i18n] },
      attachTo: document.body,
    });
    await flushPromises();
    expect(
      document.querySelector('[data-testid="gallery-animation-over-limit"]'),
    ).toBeTruthy();
    wrapper.unmount();
  });
});
