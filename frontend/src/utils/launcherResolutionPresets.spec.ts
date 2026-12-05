import { describe, it, expect } from "vitest";
import {
  LAUNCHER_RESOLUTION_PRESETS,
  detectResolutionPreset,
} from "./launcherResolutionPresets";

describe("launcherResolutionPresets", () => {
  it.each([
    [1280, 720, "HD"],
    [1920, 1080, "FHD"],
    [2560, 1440, "WQHD"],
    [3840, 2160, "4K"],
  ])("detects the preset for %sx%s", (width, height, expected) => {
    expect(detectResolutionPreset(width, height)).toBe(expected);
  });

  it.each([
    [1600, 900],
    [1920, 720],
    [0, 0],
  ])("returns custom when no preset matches %sx%s", (width, height) => {
    expect(detectResolutionPreset(width, height)).toBe("custom");
  });

  it("defines the four presets in ascending order", () => {
    expect(Object.keys(LAUNCHER_RESOLUTION_PRESETS)).toEqual([
      "HD",
      "FHD",
      "WQHD",
      "4K",
    ]);
  });
});
