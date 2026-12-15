import { type LaunchArgsParsedDTO, PRIORITY_OMIT } from "../wails/app";
import { sanitizeJoinWorldFields } from "./launcherJoinWorld";
import {
  IK_CALIBRATION_RANGE_DEFAULT,
  IK_CUSTOM_ARM_RATIO_DEFAULT,
  type ValueOptionsEnabled,
} from "./launcherProfileEdits";

/** 未選択・未設定の起動引数 GUI 状態（新規編集の初期値）。 */
export function defaultLaunchArgs(): LaunchArgsParsedDTO {
  return {
    noVr: false,
    screenMode: "",
    screenWidth: 0,
    screenHeight: 0,
    fps: 90,
    skipRegistry: false,
    processPriority: PRIORITY_OMIT,
    mainThreadPriority: PRIORITY_OMIT,
    monitor: 0,
    profile: -1,
    enableDebugGui: false,
    enableSDKLogLevels: false,
    enableUdonDebugLogging: false,
    midi: "",
    watchWorlds: false,
    watchAvatars: false,
    ignoreTrackers: "",
    videoDecoding: "",
    disableAMDStutterWorkaround: false,
    osc: "",
    affinity: "",
    enforceWorldServerChecks: false,
    customArmRatio: 0,
    disableShoulderTracking: false,
    enableIkDebugLogging: false,
    calibrationRange: 0,
    freezeTrackingOnDisconnect: false,
    custom: "",
    joinWorldId: "",
    instanceId: "",
    instanceType: "",
    instanceRegion: "",
    instanceOwnerId: "",
    groupAccessType: "",
  };
}

/**
 * 保存・起動時に GUI 状態を正規化する。
 * 不正な数値は省略値（または IK の公式既定値）へ戻し、オフのオプションの値は落とす。
 */
export function sanitizeLaunchArgs(
  a: LaunchArgsParsedDTO,
  valueOptionsEnabled: ValueOptionsEnabled,
): LaunchArgsParsedDTO {
  const pp = Number(a.processPriority);
  const mtp = Number(a.mainThreadPriority);
  const profile = Number(a.profile);
  let customArmRatio = Number(a.customArmRatio);
  let calibrationRange = Number(a.calibrationRange);
  if (valueOptionsEnabled.customArmRatio) {
    if (!Number.isFinite(customArmRatio) || !(customArmRatio > 0))
      customArmRatio = IK_CUSTOM_ARM_RATIO_DEFAULT;
  } else {
    customArmRatio = 0;
  }
  if (valueOptionsEnabled.calibrationRange) {
    if (!Number.isFinite(calibrationRange) || !(calibrationRange > 0))
      calibrationRange = IK_CALIBRATION_RANGE_DEFAULT;
  } else {
    calibrationRange = 0;
  }
  const base = {
    ...a,
    screenWidth: Math.max(0, Number(a.screenWidth) || 0),
    screenHeight: Math.max(0, Number(a.screenHeight) || 0),
    fps: Math.max(0, Number(a.fps) || 0),
    processPriority:
      Number.isInteger(pp) && pp >= -2 && pp <= 2 ? pp : PRIORITY_OMIT,
    mainThreadPriority:
      Number.isInteger(mtp) && mtp >= -2 && mtp <= 2 ? mtp : PRIORITY_OMIT,
    monitor: Math.max(0, Math.floor(Number(a.monitor) || 0)),
    profile: Number.isInteger(profile) && profile >= 0 ? profile : -1,
    customArmRatio,
    calibrationRange,
    disableShoulderTracking: !!a.disableShoulderTracking,
    enableIkDebugLogging: !!a.enableIkDebugLogging,
    freezeTrackingOnDisconnect: !!a.freezeTrackingOnDisconnect,
  };
  if (!valueOptionsEnabled.resolution) {
    base.screenWidth = 0;
    base.screenHeight = 0;
  }
  if (!valueOptionsEnabled.monitor) base.monitor = 0;
  if (!valueOptionsEnabled.fps) base.fps = 0;
  if (!valueOptionsEnabled.processPriority)
    base.processPriority = PRIORITY_OMIT;
  if (!valueOptionsEnabled.mainThreadPriority)
    base.mainThreadPriority = PRIORITY_OMIT;
  if (!valueOptionsEnabled.profile) base.profile = -1;
  if (!valueOptionsEnabled.midi) base.midi = "";
  if (!valueOptionsEnabled.ignoreTrackers) base.ignoreTrackers = "";
  if (!valueOptionsEnabled.osc) base.osc = "";
  if (!valueOptionsEnabled.affinity) base.affinity = "";
  return sanitizeJoinWorldFields(base);
}
