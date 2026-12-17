import { reactive, type Component } from "vue";
import { mount } from "@vue/test-utils";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import type { LaunchArgsParsedDTO } from "../../wails/app";
import { defaultLaunchArgs } from "../../utils/launcherLaunchArgs";
import {
  defaultValueOptionsEnabled,
  type ValueOptionsEnabled,
} from "../../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../../utils/launcherResolutionPresets";

export interface LauncherOptionTestModels {
  launchArgs?: Partial<LaunchArgsParsedDTO>;
  valueOptionsEnabled?: Partial<ValueOptionsEnabled>;
  launcherFormModel?: Partial<LauncherFormModel>;
  resolutionPreset?: ResolutionPreset;
}

/** 起動引数オプション部品を、編集状態のスライスを渡してマウントする。 */
export function mountLauncherOptions(
  component: Component,
  models: LauncherOptionTestModels = {},
) {
  const launchArgs = reactive({ ...defaultLaunchArgs(), ...models.launchArgs });
  const valueOptionsEnabled = reactive({
    ...defaultValueOptionsEnabled(),
    ...models.valueOptionsEnabled,
  });
  const launcherFormModel = reactive<LauncherFormModel>({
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
    ...models.launcherFormModel,
  });
  // 部品が宣言している model だけを props として渡す（未宣言だとフラグメント root に落ちて警告になる）
  const allProps = {
    launchArgs,
    valueOptionsEnabled,
    launcherFormModel,
    resolutionPreset: models.resolutionPreset ?? "FHD",
  };
  const declared = Object.keys(
    (component as { props?: Record<string, unknown> }).props ?? {},
  );
  const wrapper = mount(component, {
    props: Object.fromEntries(
      Object.entries(allProps).filter(([key]) => declared.includes(key)),
    ),
  });
  return { wrapper, launchArgs, valueOptionsEnabled, launcherFormModel };
}
