import { describe, expect, it } from "vitest";
import { classifyOscHubError, oscHubErrorI18nKey } from "../oscHubErrors";

describe("classifyOscHubError", () => {
  it("maps stable backend sentinels", () => {
    expect(classifyOscHubError("oscHubPortInUse")).toBe("portInUse");
    expect(classifyOscHubError("wrapped: oscHubLoopTarget")).toBe("loopTarget");
    expect(classifyOscHubError("oscHubListenHostNotLoopback")).toBe(
      "listenHostNotLoopback",
    );
    expect(classifyOscHubError(null)).toBe("generic");
  });

  it("builds i18n keys under oscHub.errors", () => {
    expect(oscHubErrorI18nKey("oscHubInvalidPort")).toBe(
      "oscHub.errors.invalidPort",
    );
  });
});
