import type { ScreenshotExportCropDTO } from "../wails/app";
import type { GalleryExportCropRatio } from "./galleryExportTypes";

export const MIN_CROP_EDGE = 64;

export function fullImageCrop(
  width: number,
  height: number,
): ScreenshotExportCropDTO {
  return { x: 0, y: 0, width, height };
}

export function cropForRatio(
  sourceW: number,
  sourceH: number,
  ratio: GalleryExportCropRatio,
  current?: ScreenshotExportCropDTO,
): ScreenshotExportCropDTO {
  if (ratio === "original") {
    return fullImageCrop(sourceW, sourceH);
  }
  if (ratio === "free" && current) {
    return clampCrop(current, sourceW, sourceH, MIN_CROP_EDGE);
  }
  const target = parseRatio(ratio);
  if (!target) {
    return fullImageCrop(sourceW, sourceH);
  }
  let cropW = sourceW;
  let cropH = Math.round(cropW / target);
  if (cropH > sourceH) {
    cropH = sourceH;
    cropW = Math.round(cropH * target);
  }
  const x = Math.max(0, Math.floor((sourceW - cropW) / 2));
  const y = Math.max(0, Math.floor((sourceH - cropH) / 2));
  return clampCrop(
    { x, y, width: cropW, height: cropH },
    sourceW,
    sourceH,
    MIN_CROP_EDGE,
  );
}

function parseRatio(ratio: GalleryExportCropRatio): number | null {
  switch (ratio) {
    case "16:9":
      return 16 / 9;
    case "4:3":
      return 4 / 3;
    case "1:1":
      return 1;
    case "9:16":
      return 9 / 16;
    default:
      return null;
  }
}

export function clampCrop(
  crop: ScreenshotExportCropDTO,
  sourceW: number,
  sourceH: number,
  minEdge = MIN_CROP_EDGE,
): ScreenshotExportCropDTO {
  let { x, y, width, height } = crop;
  const min = Math.min(minEdge, sourceW, sourceH);
  if (width < min) width = min;
  if (height < min) height = min;
  if (width > sourceW) width = sourceW;
  if (height > sourceH) height = sourceH;
  if (x < 0) x = 0;
  if (y < 0) y = 0;
  if (x + width > sourceW) x = sourceW - width;
  if (y + height > sourceH) y = sourceH - height;
  if (width < min) {
    width = min;
    x = Math.max(0, Math.min(x, sourceW - width));
  }
  if (height < min) {
    height = min;
    y = Math.max(0, Math.min(y, sourceH - height));
  }
  return { x, y, width, height };
}

export function nudgeCrop(
  crop: ScreenshotExportCropDTO,
  dx: number,
  dy: number,
  sourceW: number,
  sourceH: number,
): ScreenshotExportCropDTO {
  return clampCrop(
    {
      ...crop,
      x: crop.x + dx,
      y: crop.y + dy,
    },
    sourceW,
    sourceH,
    MIN_CROP_EDGE,
  );
}

export function cropKeyboardStep(altKey: boolean): number {
  return altKey ? 1 : 10;
}
