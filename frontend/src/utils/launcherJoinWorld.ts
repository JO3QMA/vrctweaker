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

export const VRC_WORLD_ID_PATTERN =
  /^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
export const VRC_USER_ID_PATTERN =
  /^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
export const VRC_GROUP_ID_PATTERN =
  /^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;

export const INSTANCE_ID_PATTERN = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

export function isJoinWorldConfigured(a: LaunchArgsParsedDTO): boolean {
  return (a.joinWorldId ?? "").trim() !== "";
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
  sanitizeJoinWorldFields(args);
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
