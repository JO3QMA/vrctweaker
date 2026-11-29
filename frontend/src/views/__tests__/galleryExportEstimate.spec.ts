import { describe, expect, it } from "vitest";
import {
  exportNeedsAutoReduction,
  exportWithinXLimit,
} from "../galleryExportEstimate";
import { X_EXPORT_TARGET_BYTES } from "../galleryExportTypes";

describe("galleryExportEstimate", () => {
  it("treats fitted estimate as within limit when byteSize is under target", () => {
    const estimate = {
      width: 2880,
      height: 1620,
      byteSize: 4_800_000,
      unadjustedByteSize: 6_400_000,
      jpegQuality: 82,
    };
    expect(exportWithinXLimit(estimate)).toBe(true);
    expect(estimate.byteSize).toBeLessThanOrEqual(X_EXPORT_TARGET_BYTES);
    expect(exportNeedsAutoReduction(estimate)).toBe(true);
  });

  it("does not show auto reduction when unadjusted is within limit", () => {
    const estimate = {
      width: 1920,
      height: 1080,
      byteSize: 800_000,
      unadjustedByteSize: 900_000,
      jpegQuality: 85,
    };
    expect(exportNeedsAutoReduction(estimate)).toBe(false);
    expect(exportWithinXLimit(estimate)).toBe(true);
  });
});
