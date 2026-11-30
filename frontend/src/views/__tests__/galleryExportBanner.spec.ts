import { describe, expect, it } from "vitest";
import {
  autoReductionBannerI18nKey,
  autoReductionBannerKind,
} from "../galleryExportBanner";

describe("autoReductionBannerKind", () => {
  const base = {
    width: 1920,
    height: 1080,
    byteSize: 4_000_000,
    unadjustedByteSize: 6_500_000,
    jpegQuality: 90,
  };

  it("quality only", () => {
    const kind = autoReductionBannerKind({
      ...base,
      autoReducedQuality: true,
      autoReducedLongEdge: false,
    });
    expect(kind).toBe("quality");
    expect(autoReductionBannerI18nKey(kind)).toBe(
      "gallery.exportOverBannerQuality",
    );
  });

  it("long edge only", () => {
    const kind = autoReductionBannerKind({
      ...base,
      width: 1600,
      height: 900,
      autoReducedQuality: false,
      autoReducedLongEdge: true,
    });
    expect(kind).toBe("longEdge");
    expect(autoReductionBannerI18nKey(kind)).toBe(
      "gallery.exportOverBannerLongEdge",
    );
  });

  it("both", () => {
    const kind = autoReductionBannerKind({
      ...base,
      width: 1600,
      height: 900,
      autoReducedQuality: true,
      autoReducedLongEdge: true,
    });
    expect(kind).toBe("both");
    expect(autoReductionBannerI18nKey(kind)).toBe(
      "gallery.exportOverBannerBoth",
    );
  });
});
