import { describe, expect, it } from "vitest";
import {
  oscHubHostIsLoopback,
  oscHubHostIsValid,
  parseOscHubHostIP,
} from "../oscHubHost";

describe("oscHubHost", () => {
  it("accepts IP literals and localhost", () => {
    expect(parseOscHubHostIP("127.0.0.1")).toBe("127.0.0.1");
    expect(parseOscHubHostIP("localhost")).toBe("127.0.0.1");
    expect(parseOscHubHostIP("::1")).toBe("::1");
    expect(oscHubHostIsValid("192.168.0.2")).toBe(true);
  });

  it("rejects host names and malformed values", () => {
    expect(parseOscHubHostIP("pc.local")).toBeNull();
    expect(parseOscHubHostIP("")).toBeNull();
    expect(parseOscHubHostIP("127.0.0.1\n")).toBeNull();
  });

  it("detects loopback vs LAN bind addresses", () => {
    expect(oscHubHostIsLoopback("127.0.0.1")).toBe(true);
    expect(oscHubHostIsLoopback("localhost")).toBe(true);
    expect(oscHubHostIsLoopback("::1")).toBe(true);
    expect(oscHubHostIsLoopback("0.0.0.0")).toBe(false);
    expect(oscHubHostIsLoopback("192.168.1.5")).toBe(false);
  });
});
