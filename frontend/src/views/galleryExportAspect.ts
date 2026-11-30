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

/** Display MB floored to one decimal (e.g. 4_994_816 → "4.9"). */
export function formatApproxMegabytes(byteSize: number): string {
  const mb = byteSize / 1_000_000;
  const floored = Math.floor(mb * 10) / 10;
  if (floored < 10) {
    return floored.toFixed(1);
  }
  return String(Math.floor(mb));
}
