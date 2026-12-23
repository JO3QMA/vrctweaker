import { readFileSync } from "node:fs";
import path from "node:path";
import { describe, expect, it } from "vitest";
import { normalizeSelfProfileBioLink } from "../selfProfileBioLink";

interface BioLinkContract {
  cases: Array<{
    name: string;
    raw: string;
    wantOk: boolean;
    want?: string;
  }>;
}

const contractPath = path.resolve(
  __dirname,
  "../../../../contracts/self_profile_bio_link.json",
);
const contract: BioLinkContract = JSON.parse(
  readFileSync(contractPath, "utf8"),
);

describe("normalizeSelfProfileBioLink (Go <-> TS shared contract)", () => {
  for (const tc of contract.cases) {
    it(tc.name, () => {
      const got = normalizeSelfProfileBioLink(tc.raw);
      if (tc.wantOk) {
        expect(got).toBe(tc.want);
      } else {
        expect(got).toBeNull();
      }
    });
  }

  it("returns null for whitespace-only input", () => {
    expect(normalizeSelfProfileBioLink("   ")).toBeNull();
  });
});
