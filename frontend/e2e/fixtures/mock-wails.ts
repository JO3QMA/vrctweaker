/**
 * E2E テスト専用: window.go.wailsapp.App のモック
 *
 * 【import 条件】
 * 本ファイルは frontend/e2e/app.spec.ts からのみ import し、Playwright の addInitScript で
 * 実行時にブラウザへ注入されます。src/ 以下のアプリケーションコードからは一切参照しません。
 *
 * 本番ビルドに混入しない理由:
 * - frontend/e2e は Vite の build 対象外（index.html と src/main.ts から到達しない）
 * - mock-wails.ts は app.spec.ts 経由でのみ参照され、app.spec.ts は Playwright テストランナー専用
 */

import {
  E2E_SELF_USER_ID,
  E2E_TEST_USER_ID,
  SEED_ACTIVITY_STATS,
  SEED_AUTOMATION_ITEMS,
  SEED_AUTOMATION_RUN_LOG,
  buildPaginationTestEncounters,
  ENCOUNTER_LOG_PAGE_SIZE,
  SEED_ENCOUNTERS,
  SEED_FRIEND_AVATAR_USAGE,
  SEED_FRIENDS,
  SEED_LAUNCH_PROFILES,
  SEED_PATH_SETTINGS,
  SEED_SCREENSHOTS,
  SEED_SELF_PROFILE,
  SEED_VRCHAT_CONFIG,
  SEED_WORLD_DETAILS,
  seedUserProfileNavigation,
} from "./seed-data";
import { PARTICLE_LIMITER_MOCK_SETTINGS } from "./particle-limiter-mock";
import { createLaunchJoinMockHelpers } from "./launch-join-mock";
import { createOscHubHostMockHelpers } from "./osc-hub-host-mock";

export interface MockWailsOptions {
  /** true のとき遭遇ログを55件に増やす（ページネーション E2E / スクショ用） */
  largeEncounters?: boolean;
  /** true のとき GetActivityStats が要求範囲で非ゼロの日次プレイ時間を返す */
  activityPlaytimeWithData?: boolean;
  /** true のとき GetActivityStats が要求範囲ですべて0秒を返す（グラフ非表示用） */
  activityPlaytimeEmpty?: boolean;
  /** true のとき IsLoggedIn / GetSelfProfile がログイン済みを返す */
  loggedIn?: boolean;
  /** true のとき起動時に AppUpdateDialog が開く */
  startupAppUpdatePrompt?: boolean;
  /** Dashboard Server status 用の GetServerStatus 応答を上書きする */
  oscHub?: {
    running?: boolean;
    startError?: "portInUse" | string;
    settingsLoadError?: boolean;
    runtimeError?: string;
  };
  serverStatus?: {
    fetchState?: string;
    summary?: { indicator?: string; description?: string };
    maintenances?: Array<{
      id?: string;
      name?: string;
      status?: string;
      scheduledFor?: string;
      scheduledUntil?: string;
      updates?: string[];
    }>;
  };
}

/** ページ読み込み前に注入する window.go スタブの初期化スクリプトを返す（中身はブラウザでそのまま実行されるため TypeScript 構文不可） */
export function getMockWailsInitScript(options: MockWailsOptions = {}): string {
  const encountersSeed = options.largeEncounters
    ? buildPaginationTestEncounters()
    : SEED_ENCOUNTERS;
  const loggedIn = options.loggedIn ?? false;
  const activityPlaytimeWithData = options.activityPlaytimeWithData ?? false;
  const activityPlaytimeEmpty = options.activityPlaytimeEmpty ?? false;
  const activityPlaytimeWithDataJson = JSON.stringify(activityPlaytimeWithData);
  const activityPlaytimeEmptyJson = JSON.stringify(activityPlaytimeEmpty);
  const startupAppUpdatePrompt = options.startupAppUpdatePrompt ?? false;
  const profilesJson = JSON.stringify(SEED_LAUNCH_PROFILES);
  const pathSettingsJson = JSON.stringify(SEED_PATH_SETTINGS);
  const screenshotsJson = JSON.stringify(SEED_SCREENSHOTS);
  const encountersJson = JSON.stringify(encountersSeed);
  const encounterPageSizeJson = JSON.stringify(ENCOUNTER_LOG_PAGE_SIZE);
  const friendAvatarUsageJson = JSON.stringify(SEED_FRIEND_AVATAR_USAGE);
  const friendsJson = JSON.stringify(SEED_FRIENDS);
  const activityStatsJson = JSON.stringify(SEED_ACTIVITY_STATS);
  const worldDetailsJson = JSON.stringify(SEED_WORLD_DETAILS);
  const automationItemsJson = JSON.stringify(SEED_AUTOMATION_ITEMS);
  const automationRunLogJson = JSON.stringify(SEED_AUTOMATION_RUN_LOG);
  const vrchatConfigJson = JSON.stringify({
    ...SEED_VRCHAT_CONFIG,
    particleLimiter: PARTICLE_LIMITER_MOCK_SETTINGS,
  });
  const particleLimiterSettingsJson = JSON.stringify(
    PARTICLE_LIMITER_MOCK_SETTINGS,
  );
  const e2eTestUserIdJson = JSON.stringify(E2E_TEST_USER_ID);
  const e2eSelfUserIdJson = JSON.stringify(E2E_SELF_USER_ID);
  const selfProfileJson = JSON.stringify(SEED_SELF_PROFILE);
  const resolveUserProfileSeedJson = JSON.stringify(
    seedUserProfileNavigation(E2E_TEST_USER_ID),
  );
  const resolveSelfProfileSeedJson = JSON.stringify(
    seedUserProfileNavigation(E2E_SELF_USER_ID),
  );
  const loggedInJson = JSON.stringify(loggedIn);
  const startupAppUpdatePromptJson = JSON.stringify(startupAppUpdatePrompt);
  const ytdlpMaintainStatus = {
    supported: true,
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
  };
  const ytdlpMaintainStatusJson = JSON.stringify(ytdlpMaintainStatus);
  const serverStatus = {
    fetchState: "ok",
    summary: { indicator: "none", description: "All Systems Operational" },
    components: [],
    incidents: [],
    maintenances: [],
    ...options.serverStatus,
  };
  const serverStatusJson = JSON.stringify(serverStatus);
  const oscHubOptionsJson = JSON.stringify(options.oscHub ?? {});

  return `
    (function() {
      if (typeof window === 'undefined') return;
      const profiles = ${profilesJson};
      let launchProfiles = profiles.slice();
      window.__e2eLastSaveLaunchProfile = null;
      window.__e2eLastMergeLaunchArgsDTO = null;
      function e2eDefaultLaunchArgsDTO() {
        return {
          noVr: false,
          screenMode: '',
          screenWidth: 0,
          screenHeight: 0,
          fps: 0,
          skipRegistry: false,
          processPriority: -999,
          mainThreadPriority: -999,
          monitor: 0,
          profile: -1,
          enableDebugGui: false,
          enableSDKLogLevels: false,
          enableUdonDebugLogging: false,
          midi: '',
          watchWorlds: false,
          watchAvatars: false,
          ignoreTrackers: '',
          videoDecoding: '',
          disableAMDStutterWorkaround: false,
          osc: '',
          affinity: '',
          enforceWorldServerChecks: false,
          customArmRatio: 0,
          disableShoulderTracking: false,
          enableIkDebugLogging: false,
          calibrationRange: 0,
          freezeTrackingOnDisconnect: false,
          custom: '',
          joinWorldId: '',
          instanceId: '',
          instanceType: '',
          instanceRegion: '',
          instanceOwnerId: '',
          groupAccessType: '',
        };
      }
      const launchJoinHelpers = (${createLaunchJoinMockHelpers.toString()})();
      const oscHubHostHelpers = (${createOscHubHostMockHelpers.toString()})();
      function e2eParseLaunchArgsForGUI(args) {
        const dto = e2eDefaultLaunchArgsDTO();
        const text = String(args || '');
        const tokens = launchJoinHelpers.tokenizeLaunchArgs(text);
        const customParts = [];
        for (let i = 0; i < tokens.length; i++) {
          const tok = tokens[i];
          if (tok === '-no-vr' || tok === '--no-vr') {
            dto.noVr = true;
          } else if (tok === '-screen-fullscreen') {
            if (i + 1 < tokens.length) {
              if (tokens[i + 1] === '1') dto.screenMode = 'fullscreen';
              i++;
            }
          } else if (tok === '-windowed') {
            dto.screenMode = 'windowed';
          } else if (tok === '-popupwindow') {
            dto.screenMode = 'popupwindow';
          } else if (tok === '-screen-width') {
            if (i + 1 < tokens.length) {
              const n = Number(tokens[i + 1]);
              if (Number.isInteger(n) && n > 0) dto.screenWidth = n;
              i++;
            }
          } else if (tok === '-screen-height') {
            if (i + 1 < tokens.length) {
              const n = Number(tokens[i + 1]);
              if (Number.isInteger(n) && n > 0) dto.screenHeight = n;
              i++;
            }
          } else if (tok.startsWith('--fps=')) {
            const n = Number(tok.slice('--fps='.length));
            if (Number.isInteger(n) && n > 0) dto.fps = n;
          } else if (tok === '--skip-registry-install') {
            dto.skipRegistry = true;
          } else if (tok.startsWith('--process-priority=')) {
            const n = Number(tok.slice('--process-priority='.length));
            if (Number.isInteger(n) && n >= -2 && n <= 2) dto.processPriority = n;
          } else if (launchJoinHelpers.isLaunchURLToken(tok)) {
            let parsed = null;
            try {
              parsed = launchJoinHelpers.parseLaunchJoinInput(tok);
            } catch {
              parsed = null;
            }
            if (parsed) {
              dto.joinWorldId = parsed.joinWorldId;
              dto.instanceId = parsed.instanceId;
              dto.instanceType = parsed.instanceType;
              dto.instanceRegion = parsed.instanceRegion;
              dto.instanceOwnerId = parsed.instanceOwnerId;
              dto.groupAccessType = parsed.groupAccessType;
            } else if (!String(dto.joinWorldId || '').trim()) {
              customParts.push(tok);
            }
          } else {
            customParts.push(tok);
          }
        }
        dto.custom = customParts.join(' ').trim();
        return dto;
      }
      function e2eBuildLaunchJoinURL(dto) {
        return launchJoinHelpers.buildLaunchJoinURL(dto);
      }
      function e2eMergeLaunchArgsForGUI(dto) {
        const parts = [];
        if (dto.noVr) parts.push('-no-vr');
        if (dto.screenMode === 'fullscreen') parts.push('-screen-fullscreen 1');
        if (dto.screenMode === 'windowed') parts.push('-windowed');
        if (dto.screenMode === 'popupwindow') parts.push('-popupwindow');
        if (dto.screenWidth > 0) parts.push('-screen-width', String(dto.screenWidth));
        if (dto.screenHeight > 0) parts.push('-screen-height', String(dto.screenHeight));
        if (dto.fps > 0) parts.push('--fps=' + String(dto.fps));
        if (dto.skipRegistry) parts.push('--skip-registry-install');
        if (dto.processPriority >= -2 && dto.processPriority <= 2 && dto.processPriority !== -999) {
          parts.push('--process-priority=' + String(dto.processPriority));
        }
        let custom = String(dto.custom || '').trim();
        if (custom && String(dto.joinWorldId || '').trim()) {
          custom = launchJoinHelpers.omitLaunchURLTokensFromCustom(custom);
        }
        if (custom) parts.push(custom);
        const joinUrl = e2eBuildLaunchJoinURL(dto);
        if (joinUrl) parts.push(joinUrl);
        return parts.join(' ');
      }
      function e2eParseLaunchJoinInput(raw) {
        try {
          return Promise.resolve(launchJoinHelpers.parseLaunchJoinInput(raw));
        } catch (err) {
          return Promise.reject(err instanceof Error ? err : new Error(String(err)));
        }
      }
      const pathSettings = ${pathSettingsJson};
      const screenshots = ${screenshotsJson};
      const encounters = ${encountersJson};
      const encounterPageSize = ${encounterPageSizeJson};
      const friendAvatarUsage = ${friendAvatarUsageJson};
      const friends = ${friendsJson};
      const activityStats = ${activityStatsJson};
      const worldDetails = ${worldDetailsJson};
      const automationItems = ${automationItemsJson};
      const automationRunLog = ${automationRunLogJson};
      const vrchatConfig = ${vrchatConfigJson};
      const particleLimiterSettings = ${particleLimiterSettingsJson};
      const e2eTestUserId = ${e2eTestUserIdJson};
      const e2eSelfUserId = ${e2eSelfUserIdJson};
      const selfProfileSeed = ${selfProfileJson};
      const resolveUserProfileSeed = ${resolveUserProfileSeedJson};
      const resolveSelfProfileSeed = ${resolveSelfProfileSeedJson};
      const loggedIn = ${loggedInJson};
      const activityPlaytimeWithData = ${activityPlaytimeWithDataJson};
      const activityPlaytimeEmpty = ${activityPlaytimeEmptyJson};
      const startupAppUpdatePrompt = ${startupAppUpdatePromptJson};
      const ytdlpMaintainStatus = ${ytdlpMaintainStatusJson};
      const serverStatus = ${serverStatusJson};
      const oscHubOptions = ${oscHubOptionsJson};
      const oscHubSettings = {
        listenHost: '127.0.0.1',
        listenPort: 9001,
        autoStart: false,
        targets: [
          {
            id: 't1',
            name: 'Companion',
            host: '127.0.0.1',
            port: 9002,
            enabled: true,
          },
          {
            id: 't2',
            name: 'OSCQuery',
            host: '127.0.0.1',
            port: 9003,
            enabled: false,
          },
        ],
      };
      let oscHubRunning = !!oscHubOptions.running;
      let oscHubRuntimeError = oscHubOptions.runtimeError || '';
      let oscHubPacketsReceived = oscHubRunning ? 42 : 0;
      let oscHubPacketsForwarded = oscHubRunning ? 84 : 0;
      var selfProfile = Object.assign({}, selfProfileSeed);
      var selfProfileRefreshCount = 0;

      function filterScreenshotsByWorldId(list, worldId) {
        if (!worldId || !String(worldId).trim()) return list;
        return list.filter(function(s) { return s.worldId === worldId; });
      }

      function searchScreenshots(list, filter) {
        var result = list;
        if (!filter) return result;
        if (filter.worldId && String(filter.worldId).trim()) {
          result = result.filter(function(s) { return s.worldId === filter.worldId; });
        }
        if (filter.worldName && String(filter.worldName).trim()) {
          var q = String(filter.worldName).trim().toLowerCase();
          result = result.filter(function(s) {
            return s.worldName && s.worldName.toLowerCase().indexOf(q) !== -1;
          });
        }
        if (filter.dateFrom && String(filter.dateFrom).trim()) {
          var from = String(filter.dateFrom).trim();
          result = result.filter(function(s) {
            return !s.takenAt || s.takenAt.slice(0, 10) >= from;
          });
        }
        if (filter.dateTo && String(filter.dateTo).trim()) {
          var to = String(filter.dateTo).trim();
          result = result.filter(function(s) {
            return !s.takenAt || s.takenAt.slice(0, 10) <= to;
          });
        }
        return result;
      }

      function encountersByVrcUserId(list, vrcUserId) {
        return list.filter(function(e) { return e.vrcUserId === vrcUserId; });
      }

      function encountersByWorldId(list, worldId) {
        return list.filter(function(e) { return e.worldId === worldId; });
      }
      function resolveWorldDetail(worldId) {
        var id = String(worldId || '').trim();
        if (!id) {
          return {
            worldId: '',
            displayName: '',
            description: '',
            tags: [],
            visits: [],
            metadataStatus: 'unavailable',
          };
        }
        var row = worldDetails[id];
        if (!row) {
          return {
            worldId: id,
            displayName: id,
            description: '',
            tags: [],
            visits: [],
            metadataStatus: 'not_authenticated',
          };
        }
        var copy = JSON.parse(JSON.stringify(row));
        if (
          !copy.lastVisitedAt &&
          copy.visits &&
          copy.visits.length > 0 &&
          copy.visits[0].startedAt
        ) {
          copy.lastVisitedAt = copy.visits[0].startedAt;
        }
        return copy;
      }

      function encounterStayOverlapsRange(joinedAt, leftAt, fromISO, toISO) {
        if (!fromISO || !toISO) return true;
        var rangeStart = new Date(String(fromISO).trim() + 'T00:00:00');
        var rangeEnd = new Date(String(toISO).trim() + 'T23:59:59.999');
        var joined = new Date(joinedAt);
        if (isNaN(joined.getTime()) || joined > rangeEnd) return false;
        var leftStr = String(leftAt || '').trim();
        if (!leftStr) return true;
        var left = new Date(leftStr);
        if (isNaN(left.getTime())) return true;
        return left >= rangeStart;
      }

      function buildPlaytimeStatsForRange(fromISO, toISO, withData) {
        var from = String(fromISO || '').trim();
        var to = String(toISO || '').trim();
        if (!from || !to) return { dailyPlaySeconds: [], topWorlds: [] };
        var cur = new Date(from + 'T12:00:00');
        var end = new Date(to + 'T12:00:00');
        if (isNaN(cur.getTime()) || isNaN(end.getTime()) || cur > end) {
          return { dailyPlaySeconds: [], topWorlds: [] };
        }
        var daily = [];
        var i = 0;
        while (cur <= end) {
          var y = cur.getFullYear();
          var m = String(cur.getMonth() + 1).padStart(2, '0');
          var d = String(cur.getDate()).padStart(2, '0');
          daily.push({
            date: y + '-' + m + '-' + d,
            seconds: withData ? 3600 + i * 180 : 0,
          });
          cur.setDate(cur.getDate() + 1);
          i += 1;
        }
        return {
          dailyPlaySeconds: daily,
          topWorlds: withData
            ? [
                {
                  worldId: 'wrld_e2e_test',
                  worldName: 'E2E Gallery World',
                  seconds: 7200,
                  sessions: 4,
                },
              ]
            : [],
        };
      }

      function paginateEncountersList(list, page, displayNameFilter, fromISO, toISO) {
        var q = String(displayNameFilter || '').trim().toLowerCase();
        var filtered = list;
        if (q) {
          filtered = list.filter(function(e) {
            return String(e.displayName || '').toLowerCase().indexOf(q) >= 0;
          });
        }
        if (fromISO && toISO) {
          filtered = filtered.filter(function(e) {
            return encounterStayOverlapsRange(
              e.joinedAt,
              e.leftAt,
              fromISO,
              toISO,
            );
          });
        }
        var pageNum = Math.max(1, Number(page) || 1);
        var start = (pageNum - 1) * encounterPageSize;
        return {
          items: filtered.slice(start, start + encounterPageSize),
          total: filtered.length,
          pageSize: encounterPageSize,
        };
      }

      function friendAvatarUsageByVrcUserId(list, vrcUserId) {
        return list.filter(function(r) { return r.vrcUserId === vrcUserId; });
      }

      function resolveUserProfileNavigation(vrcUserId) {
        if (vrcUserId === e2eSelfUserId) {
          return {
            user: resolveSelfProfileSeed.user,
            openInFriendsView: resolveSelfProfileSeed.openInFriendsView,
            openInSelfProfile: resolveSelfProfileSeed.openInSelfProfile,
          };
        }
        if (vrcUserId === e2eTestUserId) {
          return {
            user: resolveUserProfileSeed.user,
            openInFriendsView: resolveUserProfileSeed.openInFriendsView,
            openInSelfProfile: resolveUserProfileSeed.openInSelfProfile,
          };
        }
        return {
          user: {
            vrcUserId: vrcUserId,
            displayName: '',
            status: '',
            isFavorite: false,
            lastUpdated: '',
          },
          openInFriendsView: false,
          openInSelfProfile: false,
        };
      }

      var wailsEventHandlers = {};
      function emitWailsEvent(eventName, data) {
        var handlers = wailsEventHandlers[eventName] || [];
        handlers.forEach(function(h) { h(data); });
      }
      window.__e2eEmitWailsEvent = emitWailsEvent;

      window.runtime = {
        EventsOn: function(eventName, cb) {
          if (!wailsEventHandlers[eventName]) wailsEventHandlers[eventName] = [];
          wailsEventHandlers[eventName].push(cb);
          return function() {
            wailsEventHandlers[eventName] = (wailsEventHandlers[eventName] || []).filter(function(h) {
              return h !== cb;
            });
          };
        },
      };

      window.go = window.go || {};
      window.go.wailsapp = window.go.wailsapp || {};
      window.go.wailsapp.App = {
        GetStartupInitStatus: () =>
          Promise.resolve({
            ready: true,
            loading: false,
            phase: "",
            summaryKey: "",
            detail: "",
            dataDir: "",
            canOpenDataFolder: false,
          }),
        RetryStartupInit: () =>
          Promise.resolve({
            ready: true,
            loading: false,
            phase: "",
            summaryKey: "",
            detail: "",
            dataDir: "",
            canOpenDataFolder: false,
          }),
        OpenAppDataFolder: () => Promise.resolve(),
        LaunchProfiles: () => Promise.resolve(launchProfiles),
        GetLogicalProcessorCount: () => Promise.resolve(16),
        SaveLaunchProfile: (p) => {
          const next = Object.assign({}, p);
          window.__e2eLastSaveLaunchProfile = Object.assign({}, next);
          if (!next.id) {
            const maxId = launchProfiles.reduce(function(max, cur) {
              const num = Number(String(cur.id || "").replace(/^profile-/, ""));
              return Math.max(max, Number.isNaN(num) ? 0 : num);
            }, 0);
            next.id = "profile-" + String(maxId + 1);
          }
          const idx = launchProfiles.findIndex(function(x) { return x.id === next.id; });
          if (idx >= 0) launchProfiles[idx] = next;
          else launchProfiles.push(next);
          return Promise.resolve();
        },
        DeleteLaunchProfile: (id) => {
          launchProfiles = launchProfiles.filter(function(x) { return x.id !== id; });
          return Promise.resolve();
        },
        LaunchVRChat: () => Promise.resolve(),
        LaunchVRChatWithArgs: (_args, _profileId) => Promise.resolve(),
        GetDashboardLaunchBlock: () =>
          Promise.resolve({
            profiles: launchProfiles,
            selectedProfileId:
              launchProfiles.find(function(x) { return x.isDefault; })?.id ||
              launchProfiles[0]?.id ||
              "",
            rejoin: null,
          }),
        GetPresenceChangeSection: () =>
          Promise.resolve({
            loggedIn: loggedIn,
            status: selfProfile.status || "active",
            statusDescription: selfProfile.statusDescription || "",
            history: [],
          }),
        ApplyPresenceChange: (status, description) => {
          if (!loggedIn) {
            return Promise.reject(new Error("E2E mock: not logged in"));
          }
          selfProfile.status = status;
          selfProfile.statusDescription = description;
          return Promise.resolve({
            status: status,
            statusDescription: description,
          });
        },
        GetServerStatus: () => Promise.resolve(serverStatus),
        InstanceRejoin: (_profileId, _playSessionId) => Promise.resolve(),
        ParseLaunchArgsForGUI: (args) =>
          Promise.resolve(e2eParseLaunchArgsForGUI(args)),
        MergeLaunchArgsForGUI: (dto) => {
          window.__e2eLastMergeLaunchArgsDTO = Object.assign(
            {},
            dto || e2eDefaultLaunchArgsDTO(),
          );
          return Promise.resolve(
            e2eMergeLaunchArgsForGUI(dto || e2eDefaultLaunchArgsDTO()),
          );
        },
        ParseLaunchJoinInput: (raw) => e2eParseLaunchJoinInput(raw),
        ValidateLaunchJoinFields: (dto) => {
          const errMsg = launchJoinHelpers.validateLaunchJoinFields(dto);
          if (errMsg) return Promise.reject(new Error(errMsg));
          return Promise.resolve();
        },
        JoinWorld: () => Promise.resolve(),
        JoinWorldFromScreenshot: () => Promise.resolve(),
        GetLogRetentionDays: () => Promise.resolve(30),
        SetLogRetentionDays: () => Promise.resolve(),
        GetGalleryAutoEnrichMetadata: () => Promise.resolve(true),
        SetGalleryAutoEnrichMetadata: () => Promise.resolve(),
        GetLanguage: () => Promise.resolve('ja'),
        SetLanguage: () => Promise.resolve(),
        GetSystemLocale: () => Promise.resolve('ja'),
        GetPathSettings: () => Promise.resolve(pathSettings),
        SetPathSettings: () => Promise.resolve(),
        GetFirstLaunchGuideCompleted: () => Promise.resolve(true),
        SetFirstLaunchGuideCompleted: () => Promise.resolve(),
        GetOnboardingFolderDefaults: () =>
          Promise.resolve({
            vrchatPathWindows: '',
            steamPathLinux: '',
            outputLogPath: '',
            pictureOutputFolder: 'C:/Pictures/VRChat',
            savedPictureOutputFolder: '',
          }),
        SaveOnboardingFolderSettings: () => Promise.resolve(),
        GetSuppressSleepWhileVRChat: () => Promise.resolve(false),
        SetSuppressSleepWhileVRChat: () => Promise.resolve(),
        GetCloseToTray: () => Promise.resolve(true),
        SetCloseToTray: () => Promise.resolve(),
        GetAppVersion: () => Promise.resolve('0.1.0'),
        GetAppUpdateAutoCheck: () => Promise.resolve(true),
        SetAppUpdateAutoCheck: () => Promise.resolve(),
        CheckForAppUpdate: () => Promise.resolve({
          currentVersion: '0.1.0',
          updateAvailable: false,
          shouldPrompt: false,
          latestVersion: '0.1.0',
          latestTag: 'v0.1.0',
          releaseNotes: '',
          downloadUrl: '',
          zipSha256: '',
          releasePageUrl: 'https://github.com/JO3QMA/vrctweaker/releases/latest',
          autoApplySupported: true,
        }),
        ClaimStartupAppUpdatePrompt: () => Promise.resolve({
          currentVersion: '0.1.0',
          updateAvailable: startupAppUpdatePrompt,
          shouldPrompt: startupAppUpdatePrompt,
          latestVersion: startupAppUpdatePrompt ? '0.2.0' : '0.1.0',
          latestTag: startupAppUpdatePrompt ? 'v0.2.0' : 'v0.1.0',
          releaseNotes: startupAppUpdatePrompt ? 'E2E release notes' : '',
          downloadUrl: '',
          zipSha256: '',
          releasePageUrl: 'https://github.com/JO3QMA/vrctweaker/releases/latest',
          autoApplySupported: true,
        }),
        ClearStartupAppUpdatePrompt: () => Promise.resolve(),
        DismissAppUpdate: () => Promise.resolve(),
        ApplyAppUpdate: (_version) => Promise.resolve(),
        OpenAppReleasePage: () => Promise.resolve(),
        RequestClose: () => Promise.resolve(),
        RuntimeIsWindows: () => Promise.resolve(true),
        GetYTDLPMaintainStatus: function() {
          return Promise.resolve(ytdlpMaintainStatus);
        },
        AcknowledgeYTDLPToolsReplaceRisk: function() { return Promise.resolve(); },
        SetYTDLPToolsReplaceMaintain: function(_on) { return Promise.resolve(); },
        CheckYTDLPLatestRelease: function() {
          return Promise.resolve(Object.assign({}, ytdlpMaintainStatus, {
            latestVersion: '2025.01.01',
            latestTag: '2025.01.01',
            latestDownloadUrl: 'https://example.com/yt-dlp.exe',
            latestError: '',
          }));
        },
        RefreshYTDLPLatestRelease: function(_force) {
          return Promise.resolve(Object.assign({}, ytdlpMaintainStatus, {
            latestVersion: '2025.01.01',
            latestTag: '2025.01.01',
            latestDownloadUrl: 'https://example.com/yt-dlp.exe',
            latestError: '',
          }));
        },
        CheckAndUpdateOfficialYTDLPCache: function() {
          return Promise.resolve({
            status: Object.assign({}, ytdlpMaintainStatus, {
              cachePresent: true,
              cacheVersion: '2025.01.01',
            }),
            outcome: 'updated',
            previousVersion: ytdlpMaintainStatus.cacheVersion || '',
            newVersion: '2025.01.01',
            detailError: '',
          });
        },
        UpdateOfficialYTDLPCache: function() {
          return Promise.resolve(Object.assign({}, ytdlpMaintainStatus, {
            cachePresent: true,
            cacheVersion: '2025.01.01',
            pendingError: '',
            latestVersion: '',
            latestTag: '',
            latestDownloadUrl: '',
            latestError: '',
          }));
        },
        OpenYTDLPCacheFolder: () => Promise.resolve(),
        OpenYTDLPToolsFolder: () => Promise.resolve(),
        GetYTDLPCookieLinkageStatus: function() {
          return Promise.resolve({
            supported: true,
            unsupportedReason: '',
            enabled: false,
            sourceKind: '',
            browser: 'chrome',
            cookiesFilePath: '',
            configPath: '',
            riskAcknowledged: false,
          });
        },
        AcknowledgeYTDLPCookieLinkageRisk: function() { return Promise.resolve(); },
        SetYTDLPCookieLinkageBrowser: function(_browser) { return Promise.resolve(); },
        SetYTDLPCookieLinkageCookiesFile: function(_path) { return Promise.resolve(); },
        DisableYTDLPCookieLinkage: function() { return Promise.resolve(); },
        ValidatePath: () => Promise.resolve(true),
        ValidateOutputLogPath: () => Promise.resolve(true),
        OpenVRChatLogFolder: () => Promise.resolve(),
        OpenFileDialog: () => Promise.resolve(''),
        OpenDirectoryDialog: () => Promise.resolve(''),
        Screenshots: (worldId) =>
          Promise.resolve(filterScreenshotsByWorldId(screenshots, worldId)),
        SearchScreenshots: (filter) =>
          Promise.resolve(searchScreenshots(screenshots, filter)),
        GetScreenshot: (id) =>
          Promise.resolve(
            screenshots.find(function(s) { return s.id === id; }) || null,
          ),
        ScreenshotThumbnailDataURL: () =>
          Promise.resolve(
            'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7',
          ),
        ScreenshotPlaybackDataURL: () =>
          Promise.resolve(
            'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7',
          ),
        ScreenshotExportPreviewDataURL: () =>
          Promise.resolve(
            'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7',
          ),
        OpenScreenshotExternally: () => Promise.resolve(),
        RevealScreenshotInFileManager: () => Promise.resolve(),
        GetScreenshotImageDimensions: () =>
          Promise.resolve({ width: 1920, height: 1080 }),
        EstimateScreenshotExport: (_id, _opts) =>
          Promise.resolve({
            width: 1920,
            height: 1080,
            byteSize: 800_000,
            jpegQuality: 85,
          }),
        ExportScreenshotForSharing: (_id, _opts) =>
          Promise.resolve({
            outputPath: "/tmp/vrctweaker-exports/mock_export.jpg",
            width: 1920,
            height: 1080,
            byteSize: 800_000,
            jpegQuality: 85,
          }),
        RevealExportedFile: () => Promise.resolve(),
        CancelGalleryAnimationEstimate: () => Promise.resolve(),
        EstimateGalleryAnimation: (_ids, _opts) =>
          Promise.resolve({
            width: 720,
            height: 405,
            byteSize: 900_000,
            frameCount: 2,
            exceedsXLimit: false,
          }),
        CreateGalleryAnimation: (_ids, _opts) =>
          Promise.resolve({
            outputPath: "/tmp/vrctweaker-exports/animation.gif",
            width: 720,
            height: 405,
            byteSize: 900_000,
            frameCount: 2,
            exceedsXLimit: false,
            screenshot: {
              id: "ss_e2e_gif",
              filePath: "C:/VRChat/vrctweaker-exports/animation.gif",
              worldId: "",
              worldName: "",
            },
          }),
        ScanScreenshotDir: function() {
          return Promise.resolve(0).then(function(count) {
            setTimeout(function() {
              emitWailsEvent('gallery:scan-done', { count: count });
            }, 0);
            return count;
          });
        },
        IsGalleryScanning: () => Promise.resolve(false),
        ReindexScreenshotDir: () => Promise.resolve(0),
        Encounters: () => Promise.resolve(encounters),
        EncountersPage: (page, displayNameFilter, fromISO, toISO) =>
          Promise.resolve(
            paginateEncountersList(
              encounters,
              page,
              displayNameFilter,
              fromISO,
              toISO,
            ),
          ),
        VideoPlaybackHistory: () => Promise.resolve([]),
        OpenExternalURL: () => Promise.resolve(),
        EncountersByVRCUserID: (vrcUserId) =>
          Promise.resolve(encountersByVrcUserId(encounters, vrcUserId)),
        FriendAvatarUsageByVRCUserID: (vrcUserId) =>
          Promise.resolve(
            friendAvatarUsageByVrcUserId(friendAvatarUsage, vrcUserId),
          ),
        EncountersByWorldID: (worldId) =>
          Promise.resolve(encountersByWorldId(encounters, worldId)),
        GetWorldDetail: (worldId) =>
          Promise.resolve(resolveWorldDetail(worldId)),
        RotateEncounters: () => Promise.resolve(0),
        GetActivityStats: (fromISO, toISO) => {
          if (activityPlaytimeWithData) {
            return Promise.resolve(
              buildPlaytimeStatsForRange(fromISO, toISO, true),
            );
          }
          if (activityPlaytimeEmpty) {
            return Promise.resolve(
              buildPlaytimeStatsForRange(fromISO, toISO, false),
            );
          }
          return Promise.resolve(activityStats);
        },
        Friends: () => Promise.resolve(friends),
        ResolveUserProfileNavigation: (id) =>
          Promise.resolve(resolveUserProfileNavigation(id)),
        SetFavorite: () => Promise.resolve(),
        Login: () => Promise.resolve({ ok: false, error: 'E2E mock' }),
        Logout: () => Promise.resolve(),
        IsLoggedIn: () => Promise.resolve(loggedIn),
        HasStoredCredential: () => Promise.resolve(loggedIn),
        GetCredentialBlob: () => Promise.resolve(''),
        UnlockVRChatSession: (_token) => Promise.resolve(),
        PersistWrappedCredential: (_blob) => Promise.resolve(),
        ClearStoredCredential: () => Promise.resolve(),
        GetVRChatCurrentUser: (_forceRefresh) =>
          loggedIn
            ? Promise.resolve({
                id: selfProfile.vrcUserId,
                displayName: selfProfile.displayName,
                username: selfProfile.username || '',
                status: selfProfile.status || '',
                statusDescription: selfProfile.statusDescription || '',
                state: selfProfile.state || '',
                currentAvatarThumbnailImageUrl: '',
                userIcon: '',
                profilePicOverrideThumbnail: '',
              })
            : Promise.reject(new Error('E2E mock: not logged in')),
        GetSelfProfile: (forceRefresh) => {
          if (!loggedIn) {
            return Promise.reject(new Error('E2E mock: not logged in'));
          }
          if (forceRefresh) {
            selfProfileRefreshCount += 1;
            selfProfile = Object.assign({}, selfProfileSeed, {
              statusDescription:
                'E2E refreshed ' + String(selfProfileRefreshCount),
            });
          }
          return Promise.resolve(selfProfile);
        },
        UpdateSelfProfile: (req) => {
          if (!loggedIn) {
            return Promise.reject(new Error('E2E mock: not logged in'));
          }
          selfProfile = Object.assign({}, selfProfile, {
            bio: req.bio || '',
            pronouns: req.pronouns || '',
            bioLinksJson: JSON.stringify(req.bioLinks || []),
          });
          return Promise.resolve({
            user: selfProfile,
            outcome: 'saved',
          });
        },
        RefreshFriends: () => Promise.resolve(),
        ReconcileVRChatSocialCache: () => Promise.resolve(),
        VacuumDb: () => Promise.resolve(),
        ClearEncounters: () => Promise.resolve(0),
        ClearScreenshots: () => Promise.resolve(0),
        ClearFriendsCache: () => Promise.resolve(0),
        ResolveVRChatAssetCachePath: () =>
          Promise.resolve('C:\\\\VRChat\\\\Cache'),
        ClearVRChatAssetCache: () => Promise.resolve(0),
        GetUnityTempJunctionStatus: () =>
          Promise.resolve({
            supported: true,
            kind: 'normal',
            tempPath: 'C:\\\\Users\\\\example\\\\AppData\\\\LocalLow\\\\Unity\\\\Temp',
            targetPath: '',
            candidatePath: '',
            available: false,
            unavailableReason: 'cache_unset',
            vrchatRunning: false,
          }),
        CreateUnityTempJunction: () => Promise.resolve(),
        RemoveUnityTempJunction: () => Promise.resolve(),
        GetLocalPlayerModerationStatus: () =>
          Promise.resolve({
            supported: true,
            directory: 'C:\\\\VRChat\\\\LocalPlayerModerations',
            directoryExists: true,
            vrchatRunning: false,
          }),
        ListLocalPlayerModerationAccounts: () => Promise.resolve([]),
        ListLocalPlayerModerationEntries: () => Promise.resolve([]),
        SaveLocalPlayerModerationEntries: () => Promise.resolve(),
        ListAutomationItems: () => Promise.resolve(automationItems),
        SaveAutomationItem: () => Promise.resolve(),
        DeleteAutomationItem: () => Promise.resolve(),
        ToggleAutomationItem: (id, enabled) => {
          const item = automationItems.find((x) => x.id === id);
          if (item) item.isEnabled = !!enabled;
          return Promise.resolve();
        },
        GetAutomationRunLog: () => Promise.resolve(automationRunLog),
        GetAutomationRuntimeStatus: () =>
          Promise.resolve({ available: true, reasonKey: '' }),
        ListDetectedPowerPlans: () => Promise.resolve([]),
        VRChatConfigExists: () => Promise.resolve(true),
        GetVRChatConfig: () => Promise.resolve(vrchatConfig),
        SaveVRChatConfig: () => Promise.resolve(),
        DeleteVRChatConfig: () => Promise.resolve(),
        GetParticleLimiterSettings: () =>
          Promise.resolve(particleLimiterSettings),
        SaveParticleLimiterSettings: () => Promise.resolve(),
        ResetParticleLimiterKeys: () => Promise.resolve(),
        ResetAllParticleLimiterSettings: () => Promise.resolve(),
        CreateVRChatConfigForParticleLimiter: () => Promise.resolve(),
        GetVRChatConfigDiskUsage: (kind) => {
          const base = {
            resolvedPath: 'C:\\\\VRChat\\\\Cache',
            directoryBytes: 8_200_000_000,
            volumeTotalBytes: 500_000_000_000,
            volumeFreeBytes: 142_000_000_000,
          };
          if (kind === 'cache') {
            return Promise.resolve({
              ...base,
              limitBytes: 30_000_000_000,
            });
          }
          return Promise.resolve({
            ...base,
            resolvedPath: 'C:\\\\Pictures\\\\VRChat',
          });
        },
        DefaultVRChatPictureFolder: () =>
          Promise.resolve('C:\\\\Temp\\\\VRChatTweakerE2E\\\\Pictures\\\\VRChat'),
        OscHubHostIsValid: (host) =>
          Promise.resolve(oscHubHostHelpers.oscHubHostIsValid(host)),
        OscHubHostIsLoopback: (host) =>
          Promise.resolve(oscHubHostHelpers.oscHubHostIsLoopback(host)),
        GetOscHubSettings: () => {
          if (oscHubOptions.settingsLoadError) {
            return Promise.reject(new Error('oscHubLoadFailed'));
          }
          return Promise.resolve(JSON.parse(JSON.stringify(oscHubSettings)));
        },
        SetOscHubSettings: (settings) => {
          Object.assign(oscHubSettings, settings);
          return Promise.resolve();
        },
        StartOscHub: () => {
          if (oscHubOptions.startError === 'portInUse') {
            return Promise.reject(new Error('oscHubPortInUse'));
          }
          oscHubRunning = true;
          oscHubRuntimeError = '';
          oscHubPacketsReceived = 12;
          oscHubPacketsForwarded = 24;
          return Promise.resolve();
        },
        StopOscHub: () => {
          oscHubRunning = false;
          oscHubPacketsReceived = 0;
          oscHubPacketsForwarded = 0;
          return Promise.resolve();
        },
        GetOscHubStatus: () => {
          const err =
            oscHubOptions.runtimeError ||
            oscHubRuntimeError ||
            '';
          return Promise.resolve({
            running: oscHubRunning,
            listenHost: oscHubSettings.listenHost,
            listenPort: oscHubSettings.listenPort,
            listenAddress:
              oscHubSettings.listenHost + ':' + oscHubSettings.listenPort,
            packetsReceived: oscHubPacketsReceived,
            packetsForwarded: oscHubPacketsForwarded,
            lastError: err || undefined,
            targets: (oscHubSettings.targets || []).map((t) => ({
              ...t,
              lastError: err && t.enabled ? err : '',
              forwardFails: err && t.enabled ? 3 : 0,
            })),
          });
        },
      };
    })();
  `.trim();
}
