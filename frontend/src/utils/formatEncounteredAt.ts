/**
 * 遭遇ログの入室・退室列幅（px）。
 * `el-table-column` の `width` は数値 px のみ有効（`22ch` は `22` px と解釈される）。
 * `yyyy/MM/DD HH:mm:ss`（19 文字）+ セル余白向け。
 */
/** 狭いカード向け（プロフィールのアバター履歴など） */
export const ENCOUNTER_LOG_TIME_COL_WIDTH = 130;

/** 時刻列幅（`yyyy/MM/DD HH:mm` 向け: アクティビティ遭遇ログ・ワールド詳細訪問履歴など） */
export const LOCAL_DATETIME_MINUTE_COL_WIDTH = 148;

export interface LocalTimeRange {
  startIso: string;
  endIso: string;
}

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

function parseLocalDate(iso: string): Date | null {
  const trimmed = iso.trim();
  if (!trimmed) return null;
  const d = new Date(trimmed);
  return Number.isNaN(d.getTime()) ? null : d;
}

function isSameLocalCalendarDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

/** 端末ローカル時刻を `yyyy/MM/DD HH:mm` で返す（秒なし）。不正・空は `null`。 */
export function formatLocalDateTimeMinute(iso: string): string | null {
  const d = parseLocalDate(iso);
  if (!d) return null;
  return `${d.getFullYear()}/${pad2(d.getMonth() + 1)}/${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

/**
 * 開始〜終了ペアの終了側表示。
 * `startIso` と同じローカル暦日なら `HH:mm`、別日または `startIso` 不正時は `yyyy/MM/DD HH:mm` を返す。
 * 名前付きオブジェクト引数にすることで開始・終了の引数逆転を型レベルで防ぐ。
 */
export function formatLocalRangeEndMinute({
  startIso,
  endIso,
}: LocalTimeRange): string | null {
  const end = parseLocalDate(endIso);
  if (!end) return null;
  const start = parseLocalDate(startIso);
  if (start && isSameLocalCalendarDay(start, end)) {
    return `${pad2(end.getHours())}:${pad2(end.getMinutes())}`;
  }
  return formatLocalDateTimeMinute(endIso);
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
  const d = parseLocalDate(iso);
  if (!d) return null;
  return `${d.getFullYear()}/${pad2(d.getMonth() + 1)}/${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
}
