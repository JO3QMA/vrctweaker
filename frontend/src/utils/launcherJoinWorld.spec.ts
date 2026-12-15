import { describe, expect, it } from "vitest";
import { defaultLaunchArgs } from "./launcherLaunchArgs";
import {
  INSTANCE_TYPE_GROUP,
  INSTANCE_TYPE_PUBLIC,
  sanitizeJoinWorldFields,
} from "./launcherJoinWorld";

describe("sanitizeJoinWorldFields", () => {
  it("clears join fields when world id is empty", () => {
    const a = defaultLaunchArgs();
    a.joinWorldId = "";
    a.instanceType = "friendsPlus";
    const out = sanitizeJoinWorldFields(a);
    expect(out.instanceType).toBe("");
    expect(out.instanceOwnerId).toBe("");
  });

  it("clears owner on public", () => {
    const a = defaultLaunchArgs();
    a.joinWorldId = "wrld_11111111-1111-4111-8111-111111111111";
    a.instanceType = INSTANCE_TYPE_PUBLIC;
    a.instanceOwnerId = "usr_11111111-1111-4111-8111-111111111111";
    const out = sanitizeJoinWorldFields(a);
    expect(out.instanceOwnerId).toBe("");
  });

  it("defaults group access to members", () => {
    const a = defaultLaunchArgs();
    a.joinWorldId = "wrld_11111111-1111-4111-8111-111111111111";
    a.instanceType = INSTANCE_TYPE_GROUP;
    a.groupAccessType = "";
    const out = sanitizeJoinWorldFields(a);
    expect(out.groupAccessType).toBe("members");
  });
});
