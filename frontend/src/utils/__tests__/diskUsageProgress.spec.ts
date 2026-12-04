import { describe, it, expect } from "vitest";
import {
  formatPercentLabel,
  toneForCacheLimitPercent,
  toneForDrivePercent,
  usagePercent,
} from "../diskUsageProgress";

describe("toneForDrivePercent", () => {
  it("uses brand below 90%", () => {
    expect(toneForDrivePercent(89)).toBe("brand");
  });
  it("warns at 90% through 94%", () => {
    expect(toneForDrivePercent(90)).toBe("warning");
    expect(toneForDrivePercent(94)).toBe("warning");
  });
  it("is danger from 95%", () => {
    expect(toneForDrivePercent(95)).toBe("danger");
    expect(toneForDrivePercent(100)).toBe("danger");
  });
});

describe("toneForCacheLimitPercent", () => {
  it("is brand below 100%", () => {
    expect(toneForCacheLimitPercent(99)).toBe("brand");
  });
  it("warns at 100% and above", () => {
    expect(toneForCacheLimitPercent(100)).toBe("warning");
    expect(toneForCacheLimitPercent(110)).toBe("warning");
  });
});

describe("usagePercent", () => {
  it("caps at 100", () => {
    expect(usagePercent(200, 100)).toBe(100);
  });
});

describe("formatPercentLabel", () => {
  it("always uses one decimal place", () => {
    expect(formatPercentLabel(96)).toBe("96.0%");
    expect(formatPercentLabel(27.34)).toBe("27.3%");
    expect(formatPercentLabel(100)).toBe("100.0%");
  });
});
