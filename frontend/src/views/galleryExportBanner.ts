import type { ScreenshotExportResultDTO } from "../wails/app";
import { formatApproxMegabytes } from "./galleryExportAspect";
import { exportNeedsAutoReduction } from "./galleryExportEstimate";

export type AutoReductionBannerKind =
  "quality" | "longEdge" | "both" | "fallback";

export function autoReductionBannerKind(
  estimate: ScreenshotExportResultDTO | null,
): AutoReductionBannerKind {
  if (!estimate || !exportNeedsAutoReduction(estimate)) {
    return "fallback";
  }
  const q = Boolean(estimate.autoReducedQuality);
  const e = Boolean(estimate.autoReducedLongEdge);
  if (q && e) return "both";
  if (q) return "quality";
  if (e) return "longEdge";
  return "both";
}

export function autoReductionBannerI18nKey(
  kind: AutoReductionBannerKind,
): string {
  switch (kind) {
    case "quality":
      return "gallery.exportOverBannerQuality";
    case "longEdge":
      return "gallery.exportOverBannerLongEdge";
    case "both":
      return "gallery.exportOverBannerBoth";
    default:
      return "gallery.exportOverBanner";
  }
}

export function autoReductionBannerParams(
  estimate: ScreenshotExportResultDTO,
): { size: string } | undefined {
  const raw = estimate.unadjustedByteSize ?? 0;
  if (raw <= 0) return undefined;
  return { size: formatApproxMegabytes(raw) };
}
