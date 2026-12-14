import type {
  LocalPlayerModerationAccountDTO,
  LocalPlayerModerationEntryDTO,
  LocalPlayerModerationStatusDTO,
} from "../../wails/app";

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
    entryCount: 2,
  },
];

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
];
