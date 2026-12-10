import { describe, expect, it, vi, afterEach } from "vitest";
import {
  ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH,
  ENCOUNTER_LOG_TIME_COL_WIDTH,
  formatActivityEncounterJoinDisplay,
  formatActivityEncounterLeaveDisplay,
  formatEncounteredAt,
  formatEncounterLogTimestamp,
} from "./formatEncounteredAt";

describe("formatEncounteredAt", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("formats valid ISO string with ja-JP locale", () => {
    const s = formatEncounteredAt("2025-01-01T12:00:00.000Z");
    expect(s).toMatch(/2025/);
    expect(s.length).toBeGreaterThan(4);
  });

  it("uses the provided calendar locale", () => {
    const spy = vi
      .spyOn(Date.prototype, "toLocaleString")
      .mockReturnValue("localized");

    expect(formatEncounteredAt("2025-06-01T00:00:00.000Z", "en-US")).toBe(
      "localized",
    );
    expect(spy).toHaveBeenCalledWith("en-US");
  });

  it("does not throw on empty input", () => {
    expect(() => formatEncounteredAt("")).not.toThrow();
  });

  it("returns the original ISO string when formatting throws", () => {
    vi.spyOn(Date.prototype, "toLocaleString").mockImplementation(() => {
      throw new Error("locale failure");
    });

    const iso = "2025-01-01T12:00:00.000Z";
    expect(formatEncounteredAt(iso)).toBe(iso);
  });
});

describe("formatEncounterLogTimestamp", () => {
  it("exports encounter log column widths", () => {
    expect(ENCOUNTER_LOG_TIME_COL_WIDTH).toBe(130);
    expect(ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH).toBe(148);
  });

  it("formats valid ISO in local time as yyyy/MM/DD HH:mm:ss", () => {
    const iso = "2025-06-01T00:00:00.000Z";
    const d = new Date(iso);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expected = `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
    const result = formatEncounterLogTimestamp(iso);
    expect(result).toBe(expected);
    expect(result).toMatch(/^\d{4}\/\d{2}\/\d{2} \d{2}:\d{2}:\d{2}$/);
    expect(result!.length).toBe(19);
  });

  it("returns null for empty or invalid input", () => {
    expect(formatEncounterLogTimestamp("")).toBeNull();
    expect(formatEncounterLogTimestamp("   ")).toBeNull();
    expect(formatEncounterLogTimestamp("not-a-date")).toBeNull();
  });
});

describe("formatActivityEncounterJoinDisplay", () => {
  it("formats join without seconds", () => {
    const iso = "2025-06-01T00:00:00.000Z";
    const d = new Date(iso);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expected = `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
    expect(formatActivityEncounterJoinDisplay(iso)).toBe(expected);
  });
});

describe("formatActivityEncounterLeaveDisplay", () => {
  it("shows time only when leave is on the same local day as join", () => {
    const joined = "2025-06-15T10:00:00.000Z";
    const left = "2025-06-15T10:30:00.000Z";
    const leftDate = new Date(left);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expected = `${pad(leftDate.getHours())}:${pad(leftDate.getMinutes())}`;
    expect(formatActivityEncounterLeaveDisplay(joined, left)).toBe(expected);
  });

  it("shows full datetime when leave is on a different local day", () => {
    const joined = "2025-01-01T10:00:00.000Z";
    const left = "2025-01-02T10:00:00.000Z";
    expect(formatActivityEncounterLeaveDisplay(joined, left)).toBe(
      formatActivityEncounterJoinDisplay(left),
    );
  });
});
