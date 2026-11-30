import { mount } from "@vue/test-utils";
import { describe, expect, it } from "vitest";
import { createI18n } from "vue-i18n";
import GalleryExportSettingsPanel from "../GalleryExportSettingsPanel.vue";
import { defaultGalleryExportForm } from "../../views/galleryExportTypes";
import { X_EXPORT_TARGET_BYTES } from "../../views/galleryExportTypes";

const i18n = createI18n({
  legacy: false,
  locale: "ja",
  messages: {
    ja: {
      gallery: {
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
        exportSizeWithin: "約{size}MB / 上限5MB ✓",
        exportSizeOver: "約{size}MB / 上限5MB",
        exportOverBanner: "fallback",
        exportOverBannerQuality:
          "元のままだと約{size}MBなので、画質を自動で下げます",
        exportOverBannerLongEdge:
          "元のままだと約{size}MBなので、長辺を自動で下げます",
        exportOverBannerBoth:
          "元のままだと約{size}MBなので、画質と長辺を自動で下げます",
        exportTimelineHint: "hint",
        exportNoOverwrite: "note",
      },
      common: { browse: "参照", loading: "読み込み中…" },
    },
  },
});

describe("GalleryExportSettingsPanel", () => {
  it("shows fitted dimensions within limit and auto-reduction banner from estimate", () => {
    const estimate = {
      width: 3840,
      height: 2160,
      byteSize: 4_994_816,
      unadjustedByteSize: 6_687_995,
      autoReducedQuality: true,
      autoReducedLongEdge: false,
      jpegQuality: 90,
    };
    const wrapper = mount(GalleryExportSettingsPanel, {
      global: { plugins: [i18n] },
      props: {
        form: defaultGalleryExportForm(3840, 2160),
        sourceW: 3840,
        sourceH: 2160,
        estimating: false,
        estimate,
      },
    });
    expect(estimate.byteSize).toBeLessThanOrEqual(X_EXPORT_TARGET_BYTES);
    const tag = wrapper.find('[data-testid="gallery-export-limit-tag"]');
    expect(tag.classes()).toContain("gallery-export-result-size--ok");
    expect(wrapper.text()).toContain(
      `3840×2160 → ${estimate.width}×${estimate.height}`,
    );
    expect(
      wrapper.find('[data-testid="gallery-export-over-banner"]').exists(),
    ).toBe(true);
    expect(wrapper.text()).toContain("画質を自動で下げます");
  });
});
