import { describe, expect, it } from "vitest";
import {
  clampCrop,
  cropForRatio,
  cropKeyboardStep,
  MIN_CROP_EDGE,
  fullImageCrop,
  nudgeCrop,
} from "../galleryExportCrop";
import {
  isWithinXByteLimit,
  isXTimelineFriendlyAspect,
  toExportOptions,
  defaultGalleryExportForm,
  X_EXPORT_TARGET_BYTES,
} from "../galleryExportTypes";
import { ratioShowsTimelineCheck } from "../galleryExportAspect";

describe("galleryExportCrop", () => {
  it("centers 16:9 crop in source", () => {
    const c = cropForRatio(1920, 1080, "16:9");
    expect(c.width / c.height).toBeCloseTo(16 / 9, 2);
    expect(c.x).toBeGreaterThanOrEqual(0);
    expect(c.y).toBeGreaterThanOrEqual(0);
  });

  it("rejects out-of-bounds via clamp", () => {
    const c = clampCrop({ x: -5, y: 0, width: 50, height: 50 }, 100, 80);
    expect(c.x).toBe(0);
    expect(c.width).toBeGreaterThanOrEqual(Math.min(MIN_CROP_EDGE, 100));
  });

  it("nudges crop within bounds", () => {
    const start = { x: 10, y: 10, width: 40, height: 40 };
    const moved = nudgeCrop(start, 5, 0, 200, 200);
    expect(moved.x).toBe(15);
  });

  it("uses finer step with alt", () => {
    expect(cropKeyboardStep(true)).toBeLessThan(cropKeyboardStep(false));
  });

  it("original ratio is full frame", () => {
    expect(cropForRatio(800, 600, "original")).toEqual(fullImageCrop(800, 600));
  });
});

describe("galleryExportTypes", () => {
  it("X preset enables auto mode and target bytes", () => {
    const form = defaultGalleryExportForm(1920, 1080);
    expect(form.cropRatio).toBe("16:9");
    const opts = toExportOptions(form);
    expect(opts.autoMode).toBe(true);
    expect(opts.targetMaxBytes).toBe(X_EXPORT_TARGET_BYTES);
    expect(opts.jpegQuality).toBe(0);
  });

  it("detects X timeline friendly aspect", () => {
    expect(isXTimelineFriendlyAspect(1600, 900)).toBe(true);
    expect(isXTimelineFriendlyAspect(1200, 1600)).toBe(true);
    expect(isXTimelineFriendlyAspect(900, 100)).toBe(false);
  });

  it("checks byte limit", () => {
    expect(isWithinXByteLimit(X_EXPORT_TARGET_BYTES)).toBe(true);
    expect(isWithinXByteLimit(X_EXPORT_TARGET_BYTES + 1)).toBe(false);
  });

  it("marks timeline-friendly crop ratios", () => {
    expect(ratioShowsTimelineCheck("16:9", 3840, 2160)).toBe(true);
    expect(ratioShowsTimelineCheck("9:16", 3840, 2160)).toBe(false);
  });
});
