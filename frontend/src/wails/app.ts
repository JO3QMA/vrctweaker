// Wails app bindings - calls Go backend methods
// When running in Wails, window.go.wailsapp.App is injected

import type {
  activity,
  automation,
  launcher,
  oschub,
  statuspage,
  usecase,
  wailsapp,
} from "../../wailsjs/go/models";
import type * as WailsApp from "../../wailsjs/go/wailsapp/App";
import { DEFAULT_LOGICAL_PROCESSOR_COUNT } from "../utils/affinityMask";
import {
  WORLD_METADATA_STATUS,
  type WorldMetadataStatus,
} from "./worldMetadataStatus";
import {
  SELF_PROFILE_UPDATE_OUTCOME,
  type SelfProfileUpdateOutcome,
} from "./selfProfileUpdateOutcome";

export type { WorldMetadataStatus, SelfProfileUpdateOutcome };
export { WORLD_METADATA_STATUS, SELF_PROFILE_UPDATE_OUTCOME };

/** Data fields only (wailsjs model classes may include convertValues). */
type WailsDTO<T> = Omit<T, "convertValues">;

export type LaunchProfileDTO = WailsDTO<wailsapp.LaunchProfileDTO>;
export type DashboardRejoinDTO = WailsDTO<wailsapp.DashboardRejoinDTO>;
export type DashboardLaunchBlockDTO =
  WailsDTO<wailsapp.DashboardLaunchBlockDTO>;
export type PresenceStatus = "join me" | "active" | "ask me" | "busy";
export type PresenceChangeSectionDTO = WailsDTO<usecase.PresenceChangeSection>;
export type PresenceChangeApplyResultDTO = Omit<
  WailsDTO<usecase.PresenceChangeApplyResult>,
  "status"
> & { status: PresenceStatus };
export type ServerStatusDTO = WailsDTO<statuspage.Snapshot>;
export type ServerStatusSummaryDTO = WailsDTO<statuspage.Summary>;
export type ServerStatusComponentDTO = WailsDTO<statuspage.Component>;
export type ServerStatusHeadlineDTO = WailsDTO<statuspage.Headline>;
export type LaunchArgsParsedDTO = WailsDTO<launcher.LaunchArgsParsed>;
export type LaunchJoinFieldsDTO = WailsDTO<launcher.LaunchJoinFields>;
export type ScreenshotDTO = WailsDTO<wailsapp.ScreenshotDTO>;
export type ScreenshotSearchDTO = WailsDTO<wailsapp.ScreenshotSearchDTO>;
export type ScreenshotImageDimensionsDTO =
  WailsDTO<wailsapp.ScreenshotImageDimensionsDTO>;
export type ScreenshotExportCropDTO =
  WailsDTO<wailsapp.ScreenshotExportCropDTO>;
export type ScreenshotExportOptionsDTO =
  WailsDTO<wailsapp.ScreenshotExportOptionsDTO>;
export type ScreenshotExportResultDTO =
  WailsDTO<wailsapp.ScreenshotExportResultDTO>;
export type GalleryAnimationOptionsDTO =
  WailsDTO<wailsapp.GalleryAnimationOptionsDTO>;
export type GalleryAnimationResultDTO =
  WailsDTO<wailsapp.GalleryAnimationResultDTO>;
export type UserEncounterDTO = WailsDTO<wailsapp.UserEncounterDTO>;
export type UserEncounterPageDTO = WailsDTO<wailsapp.UserEncounterPageDTO>;
export type FriendAvatarUsageDTO = WailsDTO<wailsapp.FriendAvatarUsageDTO>;
export type VideoPlaybackDTO = WailsDTO<wailsapp.VideoPlaybackDTO>;
export type UserCacheDTO = WailsDTO<wailsapp.UserCacheDTO>;
export type SelfProfileUpdateDTO = WailsDTO<wailsapp.SelfProfileUpdateDTO>;
export type SelfProfileUpdateResultDTO = Omit<
  WailsDTO<wailsapp.SelfProfileUpdateResultDTO>,
  "outcome" | "user"
> & {
  outcome: SelfProfileUpdateOutcome;
  user?: UserCacheDTO;
};
export type UserProfileNavigationDTO =
  WailsDTO<wailsapp.UserProfileNavigationDTO>;
export type WorldVisitDTO = WailsDTO<wailsapp.WorldVisitDTO>;
export type WorldDetailDTO = Omit<
  WailsDTO<wailsapp.WorldDetailDTO>,
  "metadataStatus"
> & {
  metadataStatus: WorldMetadataStatus;
};
export type PathSettingsDTO = WailsDTO<usecase.PathSettings>;
export type OnboardingFolderDefaultsDTO =
  WailsDTO<wailsapp.OnboardingFolderDefaultsDTO>;
export type OnboardingFolderSaveDTO =
  WailsDTO<wailsapp.OnboardingFolderSaveDTO>;
export type YTDLPMaintainStatusDTO = WailsDTO<usecase.YTDLPMaintainStatus>;
export type YTDLPMaintainActionResultDTO =
  WailsDTO<usecase.YTDLPMaintainActionResult>;
export type LoginResultDTO = WailsDTO<wailsapp.LoginResultDTO>;
export type VRChatCurrentUserDTO = WailsDTO<wailsapp.VRChatCurrentUserDTO>;
export type DailyPlaySecondsDTO = WailsDTO<activity.DailyPlaySeconds>;
export type TopWorldDTO = WailsDTO<activity.TopWorldSummary>;
export type ActivityStatsDTO = WailsDTO<activity.ActivityStats>;
export type AutomationItemDTO = WailsDTO<automation.AutomationItem>;
export type AutomationRunLogEntryDTO = WailsDTO<automation.RunLogEntry>;
export type AutomationRuntimeStatusDTO = WailsDTO<automation.RuntimeStatus>;
export type DetectedPowerPlanDTO = WailsDTO<automation.DetectedPowerPlan>;
export type VRChatConfigDTO = Omit<
  WailsDTO<wailsapp.VRChatConfigDTO>,
  "particleLimiter" | "particleSave"
> & {
  particleLimiter: ParticleLimiterSettingsDTO;
  particleSave: ParticleLimiterSaveDTO;
};
export type ParticleLimiterSettingsDTO =
  WailsDTO<usecase.ParticleLimiterSettingsDTO>;
export type ParticleLimiterSaveDTO = WailsDTO<usecase.ParticleLimiterSaveDTO>;
export type ParticleLimiterIntFieldDTO =
  WailsDTO<usecase.ParticleLimiterIntFieldDTO>;
export type DirectoryDiskUsageDTO = WailsDTO<usecase.DirectoryDiskUsageDTO>;
export type CookieLinkageStatusDTO = WailsDTO<usecase.CookieLinkageStatus>;
export type AppUpdateStatusDTO = WailsDTO<usecase.AppUpdateStatus>;
export type StartupInitStatusDTO = WailsDTO<wailsapp.StartupInitStatus>;
export type OscHubTargetDTO = WailsDTO<usecase.OscHubTarget>;
export type OscHubSettingsDTO = WailsDTO<usecase.OscHubSettings>;
export type OscHubStatusDTO = WailsDTO<usecase.OscHubStatus>;
export type OscHubTargetStatusDTO = WailsDTO<oschub.TargetStatus>;
export type LocalPlayerModerationStatusDTO =
  WailsDTO<usecase.LocalPlayerModerationStatus>;
export type LocalPlayerModerationAccountDTO =
  WailsDTO<usecase.LocalPlayerModerationAccount>;
export type LocalPlayerModerationEntryDTO =
  WailsDTO<usecase.LocalPlayerModerationEntry>;
export type LocalPlayerModerationSaveEntryDTO =
  WailsDTO<usecase.LocalPlayerModerationSaveEntry>;
export type UnityTempJunctionStatusDTO =
  WailsDTO<usecase.UnityTempJunctionStatus>;

const CALL_APP_BINDINGS_MISSING = Symbol("callAppBindingsMissing");

export class WailsBindingsUnavailableError extends Error {
  constructor() {
    super("Wails App bindings are unavailable");
    this.name = "WailsBindingsUnavailableError";
  }
}

/** Plain object is enough for Wails IPC; avoid runtime import of gitignored `wailsjs/`. */
function toWailsScreenshotExportOptions(
  opts: ScreenshotExportOptionsDTO,
): wailsapp.ScreenshotExportOptionsDTO {
  return { ...opts } as wailsapp.ScreenshotExportOptionsDTO;
}

function toWailsGalleryAnimationOptions(
  opts: GalleryAnimationOptionsDTO,
): wailsapp.GalleryAnimationOptionsDTO {
  return { ...opts } as wailsapp.GalleryAnimationOptionsDTO;
}

/** Like `bindGo`, but rejects when `window.go.wailsapp.App` is missing (no silent DTO fallback). */
function bindGoRequiresBindings<TArgs extends unknown[], TResult>(
  invoke: (app: AppBindings, ...args: TArgs) => Promise<TResult>,
): (...args: TArgs) => Promise<TResult> {
  return async (...args) => {
    const result = await callApp(
      (a) => invoke(a, ...args),
      CALL_APP_BINDINGS_MISSING as unknown as TResult,
    );
    if (result === CALL_APP_BINDINGS_MISSING) {
      throw new WailsBindingsUnavailableError();
    }
    return result;
  };
}

function emptyServerStatus(): ServerStatusDTO {
  return {
    fetchState: "unavailable",
    summary: { indicator: "", description: "" },
    components: [],
    incidents: [],
    maintenances: [],
  };
}

function emptyDashboardLaunchBlock(): DashboardLaunchBlockDTO {
  return {
    profiles: [],
    selectedProfileId: "",
    rejoin: undefined,
  };
}

function emptyPresenceChangeSection(): PresenceChangeSectionDTO {
  return {
    loggedIn: false,
    status: "",
    statusDescription: "",
    history: [],
  };
}

function emptyPresenceChangeApplyResult(): PresenceChangeApplyResultDTO {
  return {
    status: "active",
    statusDescription: "",
  };
}

/**
 * Go normalizes apply results to the four presence statuses. Trust that at the
 * binding boundary instead of re-checking it in the component.
 */
function toPresenceChangeApplyResultDTO(
  result: WailsDTO<usecase.PresenceChangeApplyResult>,
): PresenceChangeApplyResultDTO {
  return {
    status: result.status as PresenceStatus,
    statusDescription: result.statusDescription,
  };
}

function emptyYTDLPMaintainStatus(): YTDLPMaintainStatusDTO {
  return {
    supported: false,
    unsupportedReason: "",
    maintainDesired: false,
    riskAcknowledged: false,
    effectiveOfficial: false,
    cachePresent: false,
    cacheVersion: "",
    toolsPath: "",
    cachePath: "",
    pendingError: "",
    latestVersion: "",
    latestTag: "",
    latestDownloadUrl: "",
    latestError: "",
    latestCheckedAt: "",
  };
}

function emptyYTDLPMaintainActionResult(): YTDLPMaintainActionResultDTO {
  return {
    status: emptyYTDLPMaintainStatus(),
    outcome: "",
    previousVersion: "",
    newVersion: "",
    detailError: "",
  };
}

function emptyCookieLinkageStatus(): CookieLinkageStatusDTO {
  return {
    supported: false,
    unsupportedReason: "",
    enabled: false,
    sourceKind: "",
    browser: "",
    cookiesFilePath: "",
    configPath: "",
    riskAcknowledged: false,
  };
}

function emptyLocalPlayerModerationStatus(): LocalPlayerModerationStatusDTO {
  return {
    supported: false,
    directory: "",
    directoryExists: false,
    vrchatRunning: false,
  };
}

export function logicalProcessorCountFallback(): number {
  if (
    typeof navigator !== "undefined" &&
    typeof navigator.hardwareConcurrency === "number" &&
    navigator.hardwareConcurrency > 0
  ) {
    return navigator.hardwareConcurrency;
  }
  return DEFAULT_LOGICAL_PROCESSOR_COUNT;
}

function emptyStartupInitStatus(): StartupInitStatusDTO {
  const e2eMode = import.meta.env.MODE === "e2e";
  return {
    ready: e2eMode,
    loading: !e2eMode,
    phase: e2eMode ? "" : "opening",
    summaryKey: "",
    detail: "",
    dataDir: "",
    canOpenDataFolder: false,
  };
}

function emptyAppUpdateStatus(): AppUpdateStatusDTO {
  return {
    currentVersion: "dev",
    updateAvailable: false,
    shouldPrompt: false,
    latestVersion: "",
    latestTag: "",
    releaseNotes: "",
    downloadUrl: "",
    zipSha256: "",
    releasePageUrl: "",
    autoApplySupported: false,
  };
}

/** -999 = omit for process/main thread priority */
export const PRIORITY_OMIT = -999;

const EMPTY_LAUNCH_ARGS: LaunchArgsParsedDTO = {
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

const EMPTY_PATH_SETTINGS: PathSettingsDTO = {
  vrchatPathWindows: "",
  steamPathLinux: "",
  outputLogPath: "",
};

const EMPTY_OSC_HUB_SETTINGS: OscHubSettingsDTO = {
  listenHost: "127.0.0.1",
  listenPort: 9001,
  autoStart: false,
  targets: [],
};

const EMPTY_OSC_HUB_STATUS: OscHubStatusDTO = {
  running: false,
  listenHost: "127.0.0.1",
  listenPort: 9001,
  listenAddress: "127.0.0.1:9001",
  packetsReceived: 0,
  packetsForwarded: 0,
  targets: [],
};

const EMPTY_USER_CACHE: UserCacheDTO = {
  vrcUserId: "",
  displayName: "",
  status: "",
  isFavorite: false,
  lastUpdated: "",
};

const EMPTY_VRCHAT_CURRENT_USER: VRChatCurrentUserDTO = {
  id: "",
  displayName: "",
  username: "",
  status: "",
  statusDescription: "",
  state: "",
  currentAvatarThumbnailImageUrl: "",
  userIcon: "",
  profilePicOverrideThumbnail: "",
};

const EMPTY_ENCOUNTER_PAGE: UserEncounterPageDTO = {
  items: [],
  total: 0,
  pageSize: 50,
};

const WORLD_METADATA_STATUS_VALUES = new Set<string>(
  Object.values(WORLD_METADATA_STATUS),
);

function asWorldDetail(dto: WailsDTO<wailsapp.WorldDetailDTO>): WorldDetailDTO {
  const metadataStatus = WORLD_METADATA_STATUS_VALUES.has(dto.metadataStatus)
    ? (dto.metadataStatus as WorldMetadataStatus)
    : WORLD_METADATA_STATUS.unavailable;
  return { ...dto, metadataStatus };
}

function emptyWorldDetail(): WorldDetailDTO {
  return {
    worldId: "",
    displayName: "",
    description: "",
    tags: [],
    visits: [],
    metadataStatus: WORLD_METADATA_STATUS.unavailable,
  };
}

const EMPTY_ACTIVITY_STATS: ActivityStatsDTO = {
  dailyPlaySeconds: [],
  topWorlds: [],
};

const EMPTY_PARTICLE_LIMITER_SETTINGS: ParticleLimiterSettingsDTO = {
  configExists: false,
  limiterEnabled: { value: false, isSet: false, default: false },
  fields: [],
};

const EMPTY_UNITY_TEMP_JUNCTION_STATUS: UnityTempJunctionStatusDTO = {
  supported: false,
  kind: "unsupported",
  tempPath: "",
  targetPath: "",
  candidatePath: "",
  available: false,
  unavailableReason: "unsupported",
  vrchatRunning: false,
};

const EMPTY_VRCHAT_CONFIG: VRChatConfigDTO = {
  cameraResWidth: 0,
  cameraResHeight: 0,
  screenshotResWidth: 0,
  screenshotResHeight: 0,
  pictureOutputFolder: "",
  pictureOutputSplitByDate: undefined,
  fpvSteadycamFov: 0,
  cacheDirectory: "",
  cacheSize: 0,
  cacheExpiryDelay: 0,
  disableRichPresence: undefined,
  particleLimiter: EMPTY_PARTICLE_LIMITER_SETTINGS,
  particleSave: {
    limiterEnabled: false,
    intValues: {},
    resetKeys: [],
  },
};

const LOGIN_UNAVAILABLE: LoginResultDTO = {
  ok: false,
  error: "App not available",
};

/** Payload for Wails event gallery:scan-progress (usecase.ScanProgress). */
export interface ScanProgressPayload {
  phase: string;
  current: number;
  total: number;
  item?: string;
}

/** Payload for Wails event gallery:scan-done (usecase.GalleryScanDone). */
export interface GalleryScanDonePayload {
  count: number;
  error?: string;
  cancelled?: boolean;
}

export type AppBindings = {
  [K in keyof typeof WailsApp]: (typeof WailsApp)[K];
};

declare global {
  interface Window {
    go?: {
      wailsapp?: {
        App?: AppBindings;
      };
    };
  }
}

function getApp(): AppBindings | undefined {
  return typeof window !== "undefined" ? window.go?.wailsapp?.App : undefined;
}

/** True when index was built to load Wails IPC/runtime (Vite dev injection or Wails-served HTML). */
function pageExpectsWailsBindings(): boolean {
  if (typeof document === "undefined") {
    return false;
  }
  for (const el of document.querySelectorAll("head script[src]")) {
    const src = el.getAttribute("src") ?? "";
    if (src.includes("wails/runtime") || src.includes("wails/ipc")) {
      return true;
    }
  }
  return false;
}

let wailsDevScriptReloadTried = false;

/**
 * Vite プロキシのレースや一時的な取得失敗で /wails/*.js が実行されないことがある。
 * head から該当 script を外し、キャッシュバスト付きで公式どおり ipc → runtime の順で再挿入する（1 回だけ）。
 */
function reloadDevWailsScriptsOnce(): Promise<void> {
  return new Promise((resolve, reject) => {
    if (typeof document === "undefined") {
      resolve();
      return;
    }
    for (const el of document.querySelectorAll('head script[src*="wails/"]')) {
      el.remove();
    }
    const stamp = Date.now();
    const ipc = document.createElement("script");
    ipc.src = `/wails/ipc.js?wailsRetry=${stamp}`;
    ipc.async = false;
    ipc.onload = () => {
      const runtime = document.createElement("script");
      runtime.src = `/wails/runtime.js?wailsRetry=${stamp}`;
      runtime.async = false;
      runtime.onload = () => resolve();
      runtime.onerror = () =>
        reject(new Error("failed to load /wails/runtime.js after retry"));
      document.head.appendChild(runtime);
    };
    ipc.onerror = () =>
      reject(new Error("failed to load /wails/ipc.js after retry"));
    document.head.appendChild(ipc);
  });
}

/**
 * Wails dev over Vite can leave `/wails/*.js` in the DOM before `window.go` is
 * ready (IPC/WebSocket race). Wait with rAF (no setTimeout) before falling back.
 *
 * Worst case in `callApp`: up to 360 frames here, then (once per page load) script
 * reload plus 180 more frames — roughly ~6s at 60fps. Only affects `wails dev`
 * startup races; Vitest sets `MODE === "test"` and skips this path.
 */
function waitForAppBindings(
  maxFrames: number,
): Promise<AppBindings | undefined> {
  return new Promise((resolve) => {
    let frames = 0;
    function onFrame() {
      const app = getApp();
      if (app) {
        resolve(app);
        return;
      }
      if (++frames >= maxFrames) {
        resolve(undefined);
        return;
      }
      requestAnimationFrame(onFrame);
    }
    requestAnimationFrame(onFrame);
  });
}

/** True when running inside Wails (second windows from window.open cannot load wails.localhost). */
export function isWailsRuntime(): boolean {
  return getApp() !== undefined;
}

/**
 * Invokes a Wails `App` binding when `window.go.wailsapp.App` exists.
 *
 * `fallback` is returned **only** when that binding is missing (e.g. plain browser
 * or tests without Wails). It is **not** used when Go returns an error: in that
 * case the promise from `fn(app)` rejects and the error propagates. Callers must
 * use try/catch or `.catch()` for backend failures — do not assume errors are
 * swallowed or replaced by `fallback`.
 *
 * In DEV, when the page includes Wails script tags, this may wait many rAF ticks
 * (see `waitForAppBindings`) and optionally reload scripts once before giving up.
 */
export async function callApp<T>(
  fn: (app: AppBindings) => Promise<T>,
  fallback: T,
): Promise<T> {
  let app = getApp();
  if (
    !app &&
    import.meta.env.DEV &&
    import.meta.env.MODE !== "test" &&
    pageExpectsWailsBindings()
  ) {
    app = await waitForAppBindings(360);
  }
  if (
    !app &&
    import.meta.env.DEV &&
    import.meta.env.MODE !== "test" &&
    pageExpectsWailsBindings() &&
    !wailsDevScriptReloadTried
  ) {
    wailsDevScriptReloadTried = true;
    try {
      await reloadDevWailsScriptsOnce();
      app = await waitForAppBindings(180);
    } catch {
      /* keep app undefined */
    }
  }
  if (!app) {
    return fallback;
  }
  return fn(app);
}

/** Maps camelCase App API to a Wails binding with a static fallback. */
function bindGo<TArgs extends unknown[], TResult>(
  invoke: (app: AppBindings, ...args: TArgs) => Promise<TResult>,
  fallback: TResult,
): (...args: TArgs) => Promise<TResult> {
  return (...args) => callApp((a) => invoke(a, ...args), fallback);
}

async function nullableStringDialog(
  invoke: (app: AppBindings) => Promise<string>,
): Promise<string | null> {
  const result = await callApp(invoke, "");
  return result && result !== "" ? result : null;
}

function emptyUserProfileNavigation(
  vrcUserID: string,
): UserProfileNavigationDTO {
  return {
    user: { ...EMPTY_USER_CACHE, vrcUserId: vrcUserID },
    openInFriendsView: false,
    openInSelfProfile: false,
  };
}

export const App = {
  getStartupInitStatus: bindGo(
    (a) => a.GetStartupInitStatus(),
    emptyStartupInitStatus(),
  ),
  retryStartupInit: bindGo(
    (a) => a.RetryStartupInit(),
    emptyStartupInitStatus(),
  ),
  openAppDataFolder: bindGo((a) => a.OpenAppDataFolder(), undefined),
  launchProfiles: bindGo((a) => a.LaunchProfiles(), []),
  launchVRChat: bindGo(
    (a, profileID: string) => a.LaunchVRChat(profileID),
    undefined,
  ),
  launchVRChatWithArgs: bindGo(
    (a, args: string, lastLaunchProfileID: string = "") =>
      a.LaunchVRChatWithArgs(args, lastLaunchProfileID),
    undefined,
  ),
  getDashboardLaunchBlock: bindGo(
    (a) => a.GetDashboardLaunchBlock(),
    emptyDashboardLaunchBlock(),
  ),
  getPresenceChangeSection: bindGo(
    (a) => a.GetPresenceChangeSection(),
    emptyPresenceChangeSection(),
  ),
  applyPresenceChange: bindGo(
    async (a, status: PresenceStatus, description: string) =>
      toPresenceChangeApplyResultDTO(
        await a.ApplyPresenceChange(status, description),
      ),
    emptyPresenceChangeApplyResult(),
  ),
  getServerStatus: bindGo((a) => a.GetServerStatus(), emptyServerStatus()),
  instanceRejoin: bindGo(
    (a, profileID: string, playSessionID: string) =>
      a.InstanceRejoin(profileID, playSessionID),
    undefined,
  ),
  parseLaunchArgsForGUI: bindGo(
    (a, args: string) => a.ParseLaunchArgsForGUI(args),
    EMPTY_LAUNCH_ARGS,
  ),
  mergeLaunchArgsForGUI: bindGo(
    (a, dto: LaunchArgsParsedDTO) => a.MergeLaunchArgsForGUI(dto),
    "",
  ),
  parseLaunchJoinInput: bindGo(
    (a, raw: string) => a.ParseLaunchJoinInput(raw),
    {
      joinWorldId: "",
      instanceId: "",
      instanceType: "",
      instanceRegion: "",
      instanceOwnerId: "",
      groupAccessType: "",
    },
  ),
  validateLaunchJoinFields: bindGo(
    (a, dto: LaunchArgsParsedDTO) => a.ValidateLaunchJoinFields(dto),
    undefined,
  ),
  joinWorld: bindGo((a, worldId: string) => a.JoinWorld(worldId), undefined),
  joinWorldFromScreenshot: bindGo(
    (a, screenshotId: string) => a.JoinWorldFromScreenshot(screenshotId),
    undefined,
  ),
  saveLaunchProfile: bindGo(
    (a, p: LaunchProfileDTO) => a.SaveLaunchProfile(p),
    undefined,
  ),
  deleteLaunchProfile: bindGo(
    (a, id: string) => a.DeleteLaunchProfile(id),
    undefined,
  ),
  getLogRetentionDays: bindGo((a) => a.GetLogRetentionDays(), 30),
  setLogRetentionDays: bindGo(
    (a, days: number) => a.SetLogRetentionDays(days),
    undefined,
  ),
  getLanguage: bindGo((a) => a.GetLanguage(), ""),
  setLanguage: bindGo((a, lang: string) => a.SetLanguage(lang), undefined),
  getSystemLocale: bindGo((a) => a.GetSystemLocale(), "en"),
  getPathSettings: bindGo((a) => a.GetPathSettings(), EMPTY_PATH_SETTINGS),
  setPathSettings: bindGo(
    (a, dto: PathSettingsDTO) => a.SetPathSettings(dto),
    undefined,
  ),
  getFirstLaunchGuideCompleted: bindGo(
    (a) => a.GetFirstLaunchGuideCompleted(),
    false,
  ),
  setFirstLaunchGuideCompleted: bindGo(
    (a, completed: boolean) => a.SetFirstLaunchGuideCompleted(completed),
    undefined,
  ),
  getOnboardingFolderDefaults: bindGo((a) => a.GetOnboardingFolderDefaults(), {
    vrchatPathWindows: "",
    steamPathLinux: "",
    outputLogPath: "",
    pictureOutputFolder: "",
    savedPictureOutputFolder: "",
  }),
  saveOnboardingFolderSettings: bindGo(
    (a, dto: OnboardingFolderSaveDTO) => a.SaveOnboardingFolderSettings(dto),
    undefined,
  ),
  getSuppressSleepWhileVRChat: bindGo(
    (a) => a.GetSuppressSleepWhileVRChat(),
    false,
  ),
  setSuppressSleepWhileVRChat: bindGo(
    (a, on: boolean) => a.SetSuppressSleepWhileVRChat(on),
    undefined,
  ),
  getAppVersion: bindGo((a) => a.GetAppVersion(), "dev"),
  getAppUpdateAutoCheck: bindGo((a) => a.GetAppUpdateAutoCheck(), true),
  setAppUpdateAutoCheck: bindGo(
    (a, on: boolean) => a.SetAppUpdateAutoCheck(on),
    undefined,
  ),
  checkForAppUpdate: bindGo(
    (a) => a.CheckForAppUpdate(),
    emptyAppUpdateStatus(),
  ),
  claimStartupAppUpdatePrompt: bindGo(
    (a) => a.ClaimStartupAppUpdatePrompt(),
    emptyAppUpdateStatus(),
  ),
  clearStartupAppUpdatePrompt: bindGo(
    (a) => a.ClearStartupAppUpdatePrompt(),
    undefined,
  ),
  dismissAppUpdate: bindGo(
    (a, version: string) => a.DismissAppUpdate(version),
    undefined,
  ),
  applyAppUpdate: bindGo(
    (a, latestVersion: string) => a.ApplyAppUpdate(latestVersion),
    undefined,
  ),
  openAppReleasePage: bindGo(
    (a, url: string) => a.OpenAppReleasePage(url),
    undefined,
  ),
  getCloseToTray: bindGo((a) => a.GetCloseToTray(), true),
  setCloseToTray: bindGo((a, on: boolean) => a.SetCloseToTray(on), undefined),
  requestClose: bindGo((a) => a.RequestClose(), undefined),
  runtimeIsWindows: bindGo((a) => a.RuntimeIsWindows(), false),
  getYTDLPMaintainStatus: bindGo(
    (a) => a.GetYTDLPMaintainStatus(),
    emptyYTDLPMaintainStatus(),
  ),
  acknowledgeYTDLPToolsReplaceRisk: bindGo(
    (a) => a.AcknowledgeYTDLPToolsReplaceRisk(),
    undefined,
  ),
  setYTDLPToolsReplaceMaintain: bindGo(
    (a, on: boolean) => a.SetYTDLPToolsReplaceMaintain(on),
    undefined,
  ),
  checkYTDLPLatestRelease: bindGo(
    (a) => a.CheckYTDLPLatestRelease(),
    emptyYTDLPMaintainStatus(),
  ),
  refreshYTDLPLatestRelease: bindGo(
    (a, force: boolean) => a.RefreshYTDLPLatestRelease(force),
    emptyYTDLPMaintainStatus(),
  ),
  checkAndUpdateOfficialYTDLPCache: bindGo(
    (a) => a.CheckAndUpdateOfficialYTDLPCache(),
    emptyYTDLPMaintainActionResult(),
  ),
  updateOfficialYTDLPCache: bindGo(
    (a) => a.UpdateOfficialYTDLPCache(),
    emptyYTDLPMaintainStatus(),
  ),
  openYTDLPCacheFolder: bindGo((a) => a.OpenYTDLPCacheFolder(), undefined),
  openYTDLPToolsFolder: bindGo((a) => a.OpenYTDLPToolsFolder(), undefined),
  getYTDLPCookieLinkageStatus: bindGo(
    (a) => a.GetYTDLPCookieLinkageStatus(),
    emptyCookieLinkageStatus(),
  ),
  acknowledgeYTDLPCookieLinkageRisk: bindGo(
    (a) => a.AcknowledgeYTDLPCookieLinkageRisk(),
    undefined,
  ),
  setYTDLPCookieLinkageBrowser: bindGo(
    (a, browser: string) => a.SetYTDLPCookieLinkageBrowser(browser),
    undefined,
  ),
  setYTDLPCookieLinkageCookiesFile: bindGo(
    (a, path: string) => a.SetYTDLPCookieLinkageCookiesFile(path),
    undefined,
  ),
  disableYTDLPCookieLinkage: bindGo(
    (a) => a.DisableYTDLPCookieLinkage(),
    undefined,
  ),
  validatePath: bindGo((a, path: string) => a.ValidatePath(path), false),
  validateOutputLogPath: bindGo(
    (a, path: string) => a.ValidateOutputLogPath(path),
    false,
  ),
  openVRChatLogFolder: bindGo((a) => a.OpenVRChatLogFolder(), undefined),
  openFileDialog: (title: string, defaultDir: string, filterPattern: string) =>
    nullableStringDialog((a) =>
      a.OpenFileDialog(title, defaultDir, filterPattern),
    ),
  openDirectoryDialog: (title: string, defaultDir: string) =>
    nullableStringDialog((a) => a.OpenDirectoryDialog(title, defaultDir)),
  screenshots: bindGo(
    (a, worldId?: string) => a.Screenshots(worldId || ""),
    [],
  ),
  searchScreenshots: bindGo(
    (a, filter: ScreenshotSearchDTO) => a.SearchScreenshots(filter),
    [],
  ),
  getScreenshot: bindGo((a, id: string) => a.GetScreenshot(id), null),
  screenshotThumbnailDataURL: bindGo(
    (a, id: string) => a.ScreenshotThumbnailDataURL(id),
    "",
  ),
  screenshotPlaybackDataURL: bindGoRequiresBindings((a, id: string) =>
    a.ScreenshotPlaybackDataURL(id),
  ),
  screenshotExportPreviewDataURL: bindGo(
    (a, id: string, maxLongEdgePx: number) =>
      a.ScreenshotExportPreviewDataURL(id, maxLongEdgePx),
    "",
  ),
  openScreenshotExternally: bindGo(
    (a, id: string) => a.OpenScreenshotExternally(id),
    undefined,
  ),
  revealScreenshotInFileManager: bindGo(
    (a, id: string) => a.RevealScreenshotInFileManager(id),
    undefined,
  ),
  getScreenshotImageDimensions: bindGo(
    (a, id: string) => a.GetScreenshotImageDimensions(id),
    { width: 0, height: 0 },
  ),
  estimateScreenshotExport: bindGoRequiresBindings(
    (a, id: string, opts: ScreenshotExportOptionsDTO) =>
      a.EstimateScreenshotExport(id, toWailsScreenshotExportOptions(opts)),
  ),
  exportScreenshotForSharing: bindGoRequiresBindings(
    (a, id: string, opts: ScreenshotExportOptionsDTO) =>
      a.ExportScreenshotForSharing(id, toWailsScreenshotExportOptions(opts)),
  ),
  estimateGalleryAnimation: bindGoRequiresBindings(
    (a, ids: string[], opts: GalleryAnimationOptionsDTO) =>
      a.EstimateGalleryAnimation(ids, toWailsGalleryAnimationOptions(opts)),
  ),
  createGalleryAnimation: bindGoRequiresBindings(
    (a, ids: string[], opts: GalleryAnimationOptionsDTO) =>
      a.CreateGalleryAnimation(ids, toWailsGalleryAnimationOptions(opts)),
  ),
  cancelGalleryAnimationEstimate: bindGo(
    (a) => a.CancelGalleryAnimationEstimate(),
    undefined,
  ),
  revealExportedFile: bindGo(
    (a, path: string) => a.RevealExportedFile(path),
    undefined,
  ),
  scanScreenshotDir: bindGo((a, path: string) => a.ScanScreenshotDir(path), 0),
  isGalleryScanning: bindGo((a) => a.IsGalleryScanning(), false),
  getGalleryAutoEnrichMetadata: bindGo(
    (a) => a.GetGalleryAutoEnrichMetadata(),
    true,
  ),
  setGalleryAutoEnrichMetadata: bindGo(
    (a, enabled: boolean) => a.SetGalleryAutoEnrichMetadata(enabled),
    undefined,
  ),
  reindexScreenshotDir: bindGo(
    (a, path: string) => a.ReindexScreenshotDir(path),
    0,
  ),
  friends: bindGo((a) => a.Friends(), []),
  resolveUserProfileNavigation: (vrcUserID: string) =>
    callApp(
      (a) => a.ResolveUserProfileNavigation(vrcUserID),
      emptyUserProfileNavigation(vrcUserID),
    ),
  getSelfProfile: bindGo(
    (a, forceRefresh?: boolean) => a.GetSelfProfile(forceRefresh ?? false),
    EMPTY_USER_CACHE,
  ),
  updateSelfProfile: bindGoRequiresBindings(
    async (a, req: SelfProfileUpdateDTO): Promise<SelfProfileUpdateResultDTO> =>
      (await a.UpdateSelfProfile(req)) as SelfProfileUpdateResultDTO,
  ),
  setFavorite: bindGo(
    (a, vrcUserId: string, favorite: boolean) =>
      a.SetFavorite(vrcUserId, favorite),
    undefined,
  ),
  login: bindGo(
    (a, username: string, password: string, twoFactorCode?: string) =>
      a.Login(username, password, twoFactorCode ?? ""),
    LOGIN_UNAVAILABLE,
  ),
  logout: bindGo((a) => a.Logout(), undefined),
  isLoggedIn: bindGo((a) => a.IsLoggedIn(), false),
  hasStoredCredential: bindGo((a) => a.HasStoredCredential(), false),
  getCredentialBlob: bindGo((a) => a.GetCredentialBlob(), ""),
  unlockVRChatSession: bindGo(
    (a, token: string) => a.UnlockVRChatSession(token),
    undefined,
  ),
  persistWrappedCredential: bindGo(
    (a, blob: string) => a.PersistWrappedCredential(blob),
    undefined,
  ),
  clearStoredCredential: bindGo((a) => a.ClearStoredCredential(), undefined),
  getVRChatCurrentUser: bindGo(
    (a, forceRefresh?: boolean) =>
      a.GetVRChatCurrentUser(forceRefresh ?? false),
    EMPTY_VRCHAT_CURRENT_USER,
  ),
  refreshFriends: bindGo((a) => a.RefreshFriends(), undefined),
  reconcileVRChatSocialCache: bindGo(
    (a) => a.ReconcileVRChatSocialCache(),
    undefined,
  ),
  vacuumDb: bindGo((a) => a.VacuumDb(), undefined),
  encounters: bindGo((a) => a.Encounters(), []),
  encountersPage: bindGo(
    (
      a,
      page: number,
      displayNameFilter: string,
      fromDateISO: string,
      toDateISO: string,
    ) => a.EncountersPage(page, displayNameFilter, fromDateISO, toDateISO),
    EMPTY_ENCOUNTER_PAGE,
  ),
  videoPlaybackHistory: bindGo((a) => a.VideoPlaybackHistory(), []),
  encountersByVRCUserID: bindGo(
    (a, vrcUserID: string) => a.EncountersByVRCUserID(vrcUserID),
    [],
  ),
  friendAvatarUsageByVRCUserID: bindGo(
    (a, vrcUserID: string) => a.FriendAvatarUsageByVRCUserID(vrcUserID),
    [],
  ),
  encountersByWorldID: bindGo(
    (a, worldID: string) => a.EncountersByWorldID(worldID),
    [],
  ),
  getWorldDetail: bindGo(
    async (a, worldID: string) =>
      asWorldDetail(await a.GetWorldDetail(worldID)),
    emptyWorldDetail(),
  ),
  clearEncounters: bindGo((a) => a.ClearEncounters(), 0),
  getActivityStats: bindGo(
    (a, fromISO: string, toISO: string) => a.GetActivityStats(fromISO, toISO),
    EMPTY_ACTIVITY_STATS,
  ),
  clearScreenshots: bindGo((a) => a.ClearScreenshots(), 0),
  clearFriendsCache: bindGo((a) => a.ClearFriendsCache(), 0),
  resolveVRChatAssetCachePath: bindGo(
    (a) => a.ResolveVRChatAssetCachePath(),
    "",
  ),
  clearVRChatAssetCache: bindGo((a) => a.ClearVRChatAssetCache(), 0),
  getUnityTempJunctionStatus: bindGo(
    (a) => a.GetUnityTempJunctionStatus(),
    EMPTY_UNITY_TEMP_JUNCTION_STATUS,
  ),
  createUnityTempJunction: bindGo(
    (a) => a.CreateUnityTempJunction(),
    undefined,
  ),
  removeUnityTempJunction: bindGo(
    (a) => a.RemoveUnityTempJunction(),
    undefined,
  ),
  getLocalPlayerModerationStatus: bindGo(
    (a) => a.GetLocalPlayerModerationStatus(),
    emptyLocalPlayerModerationStatus(),
  ),
  listLocalPlayerModerationAccounts: bindGo(
    (a) => a.ListLocalPlayerModerationAccounts(),
    [],
  ),
  listLocalPlayerModerationEntries: bindGo(
    (a, accountUserID: string) =>
      a.ListLocalPlayerModerationEntries(accountUserID),
    [],
  ),
  saveLocalPlayerModerationEntries: bindGo(
    (a, accountUserID: string, rows: LocalPlayerModerationSaveEntryDTO[]) =>
      a.SaveLocalPlayerModerationEntries(accountUserID, rows),
    undefined,
  ),
  listAutomationItems: bindGo((a) => a.ListAutomationItems(), []),
  saveAutomationItem: bindGo(
    (a, item: AutomationItemDTO) => a.SaveAutomationItem(item),
    undefined,
  ),
  deleteAutomationItem: bindGo(
    (a, id: string) => a.DeleteAutomationItem(id),
    undefined,
  ),
  toggleAutomationItem: bindGo(
    (a, id: string, enabled: boolean) => a.ToggleAutomationItem(id, enabled),
    undefined,
  ),
  getAutomationRunLog: bindGo((a) => a.GetAutomationRunLog(), []),
  getAutomationRuntimeStatus: bindGo((a) => a.GetAutomationRuntimeStatus(), {
    available: true,
  }),
  getLogicalProcessorCount: bindGo(
    (a) => a.GetLogicalProcessorCount(),
    logicalProcessorCountFallback(),
  ),
  listDetectedPowerPlans: bindGo((a) => a.ListDetectedPowerPlans(), []),
  vrchatConfigExists: bindGo((a) => a.VRChatConfigExists(), false),
  /**
   * Reads VRChat `config.json` via the backend. Rejects if the Go method errors
   * (e.g. read/parse failure) when Wails is present. The empty DTO below is only
   * the `callApp` fallback when `App` bindings are unavailable — not a substitute
   * for successful resolution on error paths.
   */
  getVRChatConfig: bindGo((a) => a.GetVRChatConfig(), EMPTY_VRCHAT_CONFIG),
  saveVRChatConfig: bindGo(
    (a, dto: VRChatConfigDTO) =>
      a.SaveVRChatConfig(dto as wailsapp.VRChatConfigDTO),
    undefined,
  ),
  deleteVRChatConfig: bindGo((a) => a.DeleteVRChatConfig(), undefined),
  defaultVRChatPictureFolder: bindGo((a) => a.DefaultVRChatPictureFolder(), ""),
  getVRChatConfigDiskUsage: bindGoRequiresBindings(
    (a, kind: "cache" | "picture") => a.GetVRChatConfigDiskUsage(kind),
  ),
  getParticleLimiterSettings: bindGo(
    (a) => a.GetParticleLimiterSettings(),
    EMPTY_PARTICLE_LIMITER_SETTINGS,
  ),
  saveParticleLimiterSettings: bindGo(
    (a, dto: ParticleLimiterSaveDTO) => a.SaveParticleLimiterSettings(dto),
    undefined,
  ),
  resetParticleLimiterKeys: bindGo(
    (a, keys: string[]) => a.ResetParticleLimiterKeys(keys),
    undefined,
  ),
  resetAllParticleLimiterSettings: bindGo(
    (a) => a.ResetAllParticleLimiterSettings(),
    undefined,
  ),
  createVRChatConfigForParticleLimiter: bindGo(
    (a) => a.CreateVRChatConfigForParticleLimiter(),
    undefined,
  ),
  openExternalURL: (rawUrl: string) =>
    callApp((a) => a.OpenExternalURL(rawUrl), undefined),
  getOscHubSettings: bindGo(
    (a) => a.GetOscHubSettings(),
    EMPTY_OSC_HUB_SETTINGS,
  ),
  setOscHubSettings: bindGo(
    (a, dto: OscHubSettingsDTO) =>
      a.SetOscHubSettings(dto as usecase.OscHubSettings),
    undefined,
  ),
  startOscHub: bindGo((a) => a.StartOscHub(), undefined),
  stopOscHub: bindGo((a) => a.StopOscHub(), undefined),
  getOscHubStatus: bindGo((a) => a.GetOscHubStatus(), EMPTY_OSC_HUB_STATUS),
  oscHubHostIsValid: bindGo(
    (a, host: string) => a.OscHubHostIsValid(host),
    false,
  ),
  oscHubHostIsLoopback: bindGo(
    (a, host: string) => a.OscHubHostIsLoopback(host),
    false,
  ),
};
