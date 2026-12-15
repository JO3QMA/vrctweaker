import type { FormItemRule } from "element-plus";

export type FormRuleTranslator = (
  key: string,
  params?: Record<string, string>,
) => string;

const LINE_BREAK_FORBIDDEN = /[\n\r]/;
const COOKIES_FILE_FORBIDDEN = /[\n\r"']/;

export function pathLineHasForbiddenChars(value: string): boolean {
  return LINE_BREAK_FORBIDDEN.test(value);
}

export function cookiesFilePathHasForbiddenChars(value: string): boolean {
  return COOKIES_FILE_FORBIDDEN.test(value);
}

export function launchArgLineHasForbiddenChars(value: string): boolean {
  return LINE_BREAK_FORBIDDEN.test(value);
}

function requiredMessage(t: FormRuleTranslator): string {
  return t("formValidation.required");
}

function parseIntegerFieldValue(value: unknown): number | null | typeof NaN {
  if (value === null || value === undefined || value === "") {
    return null;
  }
  if (typeof value === "string" && value.trim() === "") {
    return null;
  }
  if (typeof value !== "number") {
    return NaN;
  }
  if (!Number.isFinite(value) || !Number.isInteger(value)) {
    return NaN;
  }
  return value;
}

export function requiredTrimmedRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback(new Error(requiredMessage(t)));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

/** Optional folder/file path: empty OK; non-empty must not contain line breaks. */
export function optionalPathLineRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value : String(value ?? "");
      if (!s.trim()) {
        callback();
        return;
      }
      if (pathLineHasForbiddenChars(s)) {
        callback(new Error(t("formValidation.pathInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

/** Cookies file path (yt-dlp): required; matches backend forbidden characters. */
export function cookiesFilePathRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback(new Error(requiredMessage(t)));
        return;
      }
      if (cookiesFilePathHasForbiddenChars(s)) {
        callback(new Error(t("formValidation.pathInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function integerMinRule(
  min: number,
  t: FormRuleTranslator,
): FormItemRule {
  return {
    type: "number",
    validator: (_rule, value, callback) => {
      const parsed = parseIntegerFieldValue(value);
      if (parsed === null) {
        callback(new Error(requiredMessage(t)));
        return;
      }
      if (typeof parsed !== "number" || Number.isNaN(parsed)) {
        callback(new Error(t("formValidation.integerRequired")));
        return;
      }
      if (parsed < min) {
        callback(
          new Error(t("formValidation.integerMin", { min: String(min) })),
        );
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function integerRangeRule(
  min: number,
  max: number,
  t: FormRuleTranslator,
): FormItemRule {
  return {
    type: "number",
    validator: (_rule, value, callback) => {
      const parsed = parseIntegerFieldValue(value);
      if (parsed === null) {
        callback(new Error(requiredMessage(t)));
        return;
      }
      if (typeof parsed !== "number" || Number.isNaN(parsed)) {
        callback(new Error(t("formValidation.integerRequired")));
        return;
      }
      if (parsed < min || parsed > max) {
        callback(
          new Error(
            t("formValidation.integerRange", {
              min: String(min),
              max: String(max),
            }),
          ),
        );
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

/** Single-line launch argument fragment (custom / OSC / MIDI / trackers). */
export function optionalLaunchArgLineRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value : String(value ?? "");
      if (!s.trim()) {
        callback();
        return;
      }
      if (launchArgLineHasForbiddenChars(s)) {
        callback(new Error(t("formValidation.launchArgInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

const VRC_USER_ID_PATTERN =
  /^usr_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const VRC_WORLD_ID_PATTERN =
  /^wrld_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const VRC_GROUP_ID_PATTERN =
  /^grp_[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const VRC_INSTANCE_SHORT_PATTERN = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

/** VRChat user id for local moderation keys (usr_ + UUID). */
export function optionalVrcWorldIdRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback();
        return;
      }
      if (!VRC_WORLD_ID_PATTERN.test(s)) {
        callback(new Error(t("formValidation.vrcWorldIdInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function optionalVrcInstanceShortRule(
  t: FormRuleTranslator,
): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback();
        return;
      }
      if (!VRC_INSTANCE_SHORT_PATTERN.test(s)) {
        callback(new Error(t("formValidation.vrcInstanceIdInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function joinWorldOwnerIdRule(
  t: FormRuleTranslator,
  getType: () => string,
  getJoinWorldId: () => string,
): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      if (!getJoinWorldId().trim()) {
        callback();
        return;
      }
      const type = getType().trim() || "public";
      if (type === "public") {
        callback();
        return;
      }
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback(new Error(t("formValidation.required")));
        return;
      }
      if (type === "group") {
        if (!VRC_GROUP_ID_PATTERN.test(s)) {
          callback(new Error(t("formValidation.vrcGroupIdInvalid")));
          return;
        }
      } else if (!VRC_USER_ID_PATTERN.test(s)) {
        callback(new Error(t("formValidation.vrcUserIdInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function moderationVrcUserIdRule(t: FormRuleTranslator): FormItemRule {
  return {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback(new Error(t("formValidation.required")));
        return;
      }
      // VRC_USER_ID_PATTERN implies no spaces/slashes and fixed length; pattern is the source of truth.
      if (!VRC_USER_ID_PATTERN.test(s)) {
        callback(new Error(t("formValidation.vrcUserIdInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  };
}

export function scheduleWeekdaysRule(t: FormRuleTranslator): FormItemRule {
  return {
    type: "array",
    validator: (_rule, value, callback) => {
      const days = Array.isArray(value) ? value : [];
      if (days.length === 0) {
        callback(new Error(t("formValidation.scheduleWeekdaysRequired")));
        return;
      }
      callback();
    },
    trigger: "change",
  };
}
