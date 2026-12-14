import type { Decorator } from "@storybook/vue3-vite";
import type {
  LocalPlayerModerationAccountDTO,
  LocalPlayerModerationEntryDTO,
  LocalPlayerModerationStatusDTO,
  UserCacheDTO,
} from "../../wails/app";
import { withWailsApp } from "../wailsDecorator";

export const sampleModerationStatus: LocalPlayerModerationStatusDTO = {
  supported: true,
  directory:
    "C:\\Users\\Example\\AppData\\LocalLow\\VRChat\\VRChat\\LocalPlayerModerations",
  directoryExists: true,
  vrchatRunning: false,
};

export const sampleModerationAccounts: LocalPlayerModerationAccountDTO[] = [
  {
    accountUserId: "usr_11111111-2222-3333-4444-555555555555",
    fileName: "usr_11111111-2222-3333-4444-555555555555-show-hide-user.vrcset",
    entryCount: 5,
  },
];

/** Mix of hide/show, unknown code, missing display name, and an opaque line. */
export const sampleModerationEntries: LocalPlayerModerationEntryDTO[] = [
  {
    rowId: "entry:usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
    vrcUserId: "usr_aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
    displayName: "Cached Friend",
    state: "hide",
    rawValue: "004",
    isOpaque: false,
  },
  {
    rowId: "entry:usr_bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    vrcUserId: "usr_bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    displayName: "",
    state: "show",
    rawValue: "005",
    isOpaque: false,
  },
  {
    rowId: "entry:usr_cccccccc-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    vrcUserId: "usr_cccccccc-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    displayName: "Encounter Log Name",
    state: "unknown",
    rawValue: "012",
    isOpaque: false,
  },
  {
    rowId: "raw:3",
    state: "unknown",
    isOpaque: true,
  },
  {
    rowId: "entry:usr_dddddddd-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    vrcUserId: "usr_dddddddd-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
    displayName: "Shown User",
    state: "show",
    rawValue: "005",
    isOpaque: false,
  },
];

const storySelfProfile = (accountUserId: string): UserCacheDTO => ({
  vrcUserId: accountUserId,
  displayName: "Local Account",
  status: "active",
  isFavorite: false,
  lastUpdated: "2026-12-01T00:00:00Z",
});

export type AvatarModerationsStoryParams = {
  status?: Partial<LocalPlayerModerationStatusDTO>;
  accounts?: LocalPlayerModerationAccountDTO[];
  entries?: LocalPlayerModerationEntryDTO[];
};

export function withAvatarModerationsWails(
  defaults: AvatarModerationsStoryParams = {},
): Decorator {
  return (story, context) => {
    const fromParameters = (context.parameters.avatarModerations ??
      {}) as AvatarModerationsStoryParams;

    const status: LocalPlayerModerationStatusDTO = {
      ...sampleModerationStatus,
      ...defaults.status,
      ...fromParameters.status,
    };
    const accounts =
      fromParameters.accounts ??
      defaults.accounts ??
      sampleModerationAccounts.map((a) => ({ ...a }));
    const entries =
      fromParameters.entries ??
      defaults.entries ??
      sampleModerationEntries.map((e) => ({ ...e }));

    const accountId = accounts[0]?.accountUserId ?? "";

    return withWailsApp({
      GetLocalPlayerModerationStatus: () => Promise.resolve({ ...status }),
      ListLocalPlayerModerationAccounts: () =>
        Promise.resolve(accounts.map((a) => ({ ...a }))),
      ListLocalPlayerModerationEntries: (_accountUserId: string) =>
        Promise.resolve(entries.map((e) => ({ ...e }))),
      SaveLocalPlayerModerationEntries: () => Promise.resolve(),
      GetSelfProfile: () => Promise.resolve(storySelfProfile(accountId)),
    })(story, context);
  };
}
