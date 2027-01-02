/**
 * E2E 用 Wails モックのシードデータ。
 * Playwright spec からも参照可能。mock-wails.ts は JSON 化してブラウザへ注入する。
 */

export interface SeedLaunchProfile {
  id: string;
  name: string;
  arguments: string;
  isDefault: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface SeedPathSettings {
  vrchatPathWindows: string;
  steamPathLinux: string;
  outputLogPath: string;
}

export interface SeedScreenshot {
  id: string;
  filePath: string;
  worldId: string;
  worldName: string;
  takenAt: string;
  fileSizeBytes: number;
}

export interface SeedEncounter {
  id: string;
  vrcUserId: string;
  displayName: string;
  worldId: string;
  worldDisplayName: string;
  instanceId: string;
  joinedAt: string;
  leftAt: string;
  isListableFriend?: boolean;
}

export interface SeedFriend {
  vrcUserId: string;
  displayName: string;
  status: string;
  isFavorite: boolean;
  lastUpdated: string;
  location?: string;
  statusDescription?: string;
}

export interface SeedDailyPlaySeconds {
  date: string;
  seconds: number;
}

export interface SeedTopWorld {
  worldId: string;
  worldName: string;
  seconds: number;
  sessions: number;
}

export interface SeedActivityStats {
  dailyPlaySeconds: SeedDailyPlaySeconds[];
  topWorlds: SeedTopWorld[];
}

export interface SeedAutomationItem {
  id: string;
  name: string;
  kind: string;
  isEnabled: boolean;
  triggerType?: string;
  scheduleJson?: string;
  conditionsJson?: string;
  actionsJson?: string;
  scriptSource?: string;
}

export interface SeedUserProfileNavigation {
  user: SeedFriend;
  openInFriendsView: boolean;
  openInSelfProfile: boolean;
}

/** ResolveUserProfileNavigation / user-profile ルート用の代表ユーザー ID */
export const E2E_TEST_USER_ID = "usr_e2e_test";

/** Self profile（/me）・ログイン済みモック用の自分ユーザー ID */
export const E2E_SELF_USER_ID = "usr_e2e_self";

/** ギャラリー・遭遇履歴（ワールド別）で共有するワールド ID */
export const E2E_WORLD_ID = "wrld_e2e_gallery";

/** ワールド詳細 E2E: 参加履歴が空のワールド */
export const E2E_WORLD_ID_EMPTY_VISITS = "wrld_e2e_empty_visits";

/** ワールド詳細 E2E: API メタデータ取得失敗 */
export const E2E_WORLD_ID_API_ERROR = "wrld_e2e_world_api_error";

/** Public instance key for encounter history E2E (no embedded user ids). */
export const E2E_ENCOUNTER_INSTANCE_KEY = `${E2E_WORLD_ID}:88577~region(jp)`;

export type SeedWorldVisit = {
  playSessionId: string;
  startedAt: string;
  endedAt?: string;
  durationSec?: number;
  instanceId: string;
};

export type SeedWorldDetail = {
  worldId: string;
  displayName: string;
  description: string;
  tags: string[];
  thumbnailUrl?: string;
  lastVisitedAt?: string;
  visits: SeedWorldVisit[];
  metadataStatus: string;
};

/** Visible 160×90 placeholder for E2E (not a 1×1 transparent pixel). */
export const E2E_WORLD_THUMB_VISIBLE = `data:image/svg+xml,${encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" width="160" height="90" viewBox="0 0 160 90"><rect width="160" height="90" fill="#409eff"/><text x="80" y="48" fill="#fff" font-family="sans-serif" font-size="18" text-anchor="middle">E2E</text></svg>',
)}`;

export const SEED_WORLD_DETAILS: Record<string, SeedWorldDetail> = {
  [E2E_WORLD_ID]: {
    worldId: E2E_WORLD_ID,
    displayName: "E2E Gallery World",
    description: "E2E用のワールド説明です。タグとサムネイル付き。",
    tags: ["author_tag_game", "author_tag_chill", "system_approved"],
    thumbnailUrl: E2E_WORLD_THUMB_VISIBLE,
    lastVisitedAt: "2025-06-01T11:30:00Z",
    metadataStatus: "ok",
    visits: [
      {
        playSessionId: "ps_e2e_gallery_1",
        startedAt: "2025-06-01T09:00:00Z",
        endedAt: "2025-06-01T11:00:00Z",
        durationSec: 7200,
        instanceId: E2E_ENCOUNTER_INSTANCE_KEY,
      },
      {
        playSessionId: "ps_e2e_gallery_2",
        startedAt: "2025-05-28T18:00:00Z",
        endedAt: "2025-05-28T19:30:00Z",
        durationSec: 5400,
        instanceId: E2E_ENCOUNTER_INSTANCE_KEY,
      },
    ],
  },
  [E2E_WORLD_ID_EMPTY_VISITS]: {
    worldId: E2E_WORLD_ID_EMPTY_VISITS,
    displayName: "E2E Empty Visits World",
    description: "参加履歴が空のワールドです。",
    tags: ["author_tag_empty_visits"],
    thumbnailUrl: E2E_WORLD_THUMB_VISIBLE,
    lastVisitedAt: "2025-05-01T12:00:00Z",
    metadataStatus: "cached",
    visits: [],
  },
  [E2E_WORLD_ID_API_ERROR]: {
    worldId: E2E_WORLD_ID_API_ERROR,
    displayName: "E2E API Error World",
    description: "",
    tags: [],
    metadataStatus: "unavailable",
    visits: [
      {
        playSessionId: "ps_e2e_err",
        startedAt: "2025-06-02T10:00:00Z",
        endedAt: "2025-06-02T10:45:00Z",
        durationSec: 2700,
        instanceId: `${E2E_WORLD_ID_API_ERROR}:12345~region(jp)`,
      },
    ],
  },
};

export function worldDetailForId(worldId: string): SeedWorldDetail | null {
  const id = worldId?.trim();
  if (!id) return null;
  const row = SEED_WORLD_DETAILS[id];
  if (!row) {
    return {
      worldId: id,
      displayName: id,
      description: "",
      tags: [],
      metadataStatus: "not_authenticated",
      visits: [],
    };
  }
  const visits = row.visits.map((v) => ({ ...v }));
  const lastVisitedAt =
    row.lastVisitedAt ?? (visits.length > 0 ? visits[0].startedAt : undefined);
  return {
    ...row,
    tags: row.tags.slice(),
    visits,
    lastVisitedAt,
  };
}

export const E2E_TEST_USER_DISPLAY_NAME = "E2E Test User";

export const E2E_SELF_DISPLAY_NAME = "E2E Self User";

export const SEED_LAUNCH_PROFILES: SeedLaunchProfile[] = [
  {
    id: "profile-1",
    name: "デフォルトプロファイル",
    arguments: "",
    isDefault: true,
    createdAt: "2025-01-01T00:00:00Z",
    updatedAt: "2025-01-01T00:00:00Z",
  },
  {
    id: "profile-2",
    name: "デスクトップ用",
    arguments: "-no-vr",
    isDefault: false,
    createdAt: "2025-01-02T00:00:00Z",
    updatedAt: "2025-01-02T00:00:00Z",
  },
];

export const SEED_PATH_SETTINGS: SeedPathSettings = {
  vrchatPathWindows: "",
  steamPathLinux: "",
  outputLogPath: "",
};

export const SEED_SCREENSHOTS: SeedScreenshot[] = [
  {
    id: "ss_e2e_001",
    filePath: "C:/VRChat/2025-06-01/VRChat_2025-06-01_12-00-00.png",
    worldId: E2E_WORLD_ID,
    worldName: "E2E Gallery World",
    takenAt: "2025-06-01T12:00:00Z",
    fileSizeBytes: 245_760,
  },
  {
    id: "ss_e2e_002",
    filePath: "C:/VRChat/2025-06-02/VRChat_2025-06-02_18-30-00.png",
    worldId: "wrld_e2e_other",
    worldName: "E2E Other World",
    takenAt: "2025-06-02T18:30:00Z",
    fileSizeBytes: 512_000,
  },
  {
    id: "ss_e2e_gif",
    filePath: "C:/VRChat/vrctweaker-exports/animation.gif",
    worldId: "wrld_e2e_gif",
    worldName: "E2E GIF World",
    takenAt: "2025-05-31T09:00:00Z",
    fileSizeBytes: 180_000,
  },
];

export interface SeedFriendAvatarUsage {
  vrcUserId: string;
  avatarName: string;
  useCount: number;
  firstSeenAt: string;
  lastSeenAt: string;
}

export const SEED_FRIEND_AVATAR_USAGE: SeedFriendAvatarUsage[] = [
  {
    vrcUserId: E2E_TEST_USER_ID,
    avatarName: "E2E Avatar Alpha",
    useCount: 2,
    firstSeenAt: "2025-06-01T10:05:00Z",
    lastSeenAt: "2025-06-02T12:00:00Z",
  },
  {
    vrcUserId: E2E_TEST_USER_ID,
    avatarName: "E2E Avatar Beta",
    useCount: 1,
    firstSeenAt: "2025-06-01T11:00:00Z",
    lastSeenAt: "2025-06-01T11:00:00Z",
  },
];

export function friendAvatarUsageByVrcUserId(
  list: SeedFriendAvatarUsage[],
  vrcUserId: string,
): SeedFriendAvatarUsage[] {
  return list.filter((row) => row.vrcUserId === vrcUserId);
}

export const ENCOUNTER_LOG_PAGE_SIZE = 50;

export function paginateSeedEncounters(
  list: SeedEncounter[],
  page: number,
  displayNameFilter: string,
): { items: SeedEncounter[]; total: number } {
  const q = displayNameFilter.trim().toLowerCase();
  const filtered = q
    ? list.filter((e) => e.displayName.toLowerCase().includes(q))
    : list;
  const start = (Math.max(1, page) - 1) * ENCOUNTER_LOG_PAGE_SIZE;
  return {
    items: filtered.slice(start, start + ENCOUNTER_LOG_PAGE_SIZE),
    total: filtered.length,
  };
}

/** E2E / スクショ用: ページネーション確認向けの遭遇ログ（55件） */
export function buildPaginationTestEncounters(count = 55): SeedEncounter[] {
  const rows: SeedEncounter[] = [];
  for (let i = 0; i < count; i++) {
    const month = i < 35 ? "06" : "07";
    const day = String((i % 28) + 1).padStart(2, "0");
    const hour = String(i % 24).padStart(2, "0");
    rows.push({
      id: `enc_page_${i}`,
      vrcUserId: i % 3 === 0 ? E2E_TEST_USER_ID : `usr_page_${i}`,
      displayName:
        i % 3 === 0 ? E2E_TEST_USER_DISPLAY_NAME : `E2E PageUser ${i}`,
      worldId: E2E_WORLD_ID,
      worldDisplayName: "E2E Gallery World",
      instanceId: E2E_ENCOUNTER_INSTANCE_KEY,
      joinedAt: `2025-${month}-${day}T${hour}:15:00Z`,
      leftAt: `2025-${month}-${day}T${hour}:45:00Z`,
      isListableFriend: i % 4 === 0,
    });
  }
  return rows;
}

export const SEED_ENCOUNTERS: SeedEncounter[] = [
  {
    id: "enc_e2e_001",
    vrcUserId: E2E_TEST_USER_ID,
    displayName: E2E_TEST_USER_DISPLAY_NAME,
    worldId: E2E_WORLD_ID,
    worldDisplayName: "E2E Gallery World",
    instanceId: E2E_ENCOUNTER_INSTANCE_KEY,
    joinedAt: "2025-06-01T10:00:00Z",
    leftAt: "2025-06-01T11:30:00Z",
  },
  {
    id: "enc_e2e_002",
    vrcUserId: "usr_e2e_visitor",
    displayName: "E2E Visitor",
    worldId: E2E_WORLD_ID,
    worldDisplayName: "E2E Gallery World",
    instanceId: E2E_ENCOUNTER_INSTANCE_KEY,
    joinedAt: "2025-06-01T10:15:00Z",
    leftAt: "2025-06-01T10:45:00Z",
  },
  {
    id: "enc_e2e_003",
    vrcUserId: E2E_TEST_USER_ID,
    displayName: E2E_TEST_USER_DISPLAY_NAME,
    worldId: "wrld_e2e_other",
    worldDisplayName: "E2E Other World",
    instanceId: "inst_e2e_002",
    joinedAt: "2025-06-02T14:00:00Z",
    leftAt: "2025-06-02T15:00:00Z",
  },
];

export const SEED_FRIENDS: SeedFriend[] = [
  {
    vrcUserId: "usr_e2e_online",
    displayName: "E2E Online Friend",
    status: "active",
    isFavorite: true,
    lastUpdated: "2025-06-01T09:00:00Z",
    location: "wrld_e2e_gallery:12345",
    statusDescription: "E2E オンライン",
  },
  {
    vrcUserId: "usr_e2e_offline",
    displayName: "E2E Offline Friend",
    status: "offline",
    isFavorite: false,
    lastUpdated: "2025-05-30T20:00:00Z",
    location: "offline",
    statusDescription: "",
  },
];

export const SEED_ACTIVITY_STATS: SeedActivityStats = {
  dailyPlaySeconds: [
    { date: "2025-05-28", seconds: 3600 },
    { date: "2025-05-29", seconds: 5400 },
    { date: "2025-05-30", seconds: 1800 },
    { date: "2025-05-31", seconds: 7200 },
    { date: "2025-06-01", seconds: 4500 },
    { date: "2025-06-02", seconds: 2700 },
    { date: "2025-06-03", seconds: 6300 },
  ],
  topWorlds: [
    {
      worldId: E2E_WORLD_ID,
      worldName: "E2E Gallery World",
      seconds: 12_600,
      sessions: 8,
    },
    {
      worldId: "wrld_e2e_other",
      worldName: "E2E Other World",
      seconds: 5400,
      sessions: 3,
    },
  ],
};

/** GetSelfProfile / Self profile 画面用（ログイン済み E2E モック） */
export const SEED_SELF_PROFILE: SeedFriend & {
  username: string;
  state: string;
  bio: string;
} = {
  vrcUserId: E2E_SELF_USER_ID,
  displayName: E2E_SELF_DISPLAY_NAME,
  username: "e2e_self",
  status: "active",
  state: "online",
  isFavorite: false,
  lastUpdated: "2025-06-01T09:00:00Z",
  statusDescription: "E2E 自己プロフィール",
  bio: "E2E ログイン中ユーザーです。",
  pronouns: "they/them",
  bioLinksJson: JSON.stringify(["https://example.com/e2e-self"]),
};

export const SEED_AUTOMATION_ITEMS: SeedAutomationItem[] = [
  {
    id: "rule_e2e_001",
    name: "E2E AFK → Busy",
    kind: "rule",
    isEnabled: true,
    triggerType: "friend_joined",
    conditionsJson: "[]",
    actionsJson: JSON.stringify([
      { type: "change_status", payload: { status: "busy" } },
    ]),
  },
  {
    id: "rule_e2e_002",
    name: "平日の朝にフレンド参加でステータスを変えるとても長いルール名",
    kind: "rule",
    isEnabled: false,
    triggerType: "schedule.tick",
    scheduleJson: JSON.stringify({
      weekdays: [1, 2, 3, 4, 5],
      hour: 8,
      minute: 30,
    }),
    conditionsJson: JSON.stringify([{ type: "vrchat_running" }]),
    actionsJson: JSON.stringify([
      { type: "change_status", payload: { status: "ask me" } },
      {
        type: "set_vrchat_window_size",
        payload: { width: 1920, height: 1080 },
        continueOnError: true,
      },
    ]),
  },
];

export const SEED_AUTOMATION_RUN_LOG = [
  {
    at: "2026-10-21 21:04",
    itemId: "rule_e2e_002",
    itemName: "平日の朝にフレンド参加でステータスを変えるとても長いルール名",
    eventType: "schedule.tick",
    success: false,
    actionsCompleted: 1,
    actionsTotal: 2,
    contextLabel:
      "とても長いコンテキストラベルで、狭い幅でもセル内で折り返すことを確認する文章です",
  },
];

export const SEED_VRCHAT_CONFIG = {
  cameraResWidth: 1920,
  cameraResHeight: 1080,
  screenshotResWidth: 1920,
  screenshotResHeight: 1080,
  pictureOutputFolder: "",
  pictureOutputSplitByDate: null,
  fpvSteadycamFov: 0,
  cacheDirectory: "",
  cacheSize: 0,
  cacheExpiryDelay: 0,
  disableRichPresence: null,
};

/** usr_e2e_test / usr_e2e_self 向け ResolveUserProfileNavigation の戻り値 */
export function seedUserProfileNavigation(
  vrcUserId: string,
): SeedUserProfileNavigation {
  if (vrcUserId === E2E_SELF_USER_ID) {
    return {
      user: { ...SEED_SELF_PROFILE },
      openInFriendsView: false,
      openInSelfProfile: true,
    };
  }
  if (vrcUserId === E2E_TEST_USER_ID) {
    return {
      user: {
        vrcUserId: E2E_TEST_USER_ID,
        displayName: E2E_TEST_USER_DISPLAY_NAME,
        status: "active",
        isFavorite: false,
        lastUpdated: "2025-06-01T09:00:00Z",
        statusDescription: "E2E プロフィール",
        bio: "E2E テスト用ユーザーです。",
      },
      openInFriendsView: false,
      openInSelfProfile: false,
    };
  }
  return {
    user: {
      vrcUserId,
      displayName: "",
      status: "",
      isFavorite: false,
      lastUpdated: "",
    },
    openInFriendsView: false,
    openInSelfProfile: false,
  };
}

export function filterScreenshotsByWorldId(
  list: SeedScreenshot[],
  worldId?: string,
): SeedScreenshot[] {
  if (!worldId?.trim()) return list;
  return list.filter((s) => s.worldId === worldId);
}

export function searchSeedScreenshots(
  list: SeedScreenshot[],
  filter: {
    worldId?: string;
    worldName?: string;
    dateFrom?: string;
    dateTo?: string;
  },
): SeedScreenshot[] {
  let result = list;
  if (filter.worldId?.trim()) {
    result = result.filter((s) => s.worldId === filter.worldId);
  }
  if (filter.worldName?.trim()) {
    const q = filter.worldName.trim().toLowerCase();
    result = result.filter((s) => s.worldName.toLowerCase().includes(q));
  }
  if (filter.dateFrom?.trim()) {
    const from = filter.dateFrom.trim();
    result = result.filter((s) => !s.takenAt || s.takenAt.slice(0, 10) >= from);
  }
  if (filter.dateTo?.trim()) {
    const to = filter.dateTo.trim();
    result = result.filter((s) => !s.takenAt || s.takenAt.slice(0, 10) <= to);
  }
  return result;
}

export function encountersByVrcUserId(
  list: SeedEncounter[],
  vrcUserId: string,
): SeedEncounter[] {
  return list.filter((e) => e.vrcUserId === vrcUserId);
}

export function encountersByWorldId(
  list: SeedEncounter[],
  worldId: string,
): SeedEncounter[] {
  return list.filter((e) => e.worldId === worldId);
}
