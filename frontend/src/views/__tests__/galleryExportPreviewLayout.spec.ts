import { describe, expect, it } from "vitest";
import {
  cropMaskPercentages,
  cropOverlayPx,
  letterboxedImageLayout,
} from "../galleryExportPreviewLayout";

describe("galleryExportPreviewLayout", () => {
  it("fills widescreen container for 16:9 source", () => {
    const layout = letterboxedImageLayout(640, 360, 1920, 1080);
    expect(layout.scale).toBeCloseTo(360 / 1080, 5);
    expect(layout.offsetX).toBeCloseTo(0, 5);
    expect(layout.offsetY).toBeCloseTo(0, 5);
    expect(layout.displayW).toBeCloseTo(640, 1);
    expect(layout.displayH).toBeCloseTo(360, 1);
  });

  it("letterboxes portrait source in landscape frame", () => {
    const layout = letterboxedImageLayout(640, 360, 1080, 1920);
    expect(layout.displayH).toBeCloseTo(360, 1);
    expect(layout.displayW).toBeLessThan(640);
    expect(layout.offsetX).toBeGreaterThan(0);
    expect(layout.offsetY).toBeCloseTo(0, 5);
    const crop = cropOverlayPx(
      { x: 0, y: 0, width: 1080, height: 400 },
      layout,
    );
    expect(crop.left).toBeCloseTo(layout.offsetX, 5);
    expect(crop.top).toBeCloseTo(0, 5);
  });

  it("emits mask percentages inside container", () => {
    const layout = letterboxedImageLayout(800, 450, 1920, 1080);
    const vars = cropMaskPercentages(
      { x: 960, y: 540, width: 480, height: 270 },
      layout,
    );
    expect(vars["--crop-x"]).toMatch(/%$/);
    expect(parseFloat(vars["--crop-w"]!)).toBeGreaterThan(0);
  });
});
