import { describe, expect, it, vi, beforeEach } from "vitest";
import { makeOscHubHostRule, makeOscHubListenHostRule } from "../oscHubHost";

const mockOscHubHostIsValid = vi.fn();
const mockOscHubHostIsLoopback = vi.fn();

vi.mock("../../wails/app", () => ({
  App: {
    oscHubHostIsValid: (...args: unknown[]) => mockOscHubHostIsValid(...args),
    oscHubHostIsLoopback: (...args: unknown[]) =>
      mockOscHubHostIsLoopback(...args),
  },
}));

describe("oscHubHost (Wails-backed)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("makeOscHubHostRule rejects invalid hosts via backend", async () => {
    const t = (key: string) => key;
    const rule = makeOscHubHostRule(t);
    mockOscHubHostIsValid.mockResolvedValue(false);
    await expect(
      rule.asyncValidator?.(rule, "example.com", () => undefined, {}, {}),
    ).rejects.toThrow("oscHub.errors.invalidHost");

    mockOscHubHostIsValid.mockResolvedValue(true);
    await expect(
      rule.asyncValidator?.(rule, "192.168.1.20", () => undefined, {}, {}),
    ).resolves.toBeUndefined();
  });

  it("makeOscHubListenHostRule requires a loopback listen host", async () => {
    const t = (key: string) => key;
    const rule = makeOscHubListenHostRule(t);

    mockOscHubHostIsLoopback.mockResolvedValue(true);
    await expect(
      rule.asyncValidator?.(rule, "127.0.0.1", () => undefined, {}, {}),
    ).resolves.toBeUndefined();

    mockOscHubHostIsLoopback.mockResolvedValue(false);
    mockOscHubHostIsValid.mockResolvedValue(true);
    await expect(
      rule.asyncValidator?.(rule, "0.0.0.0", () => undefined, {}, {}),
    ).rejects.toThrow("oscHub.errors.listenHostNotLoopback");

    mockOscHubHostIsValid.mockResolvedValue(false);
    await expect(
      rule.asyncValidator?.(rule, "example.com", () => undefined, {}, {}),
    ).rejects.toThrow("oscHub.errors.invalidHost");
  });
});
