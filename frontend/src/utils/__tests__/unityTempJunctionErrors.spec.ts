import { describe, expect, it } from "vitest";
import { UnityTempJunctionErr } from "../unityTempJunctionErrors";

describe("UnityTempJunctionErr", () => {
  it("keeps stable English sentinels for exact frontend matching", () => {
    expect(UnityTempJunctionErr.VRCHAT_RUNNING).toBe(
      "unity temp vrchat is running",
    );
    expect(UnityTempJunctionErr.CACHE_UNSET).toBe(
      "unity temp cache directory unset",
    );
    expect(UnityTempJunctionErr.SAME_DRIVE).toBe("unity temp same drive");
    expect(UnityTempJunctionErr.NOT_JUNCTION).toBe(
      "unity temp is not a junction",
    );
  });
});
