import type { ScreenshotExportCropDTO } from "../wails/app";
import { clampCrop, MIN_CROP_EDGE } from "./galleryExportCrop";
import type { GalleryExportCropRatio } from "./galleryExportTypes";

export { MIN_CROP_EDGE };

export type CropResizeHandle =
  "nw" | "ne" | "sw" | "se" | "n" | "s" | "e" | "w";

export function cropAspectRatio(ratio: GalleryExportCropRatio): number | null {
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

/** Move crop rect by dx/dy in source pixels. */
export function moveCrop(
  crop: ScreenshotExportCropDTO,
  dx: number,
  dy: number,
  sourceW: number,
  sourceH: number,
): ScreenshotExportCropDTO {
  return clampCrop(
    { ...crop, x: crop.x + dx, y: crop.y + dy },
    sourceW,
    sourceH,
    MIN_CROP_EDGE,
  );
}

/**
 * Resize using handle drag deltas (source pixels).
 * Fixed-ratio modes keep aspect; corners only (edges are free-mode only in UI).
 */
export function resizeCropByHandle(
  crop: ScreenshotExportCropDTO,
  handle: CropResizeHandle,
  deltaX: number,
  deltaY: number,
  sourceW: number,
  sourceH: number,
  cropRatio: GalleryExportCropRatio,
): ScreenshotExportCropDTO {
  const aspect = cropRatio === "free" ? null : cropAspectRatio(cropRatio);
  let { x, y, width, height } = crop;

  if (handle === "se") {
    width += deltaX;
    height += deltaY;
  } else if (handle === "sw") {
    x += deltaX;
    width -= deltaX;
    height += deltaY;
  } else if (handle === "ne") {
    y += deltaY;
    width += deltaX;
    height -= deltaY;
  } else if (handle === "nw") {
    x += deltaX;
    y += deltaY;
    width -= deltaX;
    height -= deltaY;
  } else if (handle === "e") {
    width += deltaX;
  } else if (handle === "w") {
    x += deltaX;
    width -= deltaX;
  } else if (handle === "s") {
    height += deltaY;
  } else if (handle === "n") {
    y += deltaY;
    height -= deltaY;
  }

  if (aspect != null && isCornerHandle(handle)) {
    const anchored = applyFixedAspectFromHandle(
      { x, y, width, height },
      handle,
      aspect,
      crop,
    );
    x = anchored.x;
    y = anchored.y;
    width = anchored.width;
    height = anchored.height;
  }

  return clampCrop({ x, y, width, height }, sourceW, sourceH, MIN_CROP_EDGE);
}

function isCornerHandle(handle: CropResizeHandle): boolean {
  return (
    handle === "nw" || handle === "ne" || handle === "sw" || handle === "se"
  );
}

function applyFixedAspectFromHandle(
  proposed: ScreenshotExportCropDTO,
  handle: CropResizeHandle,
  aspect: number,
  original: ScreenshotExportCropDTO,
): ScreenshotExportCropDTO {
  const anchor = anchorForHandle(handle, original);
  let width = Math.abs(proposed.width);
  let height = Math.abs(proposed.height);
  const dw = Math.abs(proposed.width - original.width);
  const dh = Math.abs(proposed.height - original.height);
  if (dw >= dh) {
    width = Math.max(MIN_CROP_EDGE, Math.round(width));
    height = Math.max(MIN_CROP_EDGE, Math.round(width / aspect));
  } else {
    height = Math.max(MIN_CROP_EDGE, Math.round(height));
    width = Math.max(MIN_CROP_EDGE, Math.round(height * aspect));
  }
  return rectFromAnchor(handle, anchor, width, height);
}

type Anchor = { x: number; y: number };

function anchorForHandle(
  handle: CropResizeHandle,
  crop: ScreenshotExportCropDTO,
): Anchor {
  switch (handle) {
    case "se":
      return { x: crop.x, y: crop.y };
    case "nw":
      return { x: crop.x + crop.width, y: crop.y + crop.height };
    case "ne":
      return { x: crop.x, y: crop.y + crop.height };
    case "sw":
      return { x: crop.x + crop.width, y: crop.y };
    default:
      return { x: crop.x, y: crop.y };
  }
}

function rectFromAnchor(
  handle: CropResizeHandle,
  anchor: Anchor,
  width: number,
  height: number,
): ScreenshotExportCropDTO {
  switch (handle) {
    case "se":
      return { x: anchor.x, y: anchor.y, width, height };
    case "nw":
      return {
        x: anchor.x - width,
        y: anchor.y - height,
        width,
        height,
      };
    case "ne":
      return { x: anchor.x, y: anchor.y - height, width, height };
    case "sw":
      return { x: anchor.x - width, y: anchor.y, width, height };
    default:
      return { x: anchor.x, y: anchor.y, width, height };
  }
}

/** Keyboard resize: grow/shrink from bottom-right (top-left fixed). */
export function resizeCropFromBottomRight(
  crop: ScreenshotExportCropDTO,
  dw: number,
  dh: number,
  cropRatio: GalleryExportCropRatio,
  sourceW: number,
  sourceH: number,
): ScreenshotExportCropDTO {
  return resizeCropByHandle(crop, "se", dw, dh, sourceW, sourceH, cropRatio);
}

export function projectedExportDimensions(
  crop: ScreenshotExportCropDTO,
  maxLongEdge: number,
  cropRatio: GalleryExportCropRatio,
  sourceW: number,
  sourceH: number,
): { width: number; height: number } {
  let w = crop.width;
  let h = crop.height;
  if (cropRatio === "original") {
    w = sourceW;
    h = sourceH;
  }
  if (maxLongEdge > 0) {
    const long = Math.max(w, h);
    if (long > maxLongEdge) {
      const scale = maxLongEdge / long;
      w = Math.round(w * scale);
      h = Math.round(h * scale);
    }
  }
  return { width: w, height: h };
}
