import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const FIXTURE_DIR = path.join(
  path.dirname(fileURLToPath(import.meta.url)),
  "gallery-export",
);

export type GalleryExportEstimateSnap = {
  width: number;
  height: number;
  byteSize: number;
  unadjustedByteSize: number;
  autoReducedQuality: boolean;
  autoReducedLongEdge: boolean;
  jpegQuality: number;
};

export const GALLERY_EXPORT_E2E_ESTIMATES: Record<
  "ok1920" | "over3840",
  GalleryExportEstimateSnap
> = JSON.parse(
  fs.readFileSync(path.join(FIXTURE_DIR, "estimates.json"), "utf8"),
);

function jpegDataUrl(fileName: string): string {
  const buf = fs.readFileSync(path.join(FIXTURE_DIR, fileName));
  return `data:image/jpeg;base64,${buf.toString("base64")}`;
}

export const GALLERY_EXPORT_OK_THUMB = jpegDataUrl("ok-1920x1080-thumb.jpg");
export const GALLERY_EXPORT_OK_PREVIEW = jpegDataUrl("ok-1920x1080.jpg");
export const GALLERY_EXPORT_OVER_THUMB = jpegDataUrl("over-3840x2160.jpg");
export const GALLERY_EXPORT_OVER_PREVIEW = jpegDataUrl("over-3840x2160.jpg");

/** Browser init script: wire mock Wails export APIs to Go-derived fixture estimates. */
export function galleryExportFixtureInitScript(
  mode: "ok1920" | "over3840",
  opts?: { estimateDelayMs?: number; thumbOnlyPreview?: boolean },
): string {
  const delay = opts?.estimateDelayMs ?? 0;
  const thumbOnlyPreview = opts?.thumbOnlyPreview ?? false;
  const dims =
    mode === "ok1920"
      ? { width: 1920, height: 1080 }
      : { width: 3840, height: 2160 };
  const thumb =
    mode === "ok1920" ? GALLERY_EXPORT_OK_THUMB : GALLERY_EXPORT_OVER_THUMB;
  const preview =
    mode === "ok1920" ? GALLERY_EXPORT_OK_PREVIEW : GALLERY_EXPORT_OVER_PREVIEW;
  const estimate = GALLERY_EXPORT_E2E_ESTIMATES[mode];
  const dimsJson = JSON.stringify(dims);
  const thumbJson = JSON.stringify(thumb);
  const previewJson = JSON.stringify(preview);
  const estimateJson = JSON.stringify(estimate);

  return `(() => {
    const app = window.go?.wailsapp?.App;
    if (!app) return;
    const dims = ${dimsJson};
    const thumb = ${thumbJson};
    const preview = ${previewJson};
    const thumbOnlyPreview = ${thumbOnlyPreview};
    const estimate = ${estimateJson};
    app.GetScreenshotImageDimensions = () => Promise.resolve(dims);
    app.ScreenshotThumbnailDataURL = () => Promise.resolve(thumb);
    app.ScreenshotExportPreviewDataURL = () => {
      if (thumbOnlyPreview) return new Promise(() => {});
      return Promise.resolve(preview);
    };
    const estimateDelay = ${delay};
    app.EstimateScreenshotExport = (_id, opts) => {
      const run = () => {
        const c = opts?.crop;
        if (c && typeof c.width === "number" && typeof c.height === "number") {
          return {
            ...estimate,
            width: c.width,
            height: c.height,
          };
        }
        return estimate;
      };
      if (estimateDelay > 0) {
        return new Promise((resolve) =>
          setTimeout(() => resolve(run()), estimateDelay),
        );
      }
      return Promise.resolve(run());
    };
    app.ExportScreenshotForSharing = () =>
      Promise.resolve({
        outputPath: "/tmp/vrctweaker-exports/e2e_export.jpg",
        ...estimate,
      });
  })();`;
}

/** Wait until el-dialog open animation finished (opacity ~1). */
export async function waitForExportDialogReady(
  page: import("@playwright/test").Page,
) {
  const dialog = page.locator(".gallery-export-dialog");
  await dialog.waitFor({ state: "visible", timeout: 15_000 });
  await page.waitForFunction(() => {
    const root = document.querySelector(
      ".gallery-export-dialog",
    ) as HTMLElement | null;
    if (!root) return false;
    const overlay = root.closest(".el-overlay-dialog") as HTMLElement | null;
    const target = overlay ?? root;
    const opacity = Number.parseFloat(getComputedStyle(target).opacity);
    return opacity >= 0.99;
  });
  await page.getByTestId("gallery-export-preview-img").waitFor({
    state: "visible",
    timeout: 15_000,
  });
  await page
    .getByTestId("gallery-export-crop-box")
    .waitFor({ state: "visible", timeout: 15_000 });
  await page.getByTestId("gallery-export-limit-tag").waitFor({
    state: "visible",
    timeout: 15_000,
  });
}
