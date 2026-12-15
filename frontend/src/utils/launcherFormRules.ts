import type { FormRules } from "element-plus";
import {
  integerMinRule,
  integerRangeRule,
  joinWorldOwnerIdRule,
  optionalLaunchArgLineRule,
  optionalVrcInstanceShortRule,
  optionalVrcWorldIdRule,
  requiredTrimmedRule,
  type FormRuleTranslator,
} from "./elFormRules";
import type { LauncherFormModel } from "../composables/useLauncherFormModel";
import type { ValueOptionsEnabled } from "./launcherProfileEdits";
import type { ResolutionPreset } from "./launcherResolutionPresets";
import { VRCHAT_LAUNCHER_SCREEN_RES } from "./vrchatResolutionLimits";

/**
 * Launcher の el-form rules。有効なオプションのフィールドだけ検証ルールを載せる
 * （解像度は手動設定のときのみ）。
 */
export function buildLauncherFormRules(
  t: FormRuleTranslator,
  valueOptionsEnabled: ValueOptionsEnabled,
  resolutionPreset: ResolutionPreset,
  formModel?: LauncherFormModel,
): FormRules {
  const rules: FormRules = {
    name: [requiredTrimmedRule(t)],
    custom: [optionalLaunchArgLineRule(t)],
    joinWorldId: [optionalVrcWorldIdRule(t)],
    instanceId: [optionalVrcInstanceShortRule(t)],
  };
  if (formModel) {
    rules.instanceOwnerId = [
      joinWorldOwnerIdRule(
        t,
        () => formModel.instanceType,
        () => formModel.joinWorldId,
      ),
    ];
  }
  if (valueOptionsEnabled.resolution && resolutionPreset === "custom") {
    rules.screenWidth = [
      integerRangeRule(
        VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MIN,
        VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MAX,
        t,
      ),
    ];
    rules.screenHeight = [
      integerRangeRule(
        VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MIN,
        VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MAX,
        t,
      ),
    ];
  }
  if (valueOptionsEnabled.monitor) {
    rules.monitor = [integerMinRule(1, t)];
  }
  if (valueOptionsEnabled.fps) {
    rules.fps = [integerMinRule(1, t)];
  }
  if (valueOptionsEnabled.osc) {
    rules.osc = [optionalLaunchArgLineRule(t)];
  }
  if (valueOptionsEnabled.midi) {
    rules.midi = [optionalLaunchArgLineRule(t)];
  }
  if (valueOptionsEnabled.ignoreTrackers) {
    rules.ignoreTrackers = [optionalLaunchArgLineRule(t)];
  }
  return rules;
}
