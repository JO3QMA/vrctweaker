import { cropForRatio } from "./galleryExportCrop";
import {
  isXTimelineFriendlyAspect,
  type GalleryExportCropRatio,
} from "./galleryExportTypes";

export function ratioShowsTimelineCheck(
  ratio: GalleryExportCropRatio,
  sourceW: number,
  sourceH: number,
): boolean {
  if (ratio === "free" || ratio === "9:16") {
    return false;
  }
  if (ratio === "original") {
    return isXTimelineFriendlyAspect(sourceW, sourceH);
  }
  const c = cropForRatio(sourceW, sourceH, ratio);
  return isXTimelineFriendlyAspect(c.width, c.height);
}

export function formatApproxMegabytes(byteSize: number): string {
  const mb = byteSize / 1_000_000;
  if (mb < 10) {
    return mb.toFixed(1);
  }
  return String(Math.round(mb));
}
