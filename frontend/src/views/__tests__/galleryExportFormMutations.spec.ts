import { describe, expect, it } from "vitest";
import {
  applyCropRatioChange,
  applyFormatChange,
  applyMaxLongEdgeChange,
} from "../galleryExportFormMutations";
import { defaultGalleryExportForm } from "../galleryExportTypes";

describe("galleryExportFormMutations", () => {
  it("keeps X preset when only crop ratio changes", () => {
    let form = defaultGalleryExportForm(1920, 1080);
    expect(form.preset).toBe("x");
    form = applyCropRatioChange(form, "1:1", 1920, 1080);
    expect(form.preset).toBe("x");
    expect(form.crop.width).toBe(1080);
    expect(form.crop.height).toBe(1080);
    form = applyCropRatioChange(form, "9:16", 1920, 1080);
    expect(form.preset).toBe("x");
  });

  it("switches to custom when format or long edge changes", () => {
    const form = defaultGalleryExportForm(1920, 1080);
    expect(applyFormatChange(form, "png").preset).toBe("custom");
    expect(applyMaxLongEdgeChange(form, 1280).preset).toBe("custom");
  });
});
