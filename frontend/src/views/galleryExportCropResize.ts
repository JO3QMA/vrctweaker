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
  let proposedW = crop.width;
  let proposedH = crop.height;
  let x = crop.x;
  let y = crop.y;

  if (handle === "se") {
    proposedW += deltaX;
    proposedH += deltaY;
  } else if (handle === "sw") {
    x += deltaX;
    proposedW -= deltaX;
    proposedH += deltaY;
  } else if (handle === "ne") {
    y += deltaY;
    proposedW += deltaX;
    proposedH -= deltaY;
  } else if (handle === "nw") {
    x += deltaX;
    y += deltaY;
    proposedW -= deltaX;
    proposedH -= deltaY;
  } else if (handle === "e") {
    proposedW += deltaX;
  } else if (handle === "w") {
    x += deltaX;
    proposedW -= deltaX;
  } else if (handle === "s") {
    proposedH += deltaY;
  } else if (handle === "n") {
    y += deltaY;
    proposedH -= deltaY;
  }

  if (aspect != null && isCornerHandle(handle)) {
    return fitFixedAspectResize(
      crop,
      handle,
      proposedW,
      proposedH,
      aspect,
      sourceW,
      sourceH,
    );
  }

  return clampCrop(
    { x, y, width: proposedW, height: proposedH },
    sourceW,
    sourceH,
    MIN_CROP_EDGE,
  );
}

function isCornerHandle(handle: CropResizeHandle): boolean {
  return (
    handle === "nw" || handle === "ne" || handle === "sw" || handle === "se"
  );
}

/** Negative proposed sizes mean the handle crossed the anchor; clamp instead of abs-flip growth. */
function proposedEdgeFromDrag(proposed: number): number {
  return proposed < MIN_CROP_EDGE ? MIN_CROP_EDGE : proposed;
}

function fitFixedAspectResize(
  original: ScreenshotExportCropDTO,
  handle: CropResizeHandle,
  proposedW: number,
  proposedH: number,
  aspect: number,
  sourceW: number,
  sourceH: number,
): ScreenshotExportCropDTO {
  let width = proposedEdgeFromDrag(proposedW);
  let height = proposedEdgeFromDrag(proposedH);
  const dw = Math.abs(proposedW - original.width);
  const dh = Math.abs(proposedH - original.height);
  if (dw >= dh) {
    height = Math.max(MIN_CROP_EDGE, Math.round(width / aspect));
  } else {
    width = Math.max(MIN_CROP_EDGE, Math.round(height * aspect));
  }
  const anchor = anchorForHandle(handle, original);
  return constrainFixedAspect(
    rectFromAnchor(handle, anchor, width, height),
    handle,
    aspect,
    sourceW,
    sourceH,
  );
}

/** Shrink rect to fit inside source while keeping aspect (limiting axis). */
export function constrainFixedAspect(
  crop: ScreenshotExportCropDTO,
  handle: CropResizeHandle,
  aspect: number,
  sourceW: number,
  sourceH: number,
): ScreenshotExportCropDTO {
  let x = crop.x;
  let y = crop.y;
  let width = Math.max(MIN_CROP_EDGE, crop.width);
  let height = Math.max(MIN_CROP_EDGE, Math.round(width / aspect));
  if (Math.abs(width / height - aspect) > 0.02) {
    height = Math.max(MIN_CROP_EDGE, height);
    width = Math.max(MIN_CROP_EDGE, Math.round(height * aspect));
  }

  switch (handle) {
    case "se": {
      const maxW = sourceW - x;
      const maxH = sourceH - y;
      width = Math.min(width, maxW);
      height = Math.round(width / aspect);
      if (height > maxH) {
        height = maxH;
        width = Math.round(height * aspect);
      }
      break;
    }
    case "nw": {
      const brX = x + width;
      const brY = y + height;
      width = Math.min(width, brX);
      height = Math.round(width / aspect);
      if (height > brY) {
        height = brY;
        width = Math.round(height * aspect);
      }
      x = brX - width;
      y = brY - height;
      break;
    }
    case "ne": {
      const brY = y + height;
      const maxW = sourceW - x;
      width = Math.min(width, maxW);
      height = Math.round(width / aspect);
      if (height > brY) {
        height = brY;
        width = Math.round(height * aspect);
      }
      y = brY - height;
      break;
    }
    case "sw": {
      const brX = x + width;
      const maxH = sourceH - y;
      width = Math.min(width, brX);
      height = Math.round(width / aspect);
      if (height > maxH) {
        height = maxH;
        width = Math.round(height * aspect);
      }
      x = brX - width;
      break;
    }
    default:
      break;
  }

  width = Math.max(MIN_CROP_EDGE, width);
  height = Math.max(MIN_CROP_EDGE, Math.round(width / aspect));
  x = Math.max(0, Math.min(x, sourceW - width));
  y = Math.max(0, Math.min(y, sourceH - height));
  return { x, y, width, height };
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
