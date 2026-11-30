import { describe, expect, it } from "vitest";
import { cropForRatio } from "../galleryExportCrop";

describe("gallery export crop dimensions", () => {
  it("1920×1080", () => {
    const c11 = cropForRatio(1920, 1080, "1:1");
    expect(c11).toEqual({ x: 420, y: 0, width: 1080, height: 1080 });
    const c43 = cropForRatio(1920, 1080, "4:3");
    expect(c43.width).toBe(1440);
    expect(c43.height).toBe(1080);
    const c916 = cropForRatio(1920, 1080, "9:16");
    expect(c916.width).toBe(608);
    expect(c916.height).toBe(1080);
  });

  it("3840×2160", () => {
    const c11 = cropForRatio(3840, 2160, "1:1");
    expect(c11.width).toBe(2160);
    expect(c11.height).toBe(2160);
    const c43 = cropForRatio(3840, 2160, "4:3");
    expect(c43.width).toBe(2880);
    expect(c43.height).toBe(2160);
    const c916 = cropForRatio(3840, 2160, "9:16");
    expect(c916.width).toBe(1215);
    expect(c916.height).toBe(2160);
  });
});
