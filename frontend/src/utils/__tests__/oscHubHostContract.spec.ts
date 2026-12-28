import { readFileSync } from "node:fs";
import path from "node:path";
import vm from "node:vm";
import { describe, expect, it } from "vitest";
import {
  createOscHubHostMockHelpers,
  type OscHubHostMockHelpers,
} from "../../../e2e/fixtures/osc-hub-host-mock";

interface OscHubHostContract {
  hostCases: Array<{
    name: string;
    host: string;
    wantValid: boolean;
    wantLoopback: boolean;
  }>;
}

const contractPath = path.resolve(
  __dirname,
  "../../../../contracts/osc_hub_host.json",
);
const contract: OscHubHostContract = JSON.parse(
  readFileSync(contractPath, "utf8"),
);

function createBrowserEvaluatedHelpers(): OscHubHostMockHelpers {
  const script = `(${createOscHubHostMockHelpers.toString()})()`;
  return vm.runInNewContext(script, {}) as OscHubHostMockHelpers;
}

describe("OSC hub host Go <-> E2E/Storybook mock shared contract", () => {
  // Run the serialized function source in a clean VM so browser init-script
  // injection cannot silently rely on module-scoped closures or TS syntax.
  const helpers = createBrowserEvaluatedHelpers();

  describe("oscHubHostIsValid", () => {
    for (const tc of contract.hostCases) {
      it(tc.name, () => {
        expect(helpers.oscHubHostIsValid(tc.host)).toBe(tc.wantValid);
      });
    }
  });

  describe("oscHubHostIsLoopback", () => {
    for (const tc of contract.hostCases) {
      it(tc.name, () => {
        expect(helpers.oscHubHostIsLoopback(tc.host)).toBe(tc.wantLoopback);
      });
    }
  });

  it("ensures mock-wails.ts delegates OSC hub host checks to osc-hub-host-mock", () => {
    const mockWailsPath = path.resolve(
      __dirname,
      "../../../e2e/fixtures/mock-wails.ts",
    );
    const src = readFileSync(mockWailsPath, "utf8");
    expect(src).toContain(
      'import { createOscHubHostMockHelpers } from "./osc-hub-host-mock"',
    );
    expect(src).toContain("createOscHubHostMockHelpers.toString()");
    expect(src).toContain("oscHubHostHelpers.oscHubHostIsValid");
    expect(src).toContain("oscHubHostHelpers.oscHubHostIsLoopback");
  });

  it("ensures OscHubView.stories.ts delegates OSC hub host checks to osc-hub-host-mock", () => {
    const storyPath = path.resolve(
      __dirname,
      "../../views/OscHubView.stories.ts",
    );
    const src = readFileSync(storyPath, "utf8");
    expect(src).toContain(
      'import { createOscHubHostMockHelpers } from "../../e2e/fixtures/osc-hub-host-mock"',
    );
    expect(src).toContain("oscHubHostHelpers.oscHubHostIsValid");
    expect(src).toContain("oscHubHostHelpers.oscHubHostIsLoopback");
  });
});
