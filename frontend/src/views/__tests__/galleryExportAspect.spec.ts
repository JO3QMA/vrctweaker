import { describe, expect, it } from "vitest";
import { formatApproxMegabytes } from "../galleryExportAspect";

describe("formatApproxMegabytes", () => {
  it("floors to one decimal below 10MB", () => {
    expect(formatApproxMegabytes(4_994_816)).toBe("4.9");
    expect(formatApproxMegabytes(4_999_999)).toBe("4.9");
    expect(formatApproxMegabytes(5_000_000)).toBe("5.0");
    expect(formatApproxMegabytes(5_100_000)).toBe("5.1");
  });

  it("uses whole megabytes at 10MB and above", () => {
    expect(formatApproxMegabytes(10_400_000)).toBe("10");
    expect(formatApproxMegabytes(12_900_000)).toBe("12");
  });
});
