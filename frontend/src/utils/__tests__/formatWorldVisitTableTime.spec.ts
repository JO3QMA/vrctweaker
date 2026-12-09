import { describe, expect, it } from "vitest";
import {
  formatWorldVisitDateTime,
  formatWorldVisitEndDateTime,
} from "../formatWorldVisitTableTime";

describe("formatWorldVisitTableTime", () => {
  it("formats start datetime without seconds (local ISO without timezone)", () => {
    expect(formatWorldVisitDateTime("2025-06-01T09:30:00")).toBe(
      "2025/06/01 09:30",
    );
    expect(formatWorldVisitDateTime("2025-06-01T09:30:45")).toBe(
      "2025/06/01 09:30",
    );
  });

  it("shows end as time only when same local day as start", () => {
    expect(
      formatWorldVisitEndDateTime(
        "2025-06-01T11:00:00",
        "2025-06-01T09:00:00",
      ),
    ).toBe("11:00");
  });

  it("shows full end datetime when end is on a different local day", () => {
    expect(
      formatWorldVisitEndDateTime(
        "2025-06-02T09:00:00",
        "2025-06-01T22:00:00",
      ),
    ).toBe("2025/06/02 09:00");
  });
});