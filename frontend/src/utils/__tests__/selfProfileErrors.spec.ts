import { describe, expect, it } from "vitest";
import { isSelfProfilePartialSaveError } from "../selfProfileErrors";

describe("isSelfProfilePartialSaveError", () => {
  it("matches the Go sentinel in wrapped errors", () => {
    expect(
      isSelfProfilePartialSaveError(
        new Error(
          "self profile: bio and links saved; pronouns update failed: pronouns update failed",
        ),
      ),
    ).toBe(true);
    expect(isSelfProfilePartialSaveError(new Error("other"))).toBe(false);
  });
});
