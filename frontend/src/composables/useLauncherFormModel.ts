import { computed, reactive, watch, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import type { FormRules } from "element-plus";
import type { LaunchArgsParsedDTO, LaunchProfileDTO } from "../wails/app";
import { buildLauncherFormRules } from "../utils/launcherFormRules";
import type { ValueOptionsEnabled } from "../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../utils/launcherResolutionPresets";
import { normalizeResolutionDimension } from "../utils/resolutionInput";

/** `el-form` にバインドする Launcher 編集モデル（検証対象のフィールド）。 */
export interface LauncherFormModel {
  name: string;
  custom: string;
  joinWorldId: string;
  instanceId: string;
  instanceType: string;
  instanceRegion: string;
  instanceOwnerId: string;
  groupAccessType: string;
  screenWidth: number;
  screenHeight: number;
  monitor: number;
  fps: number;
  osc: string;
  midi: string;
  ignoreTrackers: string;
}

export interface LauncherFormModelSources {
  selected: Ref<LaunchProfileDTO | null>;
  launchArgs: Ref<LaunchArgsParsedDTO>;
  valueOptionsEnabled: ValueOptionsEnabled;
  resolutionPreset: Ref<ResolutionPreset>;
}

/**
 * Launcher の el-form モデルと、保存に使う `selected.name` / `launchArgs` を双方向に同期する。
 * 解像度など数値は el-input-number 由来で小数になり得るため、フォームはこのモデルにバインドし、
 * 保存・起動時に `applyLauncherFormModelToLaunchArgs()` で正規化して launchArgs へ反映する (#389)。
 */
export function useLauncherFormModel(sources: LauncherFormModelSources) {
  const { t } = useI18n();

  const model = reactive<LauncherFormModel>({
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
  });

  const rules = computed<FormRules>(() =>
    buildLauncherFormRules(
      t,
      sources.valueOptionsEnabled,
      sources.resolutionPreset.value,
      model,
    ),
  );

  let syncingLauncherFormFromSources = false;

  function syncLauncherFormModelFromSources() {
    syncingLauncherFormFromSources = true;
    try {
      const launchArgs = sources.launchArgs.value;
      model.name = sources.selected.value?.name ?? "";
      model.custom = launchArgs.custom ?? "";
      model.joinWorldId = launchArgs.joinWorldId ?? "";
      model.instanceId = launchArgs.instanceId ?? "";
      model.instanceType = launchArgs.instanceType ?? "";
      model.instanceRegion = launchArgs.instanceRegion ?? "";
      model.instanceOwnerId = launchArgs.instanceOwnerId ?? "";
      model.groupAccessType = launchArgs.groupAccessType ?? "";
      model.screenWidth = launchArgs.screenWidth;
      model.screenHeight = launchArgs.screenHeight;
      model.monitor = launchArgs.monitor;
      model.fps = launchArgs.fps;
      model.osc = launchArgs.osc ?? "";
      model.midi = launchArgs.midi ?? "";
      model.ignoreTrackers = launchArgs.ignoreTrackers ?? "";
    } finally {
      syncingLauncherFormFromSources = false;
    }
  }

  /** Persisted save/launch use launchArgs; resolution fields bind to the model (#389). */
  function applyLauncherFormModelToLaunchArgs() {
    if (!sources.selected.value) return;
    const launchArgs = sources.launchArgs.value;
    launchArgs.custom = model.custom ?? "";
    launchArgs.joinWorldId = model.joinWorldId ?? "";
    launchArgs.instanceId = model.instanceId ?? "";
    launchArgs.instanceType = model.instanceType ?? "";
    launchArgs.instanceRegion = model.instanceRegion ?? "";
    launchArgs.instanceOwnerId = model.instanceOwnerId ?? "";
    launchArgs.groupAccessType = model.groupAccessType ?? "";
    launchArgs.screenWidth = normalizeResolutionDimension(model.screenWidth);
    launchArgs.screenHeight = normalizeResolutionDimension(model.screenHeight);
    launchArgs.monitor = Math.max(0, Math.floor(Number(model.monitor) || 0));
    launchArgs.fps = Math.max(0, Number(model.fps) || 0);
    launchArgs.osc = model.osc ?? "";
    launchArgs.midi = model.midi ?? "";
    launchArgs.ignoreTrackers = model.ignoreTrackers ?? "";
  }

  // 作成時点で選択済みのときもモデルが選択内容と一致するよう、最初に 1 回同期する。
  syncLauncherFormModelFromSources();

  watch(() => sources.selected.value, syncLauncherFormModelFromSources, {
    deep: true,
    flush: "sync",
  });
  watch(sources.launchArgs, syncLauncherFormModelFromSources, {
    deep: true,
    flush: "sync",
  });
  watch(
    model,
    (m) => {
      if (syncingLauncherFormFromSources || !sources.selected.value) {
        return;
      }
      const launchArgs = sources.launchArgs.value;
      sources.selected.value.name = m.name;
      launchArgs.custom = m.custom;
      launchArgs.joinWorldId = m.joinWorldId;
      launchArgs.instanceId = m.instanceId;
      launchArgs.instanceType = m.instanceType;
      launchArgs.instanceRegion = m.instanceRegion;
      launchArgs.instanceOwnerId = m.instanceOwnerId;
      launchArgs.groupAccessType = m.groupAccessType;
      launchArgs.screenWidth = m.screenWidth;
      launchArgs.screenHeight = m.screenHeight;
      launchArgs.monitor = m.monitor;
      launchArgs.fps = m.fps;
      launchArgs.osc = m.osc;
      launchArgs.midi = m.midi;
      launchArgs.ignoreTrackers = m.ignoreTrackers;
    },
    { deep: true, flush: "sync" },
  );

  return {
    model,
    rules,
    syncLauncherFormModelFromSources,
    applyLauncherFormModelToLaunchArgs,
  };
}
