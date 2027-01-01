export const GALLERY_ANIMATION_MAX_FRAMES = 30;
export const GALLERY_ANIMATION_MIN_FRAMES = 2;
export const GALLERY_NEARBY_WINDOWS_MINUTES = [1, 5, 15] as const;
export type GalleryNearbyWindowMinutes =
  (typeof GALLERY_NEARBY_WINDOWS_MINUTES)[number];

export type GalleryNearbyItem = {
  id: string;
  takenAt?: string;
  filePath?: string;
};

function takenAtMs(item: GalleryNearbyItem): number | null {
  if (!item.takenAt) return null;
  const ms = Date.parse(item.takenAt);
  return Number.isFinite(ms) ? ms : null;
}

/** Adds shots whose taken-at is within ±window of any currently selected shot. */
export function selectNearbyScreenshotIds(
  list: GalleryNearbyItem[],
  selectedIds: string[],
  windowMinutes: GalleryNearbyWindowMinutes,
  maxTotal = GALLERY_ANIMATION_MAX_FRAMES,
): string[] {
  const selected = new Set(selectedIds);
  if (selected.size === 0) return [];

  const anchors: number[] = [];
  for (const item of list) {
    if (!selected.has(item.id)) continue;
    const ms = takenAtMs(item);
    if (ms !== null) anchors.push(ms);
  }
  if (anchors.length === 0) {
    return selectedIds.filter((id) => list.some((item) => item.id === id));
  }

  const windowMs = windowMinutes * 60_000;
  const next = new Set(selected);
  const candidates = list
    .map((item) => {
      const ms = takenAtMs(item);
      if (ms === null) return null;
      let dist = Number.POSITIVE_INFINITY;
      for (const anchor of anchors) {
        const delta = Math.abs(ms - anchor);
        if (delta < dist) dist = delta;
      }
      return { item, ms, dist };
    })
    .filter(
      (row): row is { item: GalleryNearbyItem; ms: number; dist: number } => {
        if (row === null) return false;
        if (next.has(row.item.id)) return false;
        if (row.item.filePath && isGalleryGifPath(row.item.filePath))
          return false;
        return row.dist <= windowMs;
      },
    )
    .sort(
      (a, b) =>
        a.dist - b.dist || a.ms - b.ms || a.item.id.localeCompare(b.item.id),
    );

  for (const row of candidates) {
    if (next.size >= maxTotal) break;
    next.add(row.item.id);
  }

  const order = new Map(list.map((item, index) => [item.id, index]));
  return [...next].sort((a, b) => (order.get(a) ?? 0) - (order.get(b) ?? 0));
}

export function isGalleryGifPath(filePath: string): boolean {
  return filePath.replace(/\\/g, "/").toLowerCase().endsWith(".gif");
}

export function sortFramesByTakenAt<T extends GalleryNearbyItem>(
  frames: T[],
): T[] {
  return [...frames].sort((a, b) => {
    const am = takenAtMs(a);
    const bm = takenAtMs(b);
    if (am === null && bm === null) return a.id.localeCompare(b.id);
    if (am === null) return 1;
    if (bm === null) return -1;
    return am - bm || a.id.localeCompare(b.id);
  });
}
