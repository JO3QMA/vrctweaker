import { describe, it, expect } from "vitest";
import type { FormRules } from "element-plus";
import { defaultValueOptionsEnabled } from "./launcherProfileEdits";
import { buildLauncherFormRules } from "./launcherFormRules";

type ValidatorLike = (
  rule: unknown,
  value: unknown,
  callback: (error?: Error) => void,
) => unknown;

/** ルールの validator を実行し、エラーメッセージ（成功時は null）を返す。 */
function runRule(rule: FormRules[string] | undefined, value: unknown) {
  expect(rule).toBeDefined();
  const item = Array.isArray(rule) ? rule[0] : rule;
  const validator = (item as { validator?: ValidatorLike }).validator;
  expect(validator).toBeDefined();
  return new Promise<string | null>((resolve) => {
    void validator!({}, value, (error?: Error) =>
      resolve(error?.message ?? null),
    );
  });
}

const keyAsMessage = (key: string, params?: Record<string, string>) =>
  params ? `${key}:${JSON.stringify(params)}` : key;

const emptyFormModel = {
  name: "",
  custom: "",
  joinWorldId: "",
  instanceId: "",
  instanceType: "",
  instanceRegion: "",
  instanceOwnerId: "",
  groupAccessType: "",
  screenWidth: 0,
  screenHeight: 0,
  monitor: 0,
  fps: 0,
  osc: "",
  midi: "",
  ignoreTrackers: "",
};

const allEnabled = {
  ...defaultValueOptionsEnabled(),
  resolution: true,
  monitor: true,
  fps: true,
  osc: true,
  midi: true,
  ignoreTrackers: true,
};

describe("launcherFormRules", () => {
  it("always validates the profile name and custom args", () => {
    const rules: FormRules = buildLauncherFormRules(
      keyAsMessage,
      defaultValueOptionsEnabled(),
      "custom",
      emptyFormModel,
    );
    expect(Object.keys(rules).sort()).toEqual([
      "custom",
      "instanceId",
      "instanceOwnerId",
      "joinWorldId",
      "name",
    ]);
  });

  it("adds resolution rules only when enabled with the manual preset", () => {
    const enabled = { ...defaultValueOptionsEnabled(), resolution: true };
    expect(
      buildLauncherFormRules(keyAsMessage, enabled, "FHD", emptyFormModel)
        .screenWidth,
    ).toBeUndefined();
    expect(
      buildLauncherFormRules(keyAsMessage, enabled, "custom", emptyFormModel)
        .screenWidth,
    ).toBeDefined();
    expect(
      buildLauncherFormRules(keyAsMessage, enabled, "custom", emptyFormModel)
        .screenHeight,
    ).toBeDefined();
  });

  it("adds value rules only for enabled options", () => {
    const rules = buildLauncherFormRules(
      keyAsMessage,
      allEnabled,
      "FHD",
      emptyFormModel,
    );
    expect(Object.keys(rules).sort()).toEqual([
      "custom",
      "fps",
      "ignoreTrackers",
      "instanceId",
      "instanceOwnerId",
      "joinWorldId",
      "midi",
      "monitor",
      "name",
      "osc",
    ]);
  });

  it("rejects a blank profile name", async () => {
    const rules = buildLauncherFormRules(
      keyAsMessage,
      defaultValueOptionsEnabled(),
      "custom",
      emptyFormModel,
    );
    expect(await runRule(rules.name, "   ")).toBe("formValidation.required");
    expect(await runRule(rules.name, "Default")).toBeNull();
  });

  it("reports the resolution range with its bounds", async () => {
    const rules = buildLauncherFormRules(
      keyAsMessage,
      { ...defaultValueOptionsEnabled(), resolution: true },
      "custom",
      emptyFormModel,
    );
    expect(await runRule(rules.screenWidth, 1279)).toBe(
      'formValidation.integerRange:{"min":"1280","max":"7680"}',
    );
    expect(await runRule(rules.screenHeight, 4321)).toBe(
      'formValidation.integerRange:{"min":"720","max":"4320"}',
    );
    expect(await runRule(rules.screenWidth, 1920)).toBeNull();
  });

  it("requires a positive integer for monitor and fps", async () => {
    const rules = buildLauncherFormRules(
      keyAsMessage,
      allEnabled,
      "custom",
      emptyFormModel,
    );
    expect(await runRule(rules.monitor, 0)).toBe(
      'formValidation.integerMin:{"min":"1"}',
    );
    expect(await runRule(rules.fps, 1.5)).toBe(
      "formValidation.integerRequired",
    );
    expect(await runRule(rules.monitor, 2)).toBeNull();
  });

  it("rejects line breaks in optional launch argument fields", async () => {
    const rules = buildLauncherFormRules(
      keyAsMessage,
      allEnabled,
      "custom",
      emptyFormModel,
    );
    expect(await runRule(rules.custom, "a\nb")).toBe(
      "formValidation.launchArgInvalid",
    );
    for (const field of ["osc", "midi", "ignoreTrackers"] as const) {
      expect(await runRule(rules[field], "")).toBeNull();
      expect(await runRule(rules[field], "x\r\ny")).toBe(
        "formValidation.launchArgInvalid",
      );
    }
  });
});
