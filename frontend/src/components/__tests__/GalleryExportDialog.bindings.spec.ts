import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import GalleryExportDialog from "../GalleryExportDialog.vue";
import type { ScreenshotDTO } from "../../wails/app";

const { mockShowToastSuccess, mockShowToastError } = vi.hoisted(() => ({
  mockShowToastSuccess: vi.fn(),
  mockShowToastError: vi.fn(),
}));

vi.mock("../../utils/showToast", () => ({
  showToast: {
    success: mockShowToastSuccess,
    error: mockShowToastError,
    warning: vi.fn(),
    info: vi.fn(),
  },
}));

const i18n = createI18n({
  legacy: false,
  locale: "ja",
  messages: {
    ja: {
      gallery: {
        exportDialogTitle: "書き出し",
        exportCancel: "キャンセル",
        exportSubmit: "書き出し",
        exportFailed: "書き出しに失敗しました",
        exportSuccess: "書き出しました",
        exportPreset: "プリセット",
        exportPresetX: "X向け",
        exportPresetOriginal: "元のまま",
        exportPresetCustom: "カスタム",
        exportCropRatio: "クロップ",
        exportCropOriginal: "元のまま",
        exportCropFree: "自由",
        exportLongEdgeSize: "長辺",
        exportMaxLongEdgeOriginal: "元のまま",
        exportFormat: "形式",
        exportQualityLabel: "画質",
        exportQualityAutoValue: "自動（{quality}）",
        exportResult: "結果",
        exportPreviewAlt: "プレビュー",
        exportPreviewMoveHint: "ヒント",
        exportOpenFolder: "フォルダを開く",
      },
      common: { browse: "参照", loading: "読み込み中…" },
    },
  },
});

const sampleShot: ScreenshotDTO = {
  id: "shot-1",
  filePath: "C:/VRChat/Pictures/shot.png",
  worldId: "wrld_test",
  worldName: "Test",
  takenAt: "2024-01-01T00:00:00Z",
  fileSizeBytes: 1,
};

describe("GalleryExportDialog export without Wails bindings", () => {
  let prevGo: typeof window.go;

  beforeEach(() => {
    vi.useFakeTimers();
    prevGo = window.go;
    window.go = undefined;
    mockShowToastSuccess.mockClear();
    mockShowToastError.mockClear();
  });

  afterEach(() => {
    window.go = prevGo;
    vi.useRealTimers();
  });

  it("does not show success toast when export bindings are unavailable", async () => {
    const wrapper = mount(GalleryExportDialog, {
      global: { plugins: [i18n] },
      props: { modelValue: true, screenshot: sampleShot },
      attachTo: document.body,
    });
    await flushPromises();
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();

    const submit = wrapper.find('[data-testid="gallery-export-submit"]');
    expect(submit.attributes("disabled")).toBeUndefined();

    await submit.trigger("click");
    await flushPromises();

    expect(mockShowToastSuccess).not.toHaveBeenCalled();
    expect(mockShowToastError).toHaveBeenCalled();
    wrapper.unmount();
  });
});
