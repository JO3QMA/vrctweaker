import type { ScreenshotExportResultDTO } from "../wails/app";
import { X_EXPORT_TARGET_BYTES } from "./galleryExportTypes";

export function exportNeedsAutoReduction(
  estimate: ScreenshotExportResultDTO | null,
): boolean {
  if (!estimate) return false;
  const raw = estimate.unadjustedByteSize ?? 0;
  return raw > X_EXPORT_TARGET_BYTES;
}

export function exportWithinXLimit(
  estimate: ScreenshotExportResultDTO | null,
): boolean {
  if (!estimate) return false;
  return estimate.byteSize > 0 && estimate.byteSize <= X_EXPORT_TARGET_BYTES;
}
