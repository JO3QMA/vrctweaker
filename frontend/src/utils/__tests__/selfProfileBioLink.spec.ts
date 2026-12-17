import { describe, expect, it } from "vitest";
import { normalizeSelfProfileBioLink } from "../selfProfileBioLink";

describe("normalizeSelfProfileBioLink", () => {
  it("lowercases scheme via URL href", () => {
    const out = normalizeSelfProfileBioLink("HTTP://Example.COM/path");
    expect(out).toBe("http://example.com/path");
  });

  it("rejects non-http schemes", () => {
    expect(normalizeSelfProfileBioLink("ftp://example.com")).toBeNull();
  });
});
