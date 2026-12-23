import { readFileSync } from "node:fs";
import path from "node:path";
import vm from "node:vm";
import { describe, expect, it } from "vitest";
import {
  createLaunchJoinMockHelpers,
  type LaunchJoinMockHelpers,
} from "../../../e2e/fixtures/launch-join-mock";
import {
  VRC_GROUP_ID_PATTERN,
  VRC_INSTANCE_SHORT_PATTERN,
  VRC_USER_ID_PATTERN,
  VRC_WORLD_ID_PATTERN,
  type JoinWorldFieldSlice,
} from "../launcherJoinWorld";

interface LaunchJoinContract {
  parseInputCases: Array<{
    name: string;
    raw: string;
    wantOk: boolean;
    want?: JoinWorldFieldSlice;
  }>;
  validateCases: Array<{
    name: string;
    input: JoinWorldFieldSlice;
    wantValid: boolean;
  }>;
  buildUrlCases: Array<{
    name: string;
    input: JoinWorldFieldSlice;
    wantOk: boolean;
    wantUrl?: string;
  }>;
  parseArgsCases: Array<{
    name: string;
    args: string;
    want: JoinWorldFieldSlice;
    wantCustom: string;
  }>;
}

const contractPath = path.resolve(
  __dirname,
  "../../../../contracts/launch_join_world.json",
);
const contract: LaunchJoinContract = JSON.parse(
  readFileSync(contractPath, "utf8"),
);

function createBrowserEvaluatedHelpers(): LaunchJoinMockHelpers {
  const sandbox: Record<string, unknown> = { URL, URLSearchParams };
  const script = `(${createLaunchJoinMockHelpers.toString()})()`;
  return vm.runInNewContext(script, sandbox) as LaunchJoinMockHelpers;
}

function parseLaunchArgsSubset(
  helpers: LaunchJoinMockHelpers,
  args: string,
): JoinWorldFieldSlice & { custom: string } {
  const dto: JoinWorldFieldSlice & { custom: string } = {
    joinWorldId: "",
    instanceId: "",
    instanceType: "",
    instanceRegion: "",
    instanceOwnerId: "",
    groupAccessType: "",
    custom: "",
  };
  const tokens = helpers.tokenizeLaunchArgs(args);
  const customParts: string[] = [];
  for (let i = 0; i < tokens.length; i++) {
    const tok = tokens[i];
    if (tok === "-no-vr" || tok === "--no-vr" || tok.startsWith("--fps=")) {
      continue;
    }
    if (helpers.isLaunchURLToken(tok)) {
      let parsed: JoinWorldFieldSlice | null = null;
      try {
        parsed = helpers.parseLaunchJoinInput(tok);
      } catch {
        // Malformed launch URLs remain in custom args.
      }
      if (parsed) {
        Object.assign(dto, parsed);
      } else if (!dto.joinWorldId.trim()) {
        customParts.push(tok);
      }
    } else {
      customParts.push(tok);
    }
  }
  dto.custom = customParts.join(" ").trim();
  return dto;
}

describe("launch join world Go <-> E2E mock-wails shared contract", () => {
  // Run the serialized function source in a clean VM so browser init-script
  // injection cannot silently rely on module-scoped closures or TS syntax.
  const helpers = createBrowserEvaluatedHelpers();

  describe("parseLaunchJoinInput", () => {
    for (const tc of contract.parseInputCases) {
      it(tc.name, () => {
        if (tc.wantOk) {
          expect(helpers.parseLaunchJoinInput(tc.raw)).toEqual(tc.want);
        } else {
          expect(() => helpers.parseLaunchJoinInput(tc.raw)).toThrow();
        }
      });
    }
  });

  describe("validateLaunchJoinFields", () => {
    for (const tc of contract.validateCases) {
      it(tc.name, () => {
        const err = helpers.validateLaunchJoinFields(tc.input);
        if (tc.wantValid) {
          expect(err).toBeNull();
        } else {
          expect(err).not.toBeNull();
        }
      });
    }
  });

  describe("buildLaunchJoinURL", () => {
    for (const tc of contract.buildUrlCases) {
      it(tc.name, () => {
        const url = helpers.buildLaunchJoinURL(tc.input);
        if (tc.wantOk) {
          expect(url).toBe(tc.wantUrl);
        } else {
          expect(url).toBe("");
        }
      });
    }
  });

  describe("parseArgs", () => {
    for (const tc of contract.parseArgsCases) {
      it(tc.name, () => {
        const parsed = parseLaunchArgsSubset(helpers, tc.args);
        expect({
          joinWorldId: parsed.joinWorldId,
          instanceId: parsed.instanceId,
          instanceType: parsed.instanceType,
          instanceRegion: parsed.instanceRegion,
          instanceOwnerId: parsed.instanceOwnerId,
          groupAccessType: parsed.groupAccessType,
        }).toEqual(tc.want);
        expect(parsed.custom).toBe(tc.wantCustom);
      });
    }
  });

  it("ensures mock-wails.ts delegates launch-join logic to launch-join-mock", () => {
    const mockWailsPath = path.resolve(
      __dirname,
      "../../../e2e/fixtures/mock-wails.ts",
    );
    const src = readFileSync(mockWailsPath, "utf8");
    expect(src).toContain(
      'import { createLaunchJoinMockHelpers } from "./launch-join-mock"',
    );
    expect(src).toContain("createLaunchJoinMockHelpers.toString()");
    expect(src).toContain("launchJoinHelpers.parseLaunchJoinInput");
    expect(src).toContain("launchJoinHelpers.validateLaunchJoinFields");
    expect(src).toContain("launchJoinHelpers.buildLaunchJoinURL");
  });

  it("keeps launcherJoinWorld.ts ID regexes aligned with contract IDs", () => {
    expect(
      VRC_WORLD_ID_PATTERN.test("wrld_11111111-2222-3333-4444-555555555555"),
    ).toBe(true);
    expect(
      VRC_WORLD_ID_PATTERN.test("wrld_------------------------------------"),
    ).toBe(false);
    expect(
      VRC_USER_ID_PATTERN.test("usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
    ).toBe(true);
    expect(
      VRC_GROUP_ID_PATTERN.test("grp_11111111-2222-3333-4444-555555555555"),
    ).toBe(true);
    expect(VRC_INSTANCE_SHORT_PATTERN.test("room_1")).toBe(true);
    expect(VRC_INSTANCE_SHORT_PATTERN.test("-bad")).toBe(false);
  });
});
