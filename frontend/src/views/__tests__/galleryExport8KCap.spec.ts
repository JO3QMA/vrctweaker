import { describe, expect, it } from "vitest";
import { galleryExportWithin8KCap } from "../galleryExport8KCap";

describe("galleryExport8KCap", () => {
  it("allows 7680×4320 landscape", () => {
    expect(galleryExportWithin8KCap(7680, 4320)).toBe(true);
  });

  it("allows 4320×7680 portrait", () => {
    expect(galleryExportWithin8KCap(4320, 7680)).toBe(true);
  });

  it("rejects 7681×4320", () => {
    expect(galleryExportWithin8KCap(7681, 4320)).toBe(false);
  });

  it("rejects 8000×8000", () => {
    expect(galleryExportWithin8KCap(8000, 8000)).toBe(false);
  });
});
