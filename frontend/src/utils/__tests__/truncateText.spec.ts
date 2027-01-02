import { describe, it, expect } from "vitest";
import {
  REJOIN_WORLD_NAME_MAX_LEN,
  truncateRejoinWorldName,
} from "../truncateText";

describe("truncateRejoinWorldName", () => {
  it("keeps the rejoin world name max length at 12", () => {
    expect(REJOIN_WORLD_NAME_MAX_LEN).toBe(12);
  });

  it("returns text unchanged when within max length", () => {
    expect(truncateRejoinWorldName("short")).toBe("short");
  });

  it("returns text unchanged at the max length", () => {
    const exact = "a".repeat(REJOIN_WORLD_NAME_MAX_LEN);
    expect(truncateRejoinWorldName(exact)).toBe(exact);
  });

  it("appends ellipsis when text exceeds max length", () => {
    expect(truncateRejoinWorldName("abcdefghijklmnop")).toBe("abcdefghi...");
  });

  it("trims surrounding whitespace before truncating", () => {
    expect(truncateRejoinWorldName("  short  ")).toBe("short");
    expect(
      truncateRejoinWorldName(
        `  ${"a".repeat(REJOIN_WORLD_NAME_MAX_LEN + 4)}  `,
      ),
    ).toBe(`${"a".repeat(REJOIN_WORLD_NAME_MAX_LEN - 3)}...`);
  });

  it("uses rejoin world name max length", () => {
    const long = "あ".repeat(REJOIN_WORLD_NAME_MAX_LEN + 5);
    expect(truncateRejoinWorldName(long)).toBe(
      `${"あ".repeat(REJOIN_WORLD_NAME_MAX_LEN - 3)}...`,
    );
  });
});
