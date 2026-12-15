import { h, reactive, ref, type Component } from "vue";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import type { LaunchArgsParsedDTO } from "../../wails/app";
import { defaultLaunchArgs } from "../../utils/launcherLaunchArgs";
import {
  defaultValueOptionsEnabled,
  type ValueOptionsEnabled,
} from "../../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../../utils/launcherResolutionPresets";

export interface LauncherOptionsStoryState {
  launchArgs?: Partial<LaunchArgsParsedDTO>;
  valueOptionsEnabled?: Partial<ValueOptionsEnabled>;
  resolutionPreset?: ResolutionPreset;
}

/**
 * 起動引数オプション部品の story 用の args 既定値。
 * これらの部品は story 側の `renderLauncherOptions` で描画するため、
 * この値は required な model の型要件を満たすためだけに使われる（描画には使われない）。
 */
export function launcherOptionsStoryArgs() {
  return {
    launchArgs: defaultLaunchArgs(),
    valueOptionsEnabled: defaultValueOptionsEnabled(),
    launcherFormModel: emptyLauncherFormModel(),
    resolutionPreset: "FHD" as ResolutionPreset,
    profileKey: "story-profile-1",
  };
}

function emptyLauncherFormModel(): LauncherFormModel {
  return {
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
}

/**
 * 起動引数オプション部品を、アプリと同じく reactive な編集状態のスライスを渡して描画する render 関数。
 * Storybook の args をそのまま渡すとオブジェクトが reactive にならず、チェック操作が表示に反映されない。
 * 部品が宣言している props / model だけを渡す（未宣言だとフラグメント root に落ちて警告になる）。
 */
export function renderLauncherOptions(
  component: Component,
  state: LauncherOptionsStoryState = {},
  extraProps: Record<string, unknown> = {},
) {
  const launchArgs = reactive({ ...defaultLaunchArgs(), ...state.launchArgs });
  const valueOptionsEnabled = reactive({
    ...defaultValueOptionsEnabled(),
    ...state.valueOptionsEnabled,
  });
  const launcherFormModel = reactive<LauncherFormModel>({
    ...emptyLauncherFormModel(),
    screenWidth: launchArgs.screenWidth,
    screenHeight: launchArgs.screenHeight,
    monitor: launchArgs.monitor,
    fps: launchArgs.fps,
    osc: launchArgs.osc,
    midi: launchArgs.midi,
    ignoreTrackers: launchArgs.ignoreTrackers,
  });
  const resolutionPreset = ref<ResolutionPreset>(
    state.resolutionPreset ?? "FHD",
  );
  const declared = Object.keys(
    (component as { props?: Record<string, unknown> }).props ?? {},
  );
  const componentProps = Object.fromEntries(
    Object.entries({
      launchArgs,
      valueOptionsEnabled,
      launcherFormModel,
      resolutionPreset,
      ...extraProps,
    }).filter(([key]) => declared.includes(key)),
  );
  return () => h(component, componentProps);
}
