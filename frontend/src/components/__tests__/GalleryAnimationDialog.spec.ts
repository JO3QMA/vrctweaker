import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import GalleryAnimationDialog from "../GalleryAnimationDialog.vue";
import type { ScreenshotDTO } from "../../wails/app";
import ja from "../../i18n/locales/ja.json";

const {
  mockEstimate,
  mockCreate,
  mockPreview,
  mockThumb,
  mockToastSuccess,
  mockToastError,
} = vi.hoisted(() => ({
  mockEstimate: vi.fn(),
  mockCreate: vi.fn(),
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

describe("GalleryAnimationDialog", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockPreview.mockResolvedValue("data:image/jpeg;base64,xx");
    mockThumb.mockResolvedValue("data:image/jpeg;base64,yy");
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
    loopSwitchOff();
    await flushPromises();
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
