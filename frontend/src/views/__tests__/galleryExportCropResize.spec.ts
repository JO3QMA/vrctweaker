import { describe, expect, it } from "vitest";
import { cropForRatio } from "../galleryExportCrop";
import {
  MIN_CROP_EDGE,
  moveCrop,
  resizeCropByHandle,
  resizeCropFromBottomRight,
} from "../galleryExportCropResize";

const SW = 1920;
const SH = 1080;

describe("galleryExportCropResize", () => {
  it("clamps move within bounds", () => {
    const base = cropForRatio(SW, SH, "1:1");
    const moved = moveCrop(base, 5000, 0, SW, SH);
    expect(moved.x + moved.width).toBeLessThanOrEqual(SW);
  });

  it("1:1 corner resize keeps aspect", () => {
    const base = { x: 560, y: 140, width: 800, height: 800 };
    const bigger = resizeCropByHandle(base, "se", 80, 40, SW, SH, "1:1");
    expect(bigger.width).toBe(bigger.height);
    expect(bigger.width).toBeGreaterThan(base.width);
  });

  it("free edge resize changes one axis", () => {
    const base = baseFree();
    const prevH = base.height;
    const wider = resizeCropByHandle(base, "e", 80, 0, SW, SH, "free");
    expect(wider.width).toBeGreaterThan(base.width);
    expect(wider.height).toBe(prevH);
  });

  it("enforces minimum edge", () => {
    const tiny = { x: 0, y: 0, width: MIN_CROP_EDGE, height: MIN_CROP_EDGE };
    const shrunk = resizeCropByHandle(tiny, "se", -200, -200, SW, SH, "free");
    expect(shrunk.width).toBeGreaterThanOrEqual(MIN_CROP_EDGE);
    expect(shrunk.height).toBeGreaterThanOrEqual(MIN_CROP_EDGE);
  });

  it("keyboard resize from bottom-right", () => {
    const base = cropForRatio(SW, SH, "16:9");
    const grown = resizeCropFromBottomRight(base, 40, 20, "16:9", SW, SH);
    expect(grown.width).toBeGreaterThanOrEqual(base.width);
    expect(grown.width / grown.height).toBeCloseTo(16 / 9, 1);
  });
});

function baseFree() {
  return { x: 200, y: 100, width: 600, height: 400 };
}
