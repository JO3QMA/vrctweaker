/** VRChat 8K export cap: long edge ≤7680 and short edge ≤4320 (portrait 4320×7680 ok). */
export const GALLERY_EXPORT_MAX_LONG_EDGE = 7680;
export const GALLERY_EXPORT_MAX_SHORT_EDGE = 4320;

export function galleryExportWithin8KCap(
  width: number,
  height: number,
): boolean {
  if (width <= 0 || height <= 0) return false;
  const long = Math.max(width, height);
  const short = Math.min(width, height);
  return (
    long <= GALLERY_EXPORT_MAX_LONG_EDGE &&
    short <= GALLERY_EXPORT_MAX_SHORT_EDGE
  );
}
