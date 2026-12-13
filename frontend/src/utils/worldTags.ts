import { KNOWN_LANGUAGE_TAG_IDS, type UserTagTranslateFn } from "./vrcUserTags";

const AUTHOR_TAG_PREFIX = "author_tag_";
const SYSTEM_TAG_PREFIX = "system_";
const ADMIN_TAG_PREFIX = "admin_";

/** VRChat internal / moderation tags — hidden when enough author tags exist. */
export function isInternalWorldSystemTag(tag: string): boolean {
  const trimmed = tag.trim();
  return (
    trimmed.startsWith(SYSTEM_TAG_PREFIX) ||
    trimmed.startsWith(ADMIN_TAG_PREFIX)
  );
}

function humanizeTagSuffix(suffix: string, capitalize = true): string {
  const s = suffix.trim().replace(/_/g, " ");
  if (!s) return "";
  return capitalize ? s.charAt(0).toUpperCase() + s.slice(1) : s;
}

function authorTagLabel(suffix: string): string {
  return humanizeTagSuffix(suffix, false);
}

export function formatWorldTagLabel(
  tag: string,
  t?: UserTagTranslateFn,
): string {
  const raw = tag.trim();
  if (!raw) return "";

  if (raw.startsWith(AUTHOR_TAG_PREFIX)) {
    return authorTagLabel(raw.slice(AUTHOR_TAG_PREFIX.length));
  }

  if (KNOWN_LANGUAGE_TAG_IDS.has(raw) && t) {
    const key = `userDetail.userTags.${raw}.label`;
    const label = t(key);
    if (label !== key) return label;
  }

  if (raw.startsWith(SYSTEM_TAG_PREFIX)) {
    return humanizeTagSuffix(raw.slice(SYSTEM_TAG_PREFIX.length));
  }
  if (raw.startsWith(ADMIN_TAG_PREFIX)) {
    return humanizeTagSuffix(raw.slice(ADMIN_TAG_PREFIX.length));
  }

  return humanizeTagSuffix(raw);
}

export type WorldTagChip = {
  id: string;
  label: string;
};

/** When total tag count exceeds this, author tags are shown without system/admin chips. */
const HIDE_SYSTEM_WHEN_TOTAL_TAG_COUNT_OVER = 8;

/**
 * Picks tags for display chips and applies VRChat prefix stripping on labels.
 */
export function buildWorldTagChips(
  tags: readonly string[],
  t: UserTagTranslateFn,
): WorldTagChip[] {
  const cleaned = tags.map((x) => x.trim()).filter(Boolean);
  const nonSystem = cleaned.filter((id) => !isInternalWorldSystemTag(id));
  const includeSystem =
    cleaned.length <= HIDE_SYSTEM_WHEN_TOTAL_TAG_COUNT_OVER ||
    nonSystem.length === 0;
  const visible = includeSystem ? cleaned : nonSystem;

  const seenLabels = new Set<string>();
  const out: WorldTagChip[] = [];
  for (const id of visible) {
    const label = formatWorldTagLabel(id, t);
    if (!label) continue;
    const dedupeKey = label.toLocaleLowerCase();
    if (seenLabels.has(dedupeKey)) continue;
    seenLabels.add(dedupeKey);
    out.push({ id, label });
  }
  return out;
}
