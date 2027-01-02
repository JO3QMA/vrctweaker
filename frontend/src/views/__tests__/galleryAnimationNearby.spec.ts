import { describe, expect, it } from "vitest";
import {
  isGalleryGifPath,
  selectNearbyScreenshotIds,
  sortFramesByTakenAt,
} from "../galleryAnimationNearby";

const shots = [
  { id: "a", takenAt: "2024-01-15T12:00:00Z" },
  { id: "b", takenAt: "2024-01-15T12:03:00Z" },
  { id: "c", takenAt: "2024-01-15T12:10:00Z" },
  { id: "d", takenAt: "2024-01-15T12:20:00Z" },
];

describe("selectNearbyScreenshotIds", () => {
  it("adds shots within the default 5 minute window", () => {
    expect(selectNearbyScreenshotIds(shots, ["a"], 5)).toEqual(["a", "b"]);
  });

  it("uses a 1 minute window without adding farther shots", () => {
    expect(selectNearbyScreenshotIds(shots, ["a"], 1)).toEqual(["a"]);
  });

  it("uses a 15 minute window", () => {
    expect(selectNearbyScreenshotIds(shots, ["a"], 15)).toEqual([
      "a",
      "b",
      "c",
    ]);
  });

  it("caps the selection at 30", () => {
    const many = Array.from({ length: 40 }, (_, i) => ({
      id: `s${i}`,
      takenAt: new Date(
        Date.parse("2024-01-15T12:00:00Z") + i * 20_000,
      ).toISOString(),
    }));
    const got = selectNearbyScreenshotIds(many, ["s0"], 15, 30);
    expect(got).toHaveLength(30);
    expect(got[0]).toBe("s0");
  });

  it("prefers shots closest to the selected anchor when capping", () => {
    const many = Array.from({ length: 40 }, (_, i) => ({
      id: `s${i}`,
      takenAt: new Date(
        Date.parse("2024-01-15T12:00:00Z") + i * 20_000,
      ).toISOString(),
    }));
    const got = selectNearbyScreenshotIds(many, ["s39"], 15, 30);
    expect(got).toHaveLength(30);
    expect(got).toContain("s39");
    expect(got).toContain("s38");
    expect(got).not.toContain("s0");
  });

  it("prefers the nearer of two selected anchors when capping", () => {
    const many = [
      { id: "left", takenAt: "2024-01-15T12:00:00Z" },
      { id: "near-left", takenAt: "2024-01-15T12:01:00Z" },
      { id: "mid", takenAt: "2024-01-15T12:08:00Z" },
      { id: "near-right", takenAt: "2024-01-15T12:14:00Z" },
      { id: "right", takenAt: "2024-01-15T12:15:00Z" },
    ];
    const got = selectNearbyScreenshotIds(many, ["left", "right"], 15, 4);
    expect(got).toEqual(["left", "near-left", "near-right", "right"]);
    expect(got).not.toContain("mid");
  });

  it("does not auto-select nearby gif files", () => {
    const withGif = [
      { id: "a", takenAt: "2024-01-15T12:00:00Z", filePath: "C:/VRChat/a.png" },
      {
        id: "gif",
        takenAt: "2024-01-15T12:01:00Z",
        filePath: "C:/VRChat/anim.gif",
      },
      { id: "b", takenAt: "2024-01-15T12:02:00Z", filePath: "C:/VRChat/b.png" },
    ];
    expect(selectNearbyScreenshotIds(withGif, ["a"], 5)).toEqual(["a", "b"]);
  });
});

describe("sortFramesByTakenAt", () => {
  it("orders frames by taken-at ascending", () => {
    expect(
      sortFramesByTakenAt([
        { id: "late", takenAt: "2024-01-15T12:10:00Z" },
        { id: "early", takenAt: "2024-01-15T12:00:00Z" },
      ]).map((s) => s.id),
    ).toEqual(["early", "late"]);
  });
});

describe("isGalleryGifPath", () => {
  it("detects gif extension regardless of slash style", () => {
    expect(isGalleryGifPath("C:\\VRChat\\anim.GIF")).toBe(true);
    expect(isGalleryGifPath("/pics/shot.png")).toBe(false);
  });
});
