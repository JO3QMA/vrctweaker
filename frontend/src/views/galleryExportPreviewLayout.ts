import type { ScreenshotExportCropDTO } from "../wails/app";

export type LetterboxedPreviewLayout = {
  scale: number;
  offsetX: number;
  offsetY: number;
  displayW: number;
  displayH: number;
  containerW: number;
  containerH: number;
};

/** Map source pixels to on-screen layout inside object-fit: contain. */
export function letterboxedImageLayout(
  containerW: number,
  containerH: number,
  sourceW: number,
  sourceH: number,
): LetterboxedPreviewLayout {
  if (containerW <= 0 || containerH <= 0 || sourceW <= 0 || sourceH <= 0) {
    return {
      scale: 1,
      offsetX: 0,
      offsetY: 0,
      displayW: 0,
      displayH: 0,
      containerW,
      containerH,
    };
  }
  const scale = Math.min(containerW / sourceW, containerH / sourceH);
  const displayW = sourceW * scale;
  const displayH = sourceH * scale;
  const offsetX = (containerW - displayW) / 2;
  const offsetY = (containerH - displayH) / 2;
  return {
    scale,
    offsetX,
    offsetY,
    displayW,
    displayH,
    containerW,
    containerH,
  };
}

export function cropOverlayPx(
  crop: ScreenshotExportCropDTO,
  layout: LetterboxedPreviewLayout,
): { left: number; top: number; width: number; height: number } {
  const { scale, offsetX, offsetY } = layout;
  return {
    left: offsetX + crop.x * scale,
    top: offsetY + crop.y * scale,
    width: crop.width * scale,
    height: crop.height * scale,
  };
}

export function cropMaskPercentages(
  crop: ScreenshotExportCropDTO,
  layout: LetterboxedPreviewLayout,
): Record<string, string> {
  const box = cropOverlayPx(crop, layout);
  const { containerW, containerH } = layout;
  if (containerW <= 0 || containerH <= 0) return {};
  const pct = (v: number, total: number) => `${(v / total) * 100}%`;
  return {
    "--crop-x": pct(box.left, containerW),
    "--crop-y": pct(box.top, containerH),
    "--crop-w": pct(box.width, containerW),
    "--crop-h": pct(box.height, containerH),
  };
}
