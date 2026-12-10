/**
 * 遭遇ログの入室・退室列幅（px）。
 * `el-table-column` の `width` は数値 px のみ有効（`22ch` は `22` px と解釈される）。
 * `yyyy/MM/DD HH:mm:ss`（19 文字）+ セル余白向け。
 */
/** 狭いカード向け（プロフィールのアバター履歴など） */
export const ENCOUNTER_LOG_TIME_COL_WIDTH = 130;

/** アクティビティ遭遇ログ（`yyyy/MM/DD HH:mm` 向け） */
export const ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH = 148;

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

function parseEncounterInstant(iso: string): Date | null {
  const trimmed = iso.trim();
  if (!trimmed) return null;
  const d = new Date(trimmed);
  return Number.isNaN(d.getTime()) ? null : d;
}

export function sameLocalCalendarDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

/** アクティビティ遭遇ログ・入室列: `yyyy/MM/DD HH:mm` */
export function formatActivityEncounterJoinDisplay(iso: string): string | null {
  const d = parseEncounterInstant(iso);
  if (!d) return null;
  return `${d.getFullYear()}/${pad2(d.getMonth() + 1)}/${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

/** アクティビティ遭遇ログ・退室列（同日なら `HH:mm` のみ） */
export function formatActivityEncounterLeaveDisplay(
  joinedIso: string,
  leftIso: string,
): string | null {
  const joined = parseEncounterInstant(joinedIso);
  const left = parseEncounterInstant(leftIso);
  if (!joined || !left) return null;
  if (sameLocalCalendarDay(joined, left)) {
    return `${pad2(left.getHours())}:${pad2(left.getMinutes())}`;
  }
  return formatActivityEncounterJoinDisplay(leftIso);
}

/** ISO 時刻文字列をロケール付き表示用文字列にする（ギャラリー・動画等）。 */
export function formatEncounteredAt(
  iso: string,
  calendarLocale = "ja-JP",
): string {
  try {
    return new Date(iso).toLocaleString(calendarLocale);
  } catch {
    return iso;
  }
}

/** 遭遇ログ用: 端末ローカル時刻を `yyyy/MM/DD HH:mm:ss` で返す。不正・空は `null`。 */
export function formatEncounterLogTimestamp(iso: string): string | null {
  const trimmed = iso.trim();
  if (!trimmed) return null;
  const d = new Date(trimmed);
  if (Number.isNaN(d.getTime())) return null;
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}
