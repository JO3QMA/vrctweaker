/** World detail visit table: start column width (date + time, no seconds). */
export const WORLD_VISIT_TABLE_START_COL_WIDTH = 148;

/** Same width as start: end uses full datetime when the visit spans local days. */
export const WORLD_VISIT_TABLE_END_COL_WIDTH =
  WORLD_VISIT_TABLE_START_COL_WIDTH;

export const WORLD_VISIT_TABLE_INSTANCE_MIN_WIDTH = 108;

function parseLocalDate(iso: string): Date | null {
  const trimmed = iso.trim();
  if (!trimmed) return null;
  const d = new Date(trimmed);
  if (Number.isNaN(d.getTime())) return null;
  return d;
}

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

/** `yyyy/MM/DD HH:mm` in local time (no seconds). */
export function formatWorldVisitDateTime(iso: string): string | null {
  const d = parseLocalDate(iso);
  if (!d) return null;
  return `${d.getFullYear()}/${pad2(d.getMonth() + 1)}/${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function isSameLocalCalendarDay(a: Date, b: Date): boolean {
  return (
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
  );
}

/** End time: `HH:mm` when same local day as start; otherwise full `formatWorldVisitDateTime`. */
export function formatWorldVisitEndDateTime(
  endIso: string,
  startIso: string,
): string | null {
  const end = parseLocalDate(endIso);
  const start = parseLocalDate(startIso);
  if (!end) return null;
  if (start && isSameLocalCalendarDay(end, start)) {
    return `${pad2(end.getHours())}:${pad2(end.getMinutes())}`;
  }
  return formatWorldVisitDateTime(endIso);
}
