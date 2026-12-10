import { describe, expect, it, vi, beforeEach } from "vitest";
import {
  makeOscHubHostRule,
  oscHubListenHostShowsLanWarning,
} from "../oscHubHost";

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

  it("oscHubListenHostShowsLanWarning delegates to backend", async () => {
    mockOscHubHostIsValid.mockResolvedValue(true);
    mockOscHubHostIsLoopback.mockResolvedValue(false);
    expect(await oscHubListenHostShowsLanWarning("0.0.0.0")).toBe(true);

    mockOscHubHostIsLoopback.mockResolvedValue(true);
    expect(await oscHubListenHostShowsLanWarning("127.0.0.1")).toBe(false);

    mockOscHubHostIsValid.mockResolvedValue(false);
    expect(await oscHubListenHostShowsLanWarning("bad")).toBe(false);
  });

  it("makeOscHubHostRule rejects invalid hosts via backend", async () => {
    const t = (key: string) => key;
    const rule = makeOscHubHostRule(t);
    mockOscHubHostIsValid.mockResolvedValue(false);
    await expect(
      rule.asyncValidator?.({}, "example.com", () => undefined, {} as never),
    ).rejects.toThrow("oscHub.errors.invalidHost");

    mockOscHubHostIsValid.mockResolvedValue(true);
    await expect(
      rule.asyncValidator?.({}, "127.0.0.1", () => undefined, {} as never),
    ).resolves.toBeUndefined();
  });
});
