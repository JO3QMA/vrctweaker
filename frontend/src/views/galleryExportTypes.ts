import type {
  ScreenshotExportCropDTO,
  ScreenshotExportOptionsDTO,
} from "../wails/app";
import { cropForRatio } from "./galleryExportCrop";

/** X still-image upload limit (5,000,000 bytes). */
export const X_EXPORT_TARGET_BYTES = 5_000_000;

export type GalleryExportCropRatio =
  "original" | "16:9" | "4:3" | "1:1" | "9:16" | "free";

export type GalleryExportPreset = "x" | "original" | "custom";

export const LONG_EDGE_PRESETS = [
  { value: 0, key: "original" },
  { value: 4096, key: "4096" },
  { value: 2560, key: "2560" },
  { value: 1920, key: "1920" },
  { value: 1280, key: "1280" },
] as const;

export type GalleryExportFormState = {
  preset: GalleryExportPreset;
  cropRatio: GalleryExportCropRatio;
  crop: ScreenshotExportCropDTO;
  maxLongEdge: number;
  format: "jpeg" | "png";
  jpegQuality: number;
  outputDir: string;
};

export function defaultGalleryExportForm(
  width: number,
  height: number,
): GalleryExportFormState {
  const cropRatio: GalleryExportCropRatio = "16:9";
  return {
    preset: "x",
    cropRatio,
    crop: cropForRatio(width, height, cropRatio),
    maxLongEdge: 0,
    format: "jpeg",
    jpegQuality: 0,
    outputDir: "",
  };
}

export function toExportOptions(
  state: GalleryExportFormState,
): ScreenshotExportOptionsDTO {
  const autoMode = state.preset === "x";
  const crop = state.cropRatio === "original" ? undefined : { ...state.crop };
  const targetMaxBytes = state.preset === "x" ? X_EXPORT_TARGET_BYTES : 0;
  return {
    crop,
    maxLongEdge: state.maxLongEdge,
    format: state.format,
    jpegQuality: autoMode ? 0 : state.jpegQuality,
    targetMaxBytes,
    outputDir: state.outputDir,
    autoMode,
  };
}

export function isWithinXByteLimit(byteSize: number): boolean {
  return byteSize > 0 && byteSize <= X_EXPORT_TARGET_BYTES;
}

/** X timeline shows uncropped photos when aspect is between 2:1 and 3:4 (w/h). */
export function isXTimelineFriendlyAspect(
  width: number,
  height: number,
): boolean {
  if (width <= 0 || height <= 0) return false;
  const aspect = width / height;
  return aspect >= 3 / 4 && aspect <= 2;
}
