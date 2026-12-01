import { describe, expect, it } from "vitest";
import { cropForRatio } from "../galleryExportCrop";
import {
  constrainFixedAspect,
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

  it("1:1 corner enlarge at top edge keeps ratio and fits by limiting axis", () => {
    const base = cropForRatio(SW, SH, "1:1");
    expect(base.height).toBe(1080);
    const bigger = resizeCropByHandle(base, "se", 400, 400, SW, SH, "1:1");
    expect(bigger.width).toBe(bigger.height);
    expect(bigger.width).toBe(1080);
    expect(bigger.y + bigger.height).toBe(SH);
  });

  it("16:9 corner enlarge respects vertical bound", () => {
    const base = cropForRatio(SW, SH, "16:9");
    const bigger = resizeCropByHandle(base, "se", 800, 800, SW, SH, "16:9");
    expect(bigger.width / bigger.height).toBeCloseTo(16 / 9, 1);
    expect(bigger.y + bigger.height).toBeLessThanOrEqual(SH);
    expect(bigger.x + bigger.width).toBeLessThanOrEqual(SW);
  });

  it("9:16 keyboard grow respects horizontal bound", () => {
    const base = cropForRatio(SW, SH, "9:16");
    const grown = resizeCropFromBottomRight(base, 500, 500, "9:16", SW, SH);
    expect(grown.width / grown.height).toBeCloseTo(9 / 16, 1);
    expect(grown.x + grown.width).toBeLessThanOrEqual(SW);
  });

  it("constrainFixedAspect limits 1:1 growth when height bound is tighter", () => {
    const crop = { x: 420, y: 0, width: 1080, height: 1080 };
    const limited = constrainFixedAspect(
      { ...crop, width: 1233, height: 1233 },
      "se",
      1,
      SW,
      SH,
    );
    expect(limited.width).toBe(limited.height);
    expect(limited.width).toBe(1080);
  });

  it("1:1 SE handle strong inward drag clamps to minimum without expanding", () => {
    const base = { x: 560, y: 140, width: 800, height: 800 };
    const shrunk = resizeCropByHandle(base, "se", -2000, -2000, SW, SH, "1:1");
    expect(shrunk.width).toBeLessThanOrEqual(base.width);
    expect(shrunk.height).toBeLessThanOrEqual(base.height);
    expect(shrunk.width).toBe(shrunk.height);
    expect(shrunk.width).toBe(MIN_CROP_EDGE);
    expect(shrunk.x).toBe(base.x);
    expect(shrunk.y).toBe(base.y);
  });

  it("16:9 NW handle past anchor shrinks to minimum with fixed top-right anchor", () => {
    const base = cropForRatio(SW, SH, "16:9");
    const brX = base.x + base.width;
    const brY = base.y + base.height;
    const shrunk = resizeCropByHandle(base, "nw", 2000, 2000, SW, SH, "16:9");
    expect(shrunk.width).toBeLessThanOrEqual(base.width);
    expect(shrunk.width / shrunk.height).toBeCloseTo(16 / 9, 1);
    expect(shrunk.x + shrunk.width).toBe(brX);
    expect(shrunk.y + shrunk.height).toBe(brY);
    expect(shrunk.width).toBeGreaterThanOrEqual(MIN_CROP_EDGE);
  });

  it("1:1 NE handle strong inward drag keeps bottom-left corner fixed", () => {
    const base = { x: 200, y: 100, width: 500, height: 500 };
    const shrunk = resizeCropByHandle(base, "ne", -900, -900, SW, SH, "1:1");
    expect(shrunk.width).toBe(MIN_CROP_EDGE);
    expect(shrunk.height).toBe(MIN_CROP_EDGE);
    expect(shrunk.x).toBe(base.x);
    expect(shrunk.y + shrunk.height).toBe(base.y + base.height);
  });

  it("1:1 SW handle strong inward drag keeps top-right corner fixed", () => {
    const base = { x: 300, y: 200, width: 600, height: 600 };
    const shrunk = resizeCropByHandle(base, "sw", 900, -900, SW, SH, "1:1");
    expect(shrunk.width).toBe(MIN_CROP_EDGE);
    expect(shrunk.height).toBe(MIN_CROP_EDGE);
    expect(shrunk.x + shrunk.width).toBe(base.x + base.width);
    expect(shrunk.y).toBe(base.y);
  });
});

function baseFree() {
  return { x: 200, y: 100, width: 600, height: 400 };
}
