import { test, expect, devices } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  galleryExportFixtureInitScript,
  GALLERY_EXPORT_E2E_ESTIMATES,
  waitForExportDialogReady,
} from "./fixtures/gallery-export-e2e";

const VIEWPORT_1280 = { width: 1280, height: 800 };
const VIEWPORT_768 = { width: 768, height: 1024 };

async function openExportDialog(page: import("@playwright/test").Page) {
  await page.goto("/#/gallery");
  const grid = page.getByTestId("gallery-grid-scroll");
  await expect(grid).toBeVisible({ timeout: 15_000 });
  await grid.locator(".grid-item").first().click();
  await page.getByTestId("gallery-detail-export").click();
  await expect(page.getByTestId("gallery-export-dialog")).toBeVisible();
}

const CROP_ALIGN_TOL_PX = 1;

async function assertCropMatchesImageFit(
  page: import("@playwright/test").Page,
  mode: "full" | "1:1-max",
) {
  const fit = page.getByTestId("gallery-export-preview-img-fit");
  const crop = page.getByTestId("gallery-export-crop-box");
  await expect(fit).toBeVisible();
  await expect(crop).toBeVisible();
  const fb = await fit.boundingBox();
  const cb = await crop.boundingBox();
  expect(fb && cb).toBeTruthy();
  if (!fb || !cb) return;
  const close = (a: number, b: number) => Math.abs(a - b) <= CROP_ALIGN_TOL_PX;
  if (mode === "full") {
    expect(close(fb.x, cb.x)).toBe(true);
    expect(close(fb.y, cb.y)).toBe(true);
    expect(close(fb.width, cb.width)).toBe(true);
    expect(close(fb.height, cb.height)).toBe(true);
  } else {
    expect(close(fb.y, cb.y)).toBe(true);
    expect(close(fb.y + fb.height, cb.y + cb.height)).toBe(true);
    expect(close(fb.height, cb.height)).toBe(true);
    expect(Math.abs(cb.width - cb.height)).toBeLessThanOrEqual(
      CROP_ALIGN_TOL_PX,
    );
  }
}

async function assertFooterInViewport(page: import("@playwright/test").Page) {
  const cancel = page.getByTestId("gallery-export-cancel");
  const submit = page.getByTestId("gallery-export-submit");
  await expect(cancel).toBeVisible();
  await expect(submit).toBeVisible();
  const vh = page.viewportSize()?.height ?? 0;
  for (const btn of [cancel, submit]) {
    const box = await btn.boundingBox();
    expect(box).toBeTruthy();
    if (box) {
      expect(box.y).toBeGreaterThanOrEqual(0);
      expect(box.y + box.height).toBeLessThanOrEqual(vh + 1);
    }
  }
}

test.describe("Gallery export dialog", () => {
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.addInitScript(getMockWailsInitScript());
  });

  test("1280 dark ok state", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await expect(
      page.locator(".gallery-export-dialog .el-dialog__title"),
    ).toHaveText("リサイズ・クロップ");
    await expect(page.getByTestId("gallery-export-preset-x")).toBeVisible();
    await assertFooterInViewport(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-dark.png",
      fullPage: false,
    });
  });

  test("1280 1:1 crop frame visible", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await expect(page.getByTestId("gallery-export-crop-box")).toBeVisible();
    await expect(page.getByTestId("gallery-export-preset-x")).toHaveClass(
      /gallery-export-chip--selected/,
    );
    await expect(page.getByTestId("gallery-export-crop-dim")).toHaveText(
      "1080×1080",
    );
    await expect(page.getByTestId("gallery-export-estimate")).toContainText(
      "1920×1080 → 1080×1080",
    );
    await page.waitForTimeout(400);
    await assertFooterInViewport(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-crop-1x1.png",
      fullPage: false,
    });
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-preview-padding.png",
      fullPage: false,
    });
  });

  test("768 dark stacked layout", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_768);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await expect(page.getByTestId("gallery-export-preview-col")).toBeVisible();
    await expect(page.getByTestId("gallery-export-settings")).toBeVisible();
    await expect(page.getByTestId("gallery-export-estimate")).toBeVisible();
    const previewBox = await page
      .getByTestId("gallery-export-preview-col")
      .boundingBox();
    const settingsBox = await page
      .getByTestId("gallery-export-settings")
      .boundingBox();
    const footerBox = await page
      .locator(".gallery-export-dialog .el-dialog__footer")
      .boundingBox();
    expect(previewBox && settingsBox && footerBox).toBeTruthy();
    if (previewBox && settingsBox && footerBox) {
      expect(previewBox.y).toBeLessThan(settingsBox.y);
      expect(footerBox.y).toBeGreaterThan(settingsBox.y);
    }
    await assertFooterInViewport(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-768-dark.png",
      fullPage: false,
    });
  });

  test("1280 dark over-limit auto reduction", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("over3840"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    const est = GALLERY_EXPORT_E2E_ESTIMATES.over3840;
    await expect(page.getByTestId("gallery-export-over-banner")).toContainText(
      "画質を自動で下げます",
    );
    await expect(page.getByTestId("gallery-export-estimate")).toContainText(
      `3840×2160 → ${est.width}×${est.height}`,
    );
    await expect(page.getByTestId("gallery-export-limit-tag")).toHaveClass(
      /gallery-export-result-size--ok/,
    );
    await assertFooterInViewport(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-over-limit-1280-dark.png",
      fullPage: false,
    });
  });

  test("completion toast", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-submit").click();
    await expect(page.getByTestId("gallery-export-dialog")).toBeHidden({
      timeout: 10_000,
    });
    const toast = page.locator(".el-message--success").last();
    await expect(toast).toBeVisible({ timeout: 10_000 });
    await expect(toast.locator(".el-message__icon")).toHaveCount(1);
    const toastLink = page.getByTestId("gallery-export-toast-open-folder");
    await expect(toastLink).toBeVisible();
    await expect(page.getByText("書き出しました")).toBeVisible();
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-toast-1280-dark.png",
      fullPage: false,
    });
  });

  test("detail panel action buttons with Join", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize({ width: 1280, height: 1000 });
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });
    await grid.locator(".grid-item").first().click();
    const folder = page.getByTestId("gallery-detail-open-folder");
    const exportBtn = page.getByTestId("gallery-detail-export");
    const join = page.getByTestId("gallery-detail-join");
    await expect(folder).toBeVisible();
    await expect(exportBtn).toBeVisible();
    await expect(exportBtn).toHaveText("リサイズ・クロップ");
    await expect(join).toBeVisible();
    await exportBtn.scrollIntoViewIfNeeded();
    const folderBox = await folder.boundingBox();
    const exportBox = await exportBtn.boundingBox();
    const joinBox = await join.boundingBox();
    expect(folderBox && exportBox && joinBox).toBeTruthy();
    if (folderBox && exportBox && joinBox) {
      expect(folderBox.y).toBeLessThan(exportBox.y);
      expect(exportBox.y).toBeLessThan(joinBox.y);
    }
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-detail-panel-buttons.png",
      fullPage: false,
    });
  });

  test("preview natural size meets DPR", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    const img = page.getByTestId("gallery-export-preview-img");
    const check = await img.evaluate((el: HTMLImageElement) => {
      const dpr = window.devicePixelRatio || 1;
      return {
        natural: el.naturalWidth,
        need: Math.ceil(el.clientWidth * dpr),
      };
    });
    expect(check.natural).toBeGreaterThanOrEqual(check.need);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-sharp-preview.png",
      fullPage: false,
    });
  });

  test("crop keyboard and scroll stable", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await page.waitForTimeout(200);
    const crop = page.getByTestId("gallery-export-crop-box");
    await crop.click();
    await expect(crop).toBeFocused();
    const boxBefore = await crop.boundingBox();
    const scrollBefore = await page
      .locator(".gallery-export-body")
      .evaluate((el) => el.scrollTop);
    for (let i = 0; i < 6; i++) {
      await page.keyboard.press("ArrowRight");
    }
    await expect
      .poll(async () => (await crop.boundingBox())?.x ?? 0)
      .not.toBe(boxBefore?.x ?? -1);
    const dim = page.getByTestId("gallery-export-crop-dim");
    const dimBefore = await dim.textContent();
    for (let i = 0; i < 5; i++) {
      await page.keyboard.press("Shift+ArrowLeft");
    }
    await expect(dim).not.toHaveText(dimBefore ?? "");
    const scrollAfter = await page
      .locator(".gallery-export-body")
      .evaluate((el) => el.scrollTop);
    expect(scrollAfter).toBe(scrollBefore);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-crop-focused.png",
      fullPage: false,
    });
  });

  test("1280 crop box aligns with rendered image at max crop", async ({
    page,
  }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-16:9").click();
    await page.waitForTimeout(250);
    await assertCropMatchesImageFit(page, "full");
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await page.waitForTimeout(250);
    await assertCropMatchesImageFit(page, "1:1-max");
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-crop-alignment.png",
      fullPage: false,
    });
  });

  test("corner resize 1:1", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    const dim = page.getByTestId("gallery-export-crop-dim");
    await expect(dim).toHaveText("1080×1080");
    const handle = page.locator('[data-handle="se"]');
    const hb = await handle.boundingBox();
    expect(hb).toBeTruthy();
    if (!hb) return;
    const cx = hb.x + hb.width / 2;
    const cy = hb.y + hb.height / 2;
    await page.mouse.move(cx, cy);
    await page.mouse.down();
    await page.mouse.move(cx + 120, cy + 120);
    await page.mouse.up();
    await page.waitForTimeout(200);
    await expect(dim).toHaveText("1080×1080");
    const parsed = await dim.textContent();
    const m = parsed?.match(/^(\d+)×(\d+)$/);
    expect(m).toBeTruthy();
    if (m) {
      const w = Number(m[1]);
      const h = Number(m[2]);
      expect(w).toBe(h);
    }
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-crop-1x1-enlarged.png",
      fullPage: false,
    });
  });

  test("free edge resize", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await page.getByTestId("gallery-export-ratio-free").click();
    const dim = page.getByTestId("gallery-export-crop-dim");
    const start = await dim.textContent();
    const handle = page.locator('[data-handle="e"]');
    const hb = await handle.boundingBox();
    expect(hb).toBeTruthy();
    if (!hb) return;
    await page.mouse.move(hb.x + hb.width / 2, hb.y + hb.height / 2);
    await page.mouse.down();
    await page.mouse.move(hb.x + hb.width / 2 + 40, hb.y + hb.height / 2);
    await page.mouse.up();
    await page.waitForTimeout(200);
    await expect(dim).not.toHaveText(start ?? "");
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-free-resize.png",
      fullPage: false,
    });
  });

  test("export waits for estimate then shows loading", async ({ page }) => {
    await page.addInitScript(
      galleryExportFixtureInitScript("ok1920", { estimateDelayMs: 2200 }),
    );
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await expect(
      page.getByTestId("gallery-export-estimating-badge"),
    ).toBeVisible();
    const submit = page.getByTestId("gallery-export-submit");
    await expect(submit).toBeEnabled();
    await submit.click();
    await expect
      .poll(async () => {
        const cls = await submit.getAttribute("class");
        return cls?.includes("is-loading") ?? false;
      })
      .toBe(true);
    await expect(page.getByTestId("gallery-export-dialog")).toBeHidden({
      timeout: 20_000,
    });
  });

  test("crop at top edge keeps handles visible", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    const crop = page.getByTestId("gallery-export-crop-box");
    await crop.click();
    for (let i = 0; i < 40; i++) {
      await page.keyboard.press("ArrowUp");
    }
    const nw = page.locator('[data-handle="nw"]');
    const nb = await nw.boundingBox();
    const preview = await page
      .getByTestId("gallery-export-preview")
      .boundingBox();
    expect(nb && preview).toBeTruthy();
    if (nb && preview) {
      expect(nb.y).toBeGreaterThanOrEqual(preview.y - 1);
      expect(nb.y + nb.height).toBeLessThanOrEqual(
        preview.y + preview.height + 1,
      );
    }
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-crop-top-handles.png",
      fullPage: false,
    });
  });

  test("sharp preview vs thumb-only comparison", async ({ browser }) => {
    const ctxOpts = {
      ...devices["Desktop Chrome"],
      viewport: VIEWPORT_1280,
      deviceScaleFactor: 2,
    };
    const cropRegion = async (page: import("@playwright/test").Page) => {
      const img = page.getByTestId("gallery-export-preview-img");
      await img.waitFor({ state: "visible" });
      const box = await img.boundingBox();
      expect(box).toBeTruthy();
      if (!box) return Buffer.from("");
      const clip = {
        x: box.x + box.width * 0.35,
        y: box.y + box.height * 0.22,
        width: Math.min(140, box.width * 0.28),
        height: Math.min(140, box.height * 0.28),
      };
      return await page.screenshot({ clip, type: "png" });
    };

    const sharpCtx = await browser.newContext(ctxOpts);
    const sharpPage = await sharpCtx.newPage();
    await sharpPage.emulateMedia({ reducedMotion: "reduce" });
    await sharpPage.addInitScript(getMockWailsInitScript());
    await sharpPage.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await openExportDialog(sharpPage);
    await waitForExportDialogReady(sharpPage);
    const img = sharpPage.getByTestId("gallery-export-preview-img");
    await expect
      .poll(async () => {
        return img.evaluate((el: HTMLImageElement) => el.naturalWidth);
      })
      .toBeGreaterThan(500);
    const sharpBuf = await cropRegion(sharpPage);
    await sharpCtx.close();

    const thumbCtx = await browser.newContext(ctxOpts);
    const thumbPage = await thumbCtx.newPage();
    await thumbPage.emulateMedia({ reducedMotion: "reduce" });
    await thumbPage.addInitScript(getMockWailsInitScript());
    await thumbPage.addInitScript(
      galleryExportFixtureInitScript("ok1920", { thumbOnlyPreview: true }),
    );
    await openExportDialog(thumbPage);
    await waitForExportDialogReady(thumbPage);
    await thumbPage.waitForTimeout(400);
    const thumbBuf = await cropRegion(thumbPage);
    await thumbCtx.close();

    const stitchPage = await browser.newPage();
    const combined = await stitchPage.evaluate(
      async ({ left, right }) => {
        const load = (b64: string) =>
          new Promise<HTMLImageElement>((resolve, reject) => {
            const i = new Image();
            i.onload = () => resolve(i);
            i.onerror = reject;
            i.src = `data:image/png;base64,${b64}`;
          });
        const l = await load(left);
        const r = await load(right);
        const h = Math.max(l.height, r.height);
        const w = l.width + r.width + 12;
        const c = document.createElement("canvas");
        c.width = w;
        c.height = h + 36;
        const ctx = c.getContext("2d")!;
        ctx.fillStyle = "#0b1018";
        ctx.fillRect(0, 0, c.width, c.height);
        ctx.fillStyle = "#c8d0dc";
        ctx.font = "14px sans-serif";
        ctx.fillText("sharp preview (hi-res)", 8, 18);
        ctx.fillText("thumb stretched (legacy)", l.width + 20, 18);
        ctx.drawImage(l, 0, 28);
        ctx.drawImage(r, l.width + 12, 28);
        return c.toDataURL("image/png").split(",")[1]!;
      },
      {
        left: sharpBuf.toString("base64"),
        right: thumbBuf.toString("base64"),
      },
    );
    await stitchPage.close();
    const fs = await import("node:fs");
    fs.writeFileSync(
      "/opt/cursor/artifacts/export-preview-sharp-vs-thumb-2x.png",
      Buffer.from(combined, "base64"),
    );
  });

  test("close while estimating then reopen allows export", async ({ page }) => {
    await page.addInitScript(
      galleryExportFixtureInitScript("ok1920", { estimateDelayMs: 2000 }),
    );
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await expect(
      page.getByTestId("gallery-export-estimating-badge"),
    ).toBeVisible();
    await page.getByTestId("gallery-export-cancel").click();
    await expect(page.getByTestId("gallery-export-dialog")).toBeHidden();
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await expect(page.getByTestId("gallery-export-submit")).toBeEnabled();
    await page.getByTestId("gallery-export-submit").click();
    await expect(page.getByText(/書き出しました|exported/i)).toBeVisible({
      timeout: 15_000,
    });
  });

  test("estimating state layout", async ({ page }) => {
    await page.addInitScript(
      galleryExportFixtureInitScript("ok1920", { estimateDelayMs: 2500 }),
    );
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    const result = page.getByTestId("gallery-export-estimate");
    const h0 = await result.evaluate((el) => el.getBoundingClientRect().height);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await expect(
      page.getByTestId("gallery-export-estimating-badge"),
    ).toBeVisible();
    const h1 = await result.evaluate((el) => el.getBoundingClientRect().height);
    expect(Math.abs(h1 - h0)).toBeLessThan(2);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-estimating.png",
      fullPage: false,
    });
  });

  test("1280 estimate failed with dialog fully open", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.addInitScript(() => {
      const app = window.go?.wailsapp?.App;
      if (!app) return;
      let calls = 0;
      const ok = app.EstimateScreenshotExport;
      app.EstimateScreenshotExport = (id, opts) => {
        calls += 1;
        if (calls === 1) {
          return ok.call(app, id, opts);
        }
        return Promise.reject(new Error("e2e estimate failed"));
      };
    });
    await page.setViewportSize(VIEWPORT_1280);
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-ratio-1:1").click();
    await expect(
      page.getByTestId("gallery-export-estimate-failed"),
    ).toBeVisible({ timeout: 15_000 });
    await expect(page.getByTestId("gallery-export-dialog")).toBeVisible();
    await page.waitForTimeout(400);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-estimate-failed.png",
      fullPage: false,
    });
  });
});
