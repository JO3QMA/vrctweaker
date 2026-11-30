import { describe, expect, it } from "vitest";
import {
  cropMaskPercentagesInFit,
  cropOverlayPx,
  imageFitBoxStyle,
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

  it("emits mask percentages relative to rendered image box", () => {
    const layout = letterboxedImageLayout(800, 450, 1920, 1080);
    const vars = cropMaskPercentagesInFit(
      { x: 960, y: 540, width: 480, height: 270 },
      layout,
    );
    expect(vars["--crop-x"]).toMatch(/%$/);
    expect(parseFloat(vars["--crop-w"]!)).toBeGreaterThan(0);
  });

  it("positions image fit box inside letterbox offsets", () => {
    const layout = letterboxedImageLayout(640, 360, 1080, 1920);
    const style = imageFitBoxStyle(layout);
    expect(parseFloat(style.left!)).toBeGreaterThan(0);
    expect(parseFloat(style.top!)).toBeCloseTo(0, 5);
    expect(parseFloat(style.width!)).toBeLessThan(640);
    expect(parseFloat(style.height!)).toBeCloseTo(360, 1);
  });

  it("full-frame crop overlay matches image fit for 16:9 source", () => {
    const layout = letterboxedImageLayout(640, 360, 1920, 1080);
    const crop = { x: 0, y: 0, width: 1920, height: 1080 };
    const box = cropOverlayPx(crop, layout);
    expect(box.left).toBeCloseTo(layout.offsetX, 5);
    expect(box.top).toBeCloseTo(layout.offsetY, 5);
    expect(box.width).toBeCloseTo(layout.displayW, 1);
    expect(box.height).toBeCloseTo(layout.displayH, 1);
  });
});
