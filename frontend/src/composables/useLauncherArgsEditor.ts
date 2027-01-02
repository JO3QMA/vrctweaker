import { nextTick, reactive, ref, type Ref } from "vue";
import { useI18n } from "vue-i18n";
import type { FormInstance } from "element-plus";
import {
  allCoresAllowedMask,
  affinitySelectionI18nKey,
  formatAffinityHex,
  parseAffinityHex,
} from "../utils/affinityMask";
import { resolveLogicalProcessorCount } from "../utils/affinityProcessorCount";
import { revalidateElFormField, validateElForm } from "../utils/elFormValidate";
import { defaultLaunchArgs } from "../utils/launcherLaunchArgs";
import { App } from "../wails/app";
import {
  IK_CALIBRATION_RANGE_DEFAULT,
  IK_CUSTOM_ARM_RATIO_DEFAULT,
  defaultValueOptionsEnabled,
  hasAdvancedLaunchOptionsEnabled,
  syncValueOptionsEnabled,
  type ValueOptionsEnabled,
} from "../utils/launcherProfileEdits";
import {
  LAUNCHER_RESOLUTION_PRESETS,
  detectResolutionPreset,
  type ResolutionPreset,
} from "../utils/launcherResolutionPresets";
import { normalizeResolutionDimension } from "../utils/resolutionInput";
import { formatError } from "../utils/formatError";
import { showToast } from "../utils/showToast";
import {
  PRIORITY_OMIT,
  type LaunchArgsParsedDTO,
  type LaunchProfileDTO,
} from "../wails/app";
import { useLauncherFormModel } from "./useLauncherFormModel";

export interface UseLauncherArgsEditorOptions {
  selected: Ref<LaunchProfileDTO | null>;
  /** 起動引数を含む `el-form` の ref。幅・高さの再検証と保存・起動前の検証に使う。 */
  formRef: Ref<FormInstance | undefined>;
}

/**
 * 選択中 Launch profile の起動引数を編集するための GUI 状態。
 * 保存に使う `launchArgs`、各オプションの有効チェック、解像度プリセット、
 * 「すべてのオプション」の開閉状態と、それらを変更するアクションをまとめる。
 */
export function useLauncherArgsEditor(options: UseLauncherArgsEditorOptions) {
  const { t } = useI18n();

  const launchArgs = ref<LaunchArgsParsedDTO>(defaultLaunchArgs());
  const valueOptionsEnabled = reactive<ValueOptionsEnabled>(
    defaultValueOptionsEnabled(),
  );
  const resolutionPreset = ref<ResolutionPreset>("FHD");
  const form = useLauncherFormModel({
    selected: options.selected,
    launchArgs,
    valueOptionsEnabled,
    resolutionPreset,
  });
  const advancedCollapseActive = ref<string[]>([]);
  const affinityInitPending = ref(false);

  // --- 解像度 ---

  function syncResolutionPresetFromArgs() {
    if (!valueOptionsEnabled.resolution) return;
    resolutionPreset.value = detectResolutionPreset(
      launchArgs.value.screenWidth,
      launchArgs.value.screenHeight,
    );
  }

  function onScreenWidthChange(value: number | undefined) {
    form.model.screenWidth = normalizeResolutionDimension(value);
    revalidateElFormField(options.formRef.value, "screenWidth");
  }

  function onScreenHeightChange(value: number | undefined) {
    form.model.screenHeight = normalizeResolutionDimension(value);
    revalidateElFormField(options.formRef.value, "screenHeight");
  }

  function applyResolutionPreset() {
    const preset = LAUNCHER_RESOLUTION_PRESETS[resolutionPreset.value];
    if (preset) {
      launchArgs.value.screenWidth = preset.width;
      launchArgs.value.screenHeight = preset.height;
      form.model.screenWidth = preset.width;
      form.model.screenHeight = preset.height;
    }
    void nextTick(() => {
      options.formRef.value?.clearValidate(["screenWidth", "screenHeight"]);
    });
  }

  function onResolutionEnabledChange() {
    if (valueOptionsEnabled.resolution) {
      if (
        launchArgs.value.screenWidth <= 0 &&
        launchArgs.value.screenHeight <= 0
      ) {
        launchArgs.value.screenWidth = 1920;
        launchArgs.value.screenHeight = 1080;
      }
      if (launchArgs.value.screenHeight <= 0) {
        launchArgs.value.screenHeight = 1080;
      }
      syncResolutionPresetFromArgs();
    } else {
      launchArgs.value.screenWidth = 0;
      launchArgs.value.screenHeight = 0;
    }
  }

  // --- 値付きオプションの有効チェック ---

  function onMonitorEnabledChange() {
    if (!valueOptionsEnabled.monitor) launchArgs.value.monitor = 0;
    else if (launchArgs.value.monitor < 1) launchArgs.value.monitor = 1;
  }

  function onFpsEnabledChange() {
    if (!valueOptionsEnabled.fps) launchArgs.value.fps = 0;
    else if (launchArgs.value.fps <= 0) launchArgs.value.fps = 90;
  }

  function onProcessPriorityEnabledChange() {
    if (!valueOptionsEnabled.processPriority)
      launchArgs.value.processPriority = PRIORITY_OMIT;
    else if (launchArgs.value.processPriority === PRIORITY_OMIT)
      launchArgs.value.processPriority = 0;
  }

  function onMainThreadPriorityEnabledChange() {
    if (!valueOptionsEnabled.mainThreadPriority)
      launchArgs.value.mainThreadPriority = PRIORITY_OMIT;
    else if (launchArgs.value.mainThreadPriority === PRIORITY_OMIT)
      launchArgs.value.mainThreadPriority = 0;
  }

  function onProfileEnabledChange() {
    if (!valueOptionsEnabled.profile) launchArgs.value.profile = -1;
    else if (launchArgs.value.profile < 0) launchArgs.value.profile = 0;
  }

  function onMidiEnabledChange() {
    if (!valueOptionsEnabled.midi) launchArgs.value.midi = "";
  }

  function onIgnoreTrackersEnabledChange() {
    if (!valueOptionsEnabled.ignoreTrackers)
      launchArgs.value.ignoreTrackers = "";
  }

  function onOscEnabledChange() {
    if (!valueOptionsEnabled.osc) launchArgs.value.osc = "";
  }

  function onCustomArmRatioEnabledChange() {
    if (!valueOptionsEnabled.customArmRatio)
      launchArgs.value.customArmRatio = 0;
    else if (!(launchArgs.value.customArmRatio > 0))
      launchArgs.value.customArmRatio = IK_CUSTOM_ARM_RATIO_DEFAULT;
  }

  function onCalibrationRangeEnabledChange() {
    if (!valueOptionsEnabled.calibrationRange)
      launchArgs.value.calibrationRange = 0;
    else if (!(launchArgs.value.calibrationRange > 0))
      launchArgs.value.calibrationRange = IK_CALIBRATION_RANGE_DEFAULT;
  }

  // --- スレッドアフィニティ ---

  /** 有効にしたときの初期マスク（全コア許可）は論理プロセッサ数の取得後に埋める。 */
  async function onAffinityEnabledChange() {
    if (!valueOptionsEnabled.affinity) {
      affinityInitPending.value = false;
      launchArgs.value.affinity = "";
      return;
    }
    if (launchArgs.value.affinity.trim() !== "") {
      return;
    }
    affinityInitPending.value = true;
    try {
      const idBefore = options.selected.value?.id;
      const n = await resolveLogicalProcessorCount();
      if (!valueOptionsEnabled.affinity) return;
      if (options.selected.value?.id !== idBefore) return;
      if (launchArgs.value.affinity.trim() !== "") return;
      launchArgs.value.affinity = formatAffinityHex(allCoresAllowedMask(n));
    } finally {
      affinityInitPending.value = false;
    }
  }

  /** 保存・起動を妨げるアフィニティの不正があるかどうか（ある場合はトーストで示す）。 */
  async function affinityBlocksLaunch(): Promise<boolean> {
    if (!valueOptionsEnabled.affinity) {
      return false;
    }
    if (launchArgs.value.affinity.trim() === "") {
      if (affinityInitPending.value) {
        return false;
      }
      const n = await resolveLogicalProcessorCount();
      const key = affinitySelectionI18nKey(0n, n);
      if (key) {
        showToast.error(t(key));
        return true;
      }
      return false;
    }
    const parsed = parseAffinityHex(launchArgs.value.affinity);
    if (!parsed.ok) {
      showToast.error(t("launcher.affinityErrInvalid"));
      return true;
    }
    const n = await resolveLogicalProcessorCount();
    const key = affinitySelectionI18nKey(parsed.mask, n);
    if (key) {
      showToast.error(t(key));
      return true;
    }
    return false;
  }

  // --- 読み込み・リセット ---

  function syncValueOptionsFromLaunchArgs() {
    Object.assign(
      valueOptionsEnabled,
      syncValueOptionsEnabled(launchArgs.value),
    );
  }

  function syncAdvancedCollapseOpenState() {
    advancedCollapseActive.value = hasAdvancedLaunchOptionsEnabled(
      launchArgs.value,
      valueOptionsEnabled,
    )
      ? ["advanced"]
      : [];
  }

  /** バックエンドの parse 結果をエディタへ読み込む。 */
  function loadLaunchArgs(parsed: LaunchArgsParsedDTO) {
    launchArgs.value = parsed;
    syncValueOptionsFromLaunchArgs();
    syncResolutionPresetFromArgs();
    syncAdvancedCollapseOpenState();
  }

  /** 選択がなくなったときに起動引数を初期状態へ戻す。 */
  function resetLaunchArgs() {
    launchArgs.value = defaultLaunchArgs();
    Object.assign(valueOptionsEnabled, defaultValueOptionsEnabled());
  }

  function hasInvalidFieldInAdvancedCollapse(): boolean {
    const fields = options.formRef.value?.fields ?? [];
    return fields.some((field) => {
      if (field.validateState !== "error") return false;
      const el = field.$el as HTMLElement | undefined;
      return Boolean(el?.closest(".args-collapse"));
    });
  }

  function cssTransitionDurationMs(value: string): number {
    return value.split(",").reduce((max, part) => {
      const token = part.trim();
      const amount = Number.parseFloat(token);
      if (!Number.isFinite(amount)) return max;
      const ms = token.endsWith("ms") ? amount : amount * 1000;
      return Math.max(max, ms);
    }, 0);
  }

  function waitForAnimationFrame(): Promise<void> {
    return new Promise((resolve) => {
      if (typeof requestAnimationFrame !== "function") {
        resolve();
        return;
      }
      requestAnimationFrame(() => resolve());
    });
  }

  async function waitForAdvancedCollapseTransition(): Promise<void> {
    await nextTick();
    if (typeof document === "undefined") return;
    const wrap = document.querySelector<HTMLElement>(
      ".args-collapse .el-collapse-item__wrap",
    );
    if (!wrap) return;
    // Element Plus は enter-active 付与後に max-height を遷移する
    let durationMs = cssTransitionDurationMs(
      getComputedStyle(wrap).transitionDuration,
    );
    if (durationMs <= 0) {
      await waitForAnimationFrame();
      durationMs = cssTransitionDurationMs(
        getComputedStyle(wrap).transitionDuration,
      );
    }
    if (durationMs <= 0) return;
    await new Promise<void>((resolve) => {
      let settled = false;
      const finish = () => {
        if (settled) return;
        settled = true;
        wrap.removeEventListener("transitionend", onEnd);
        window.clearTimeout(timer);
        resolve();
      };
      const onEnd = (event: TransitionEvent) => {
        if (event.target !== wrap) return;
        if (
          event.propertyName &&
          event.propertyName !== "max-height" &&
          event.propertyName !== "height"
        ) {
          return;
        }
        finish();
      };
      const timer = window.setTimeout(finish, Math.ceil(durationMs) + 50);
      wrap.addEventListener("transitionend", onEnd);
    });
    await nextTick();
  }

  /**
   * 保存・起動の共通前処理。フォームを検証し、名前をトリムし、アフィニティを確認してから
   * フォームの編集値を launchArgs へ反映する。続行できるときに true を返す。
   */
  async function validateAndApplyEdits(): Promise<boolean> {
    if (!options.selected.value) return false;
    if (!(await validateElForm(options.formRef.value))) {
      // 閉じたアコーディオン内の項目エラーだけ、展開完了後に再検証する
      if (
        !advancedCollapseActive.value.includes("advanced") &&
        hasInvalidFieldInAdvancedCollapse()
      ) {
        advancedCollapseActive.value = ["advanced"];
        await waitForAdvancedCollapseTransition();
        await validateElForm(options.formRef.value);
      }
      return false;
    }
    const trimmedName = form.model.name.trim();
    form.model.name = trimmedName;
    options.selected.value.name = trimmedName;
    if (await affinityBlocksLaunch()) return false;
    form.applyLauncherFormModelToLaunchArgs();
    try {
      await App.validateLaunchJoinFields(launchArgs.value);
    } catch (e) {
      showToast.error(formatError(e, t("launcher.joinWorldValidationError")));
      return false;
    }
    return true;
  }

  return {
    launchArgs,
    valueOptionsEnabled,
    resolutionPreset,
    form,
    advancedCollapseActive,
    affinityInitPending,
    onScreenWidthChange,
    onScreenHeightChange,
    applyResolutionPreset,
    onResolutionEnabledChange,
    onMonitorEnabledChange,
    onFpsEnabledChange,
    onProcessPriorityEnabledChange,
    onMainThreadPriorityEnabledChange,
    onProfileEnabledChange,
    onMidiEnabledChange,
    onIgnoreTrackersEnabledChange,
    onOscEnabledChange,
    onAffinityEnabledChange,
    onCustomArmRatioEnabledChange,
    onCalibrationRangeEnabledChange,
    affinityBlocksLaunch,
    loadLaunchArgs,
    resetLaunchArgs,
    validateAndApplyEdits,
  };
}
