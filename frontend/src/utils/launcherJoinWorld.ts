import type { LaunchArgsParsedDTO } from "../wails/app";
import type { LaunchJoinFieldsDTO } from "../wails/app";

export const INSTANCE_TYPE_PUBLIC = "public";
export const INSTANCE_TYPE_FRIENDS_PLUS = "friendsPlus";
export const INSTANCE_TYPE_FRIENDS = "friends";
export const INSTANCE_TYPE_INVITE_PLUS = "invitePlus";
export const INSTANCE_TYPE_INVITE = "invite";
export const INSTANCE_TYPE_GROUP = "group";

export const GROUP_ACCESS_MEMBERS = "members";
export const GROUP_ACCESS_PUBLIC = "public";
export const GROUP_ACCESS_PLUS = "plus";

export const REGION_JP = "jp";
export const REGION_US_EAST = "use";
export const REGION_USW = "usw";
export const REGION_EU = "eu";

export const VRC_WORLD_ID_PATTERN =
  /^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
export const VRC_USER_ID_PATTERN =
  /^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
export const VRC_GROUP_ID_PATTERN =
  /^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;

/** VRChat instance short name (segment before `~` tags). */
export const VRC_INSTANCE_SHORT_PATTERN = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

export interface JoinWorldFieldSlice {
  joinWorldId: string;
  instanceId: string;
  instanceType: string;
  instanceRegion: string;
  instanceOwnerId: string;
  groupAccessType: string;
}

export function pickJoinWorldFields(
  a: LaunchArgsParsedDTO | JoinWorldFieldSlice,
): JoinWorldFieldSlice {
  return {
    joinWorldId: a.joinWorldId ?? "",
    instanceId: a.instanceId ?? "",
    instanceType: a.instanceType ?? "",
    instanceRegion: a.instanceRegion ?? "",
    instanceOwnerId: a.instanceOwnerId ?? "",
    groupAccessType: a.groupAccessType ?? "",
  };
}

export function assignJoinWorldFields(
  target: LaunchArgsParsedDTO | JoinWorldFieldSlice,
  fields: JoinWorldFieldSlice,
): void {
  target.joinWorldId = fields.joinWorldId;
  target.instanceId = fields.instanceId;
  target.instanceType = fields.instanceType;
  target.instanceRegion = fields.instanceRegion;
  target.instanceOwnerId = fields.instanceOwnerId;
  target.groupAccessType = fields.groupAccessType;
}

/** joinWorldId があるのに instanceType が空のとき Public を補う。 */
export function normalizeJoinWorldDefaults(slice: JoinWorldFieldSlice): void {
  if ((slice.joinWorldId ?? "").trim() && !(slice.instanceType ?? "").trim()) {
    slice.instanceType = INSTANCE_TYPE_PUBLIC;
  }
}

export function normalizeJoinWorldOnTypeChange(
  slice: JoinWorldFieldSlice,
  defaultOwnerId = "",
): void {
  const type = (slice.instanceType ?? "").trim() || INSTANCE_TYPE_PUBLIC;
  slice.instanceType = type;
  if (type === INSTANCE_TYPE_PUBLIC) {
    slice.instanceOwnerId = "";
    slice.groupAccessType = "";
  } else if (type === INSTANCE_TYPE_GROUP) {
    if (!slice.groupAccessType) {
      slice.groupAccessType = GROUP_ACCESS_MEMBERS;
    }
  } else {
    slice.groupAccessType = "";
    if (!(slice.instanceOwnerId ?? "").trim() && defaultOwnerId) {
      slice.instanceOwnerId = defaultOwnerId;
    }
  }
}

export function applyJoinFieldsToLaunchArgs(
  args: LaunchArgsParsedDTO,
  fields: LaunchJoinFieldsDTO,
): void {
  args.joinWorldId = fields.joinWorldId ?? "";
  args.instanceId = fields.instanceId ?? "";
  args.instanceType = fields.instanceType ?? "";
  args.instanceRegion = fields.instanceRegion ?? "";
  args.instanceOwnerId = fields.instanceOwnerId ?? "";
  args.groupAccessType = fields.groupAccessType ?? "";
  Object.assign(args, sanitizeJoinWorldFields(args));
}

export function sanitizeJoinWorldFields(
  a: LaunchArgsParsedDTO,
): LaunchArgsParsedDTO {
  const joinWorldId = (a.joinWorldId ?? "").trim();
  const instanceType = (a.instanceType ?? "").trim() || INSTANCE_TYPE_PUBLIC;
  const out = {
    ...a,
    joinWorldId,
    instanceId: (a.instanceId ?? "").trim(),
    instanceType,
    instanceRegion: (a.instanceRegion ?? "").trim(),
    instanceOwnerId: (a.instanceOwnerId ?? "").trim(),
    groupAccessType: (a.groupAccessType ?? "").trim(),
  };
  if (!joinWorldId) {
    out.instanceId = "";
    out.instanceType = "";
    out.instanceRegion = "";
    out.instanceOwnerId = "";
    out.groupAccessType = "";
    return out;
  }
  if (instanceType === INSTANCE_TYPE_PUBLIC) {
    out.instanceOwnerId = "";
    out.groupAccessType = "";
  } else if (instanceType !== INSTANCE_TYPE_GROUP) {
    out.groupAccessType = "";
  } else if (!out.groupAccessType) {
    out.groupAccessType = GROUP_ACCESS_MEMBERS;
  }
  return out;
}

/** Model と launchArgs の join-world 部分をサニタイズして揃える。 */
export function syncSanitizedJoinWorldFields(
  launchArgs: LaunchArgsParsedDTO,
  model: JoinWorldFieldSlice,
): void {
  const merged: LaunchArgsParsedDTO = {
    ...launchArgs,
    ...pickJoinWorldFields(model),
  };
  normalizeJoinWorldDefaults(merged);
  const sanitized = sanitizeJoinWorldFields(merged);
  assignJoinWorldFields(launchArgs, sanitized);
  assignJoinWorldFields(model, sanitized);
}
