import { describe, expect, it, vi, afterEach } from "vitest";
import {
  ENCOUNTER_LOG_TIME_COL_WIDTH,
  LOCAL_DATETIME_MINUTE_COL_WIDTH,
  formatEncounteredAt,
  formatEncounterLogTimestamp,
  formatLocalDateTimeMinute,
  formatLocalRangeEndMinute,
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
  it("exports table column widths", () => {
    expect(ENCOUNTER_LOG_TIME_COL_WIDTH).toBe(130);
    expect(LOCAL_DATETIME_MINUTE_COL_WIDTH).toBe(148);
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

describe("formatLocalDateTimeMinute", () => {
  it("formats local datetime without seconds", () => {
    expect(formatLocalDateTimeMinute("2025-06-01T09:30:00")).toBe(
      "2025/06/01 09:30",
    );
    expect(formatLocalDateTimeMinute("2025-06-01T09:30:45")).toBe(
      "2025/06/01 09:30",
    );

    const iso = "2025-06-01T00:00:00.000Z";
    const d = new Date(iso);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expected = `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
    expect(formatLocalDateTimeMinute(iso)).toBe(expected);
  });

  it("returns null for empty or invalid input", () => {
    expect(formatLocalDateTimeMinute("")).toBeNull();
    expect(formatLocalDateTimeMinute("   ")).toBeNull();
    expect(formatLocalDateTimeMinute("not-a-date")).toBeNull();
  });
});

describe("formatLocalRangeEndMinute", () => {
  it("shows time only when end is on the same local day as start", () => {
    expect(
      formatLocalRangeEndMinute({
        startIso: "2025-06-01T09:00:00",
        endIso: "2025-06-01T11:00:00",
      }),
    ).toBe("11:00");

    const startIso = "2025-06-15T10:00:00.000Z";
    const endIso = "2025-06-15T10:30:00.000Z";
    const endDate = new Date(endIso);
    const pad = (n: number) => String(n).padStart(2, "0");
    const expected = `${pad(endDate.getHours())}:${pad(endDate.getMinutes())}`;
    expect(formatLocalRangeEndMinute({ startIso, endIso })).toBe(expected);
  });

  it("shows full datetime when end is on a different local day", () => {
    expect(
      formatLocalRangeEndMinute({
        startIso: "2025-06-01T22:00:00",
        endIso: "2025-06-02T09:00:00",
      }),
    ).toBe("2025/06/02 09:00");

    const startIso = "2025-01-01T10:00:00.000Z";
    const endIso = "2025-01-02T10:00:00.000Z";
    expect(formatLocalRangeEndMinute({ startIso, endIso })).toBe(
      formatLocalDateTimeMinute(endIso),
    );
  });

  it("falls back to full datetime when startIso is empty or invalid", () => {
    expect(
      formatLocalRangeEndMinute({
        startIso: "",
        endIso: "2025-06-02T09:00:00",
      }),
    ).toBe("2025/06/02 09:00");
    expect(
      formatLocalRangeEndMinute({
        startIso: "not-a-date",
        endIso: "2025-06-02T09:00:00",
      }),
    ).toBe("2025/06/02 09:00");
  });

  it("returns null when endIso is empty or invalid", () => {
    expect(
      formatLocalRangeEndMinute({
        startIso: "2025-06-01T09:00:00",
        endIso: "",
      }),
    ).toBeNull();
    expect(
      formatLocalRangeEndMinute({
        startIso: "2025-06-01T09:00:00",
        endIso: "not-a-date",
      }),
    ).toBeNull();
  });
});
