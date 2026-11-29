import { test, expect } from "@playwright/test";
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
});
