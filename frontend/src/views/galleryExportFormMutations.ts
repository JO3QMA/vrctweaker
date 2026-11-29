import { cropForRatio } from "./galleryExportCrop";
import type {
  GalleryExportCropRatio,
  GalleryExportFormState,
} from "./galleryExportTypes";

/** Crop/ratio changes keep the current preset (X向け includes ratio). */
export function applyCropRatioChange(
  form: GalleryExportFormState,
  ratio: GalleryExportCropRatio,
  sourceW: number,
  sourceH: number,
): GalleryExportFormState {
  return {
    ...form,
    cropRatio: ratio,
    crop: cropForRatio(sourceW, sourceH, ratio, form.crop),
  };
}

export function applyMaxLongEdgeChange(
  form: GalleryExportFormState,
  maxLongEdge: number,
): GalleryExportFormState {
  return {
    ...form,
    preset: "custom",
    maxLongEdge,
  };
}

export function applyFormatChange(
  form: GalleryExportFormState,
  format: "jpeg" | "png",
): GalleryExportFormState {
  return {
    ...form,
    preset: "custom",
    format,
  };
}
