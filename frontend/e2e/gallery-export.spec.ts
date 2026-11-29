import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  galleryExportFixtureInitScript,
  GALLERY_EXPORT_E2E_ESTIMATES,
  waitForExportDialogReady,
} from "./fixtures/gallery-export-e2e";

async function openExportDialog(page: import("@playwright/test").Page) {
  await page.goto("/#/gallery");
  const grid = page.getByTestId("gallery-grid-scroll");
  await expect(grid).toBeVisible({ timeout: 15_000 });
  await grid.locator(".grid-item").first().click();
  await page.getByTestId("gallery-detail-export").click();
  await expect(page.getByTestId("gallery-export-dialog")).toBeVisible();
}

test.describe("Gallery export dialog", () => {
  test.beforeEach(async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.addInitScript(getMockWailsInitScript());
  });

  test("1280 dark ok state", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await expect(page.getByTestId("gallery-export-preset-x")).toBeVisible();
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-dark.png",
      fullPage: false,
    });
  });

  test("768 dark stacked layout", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize({ width: 768, height: 900 });
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await expect(page.getByTestId("gallery-export-preview-col")).toBeVisible();
    await expect(page.getByTestId("gallery-export-settings")).toBeVisible();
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
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-768-dark.png",
      fullPage: false,
    });
  });

  test("1280 dark over-limit auto reduction", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("over3840"));
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    const est = GALLERY_EXPORT_E2E_ESTIMATES.over3840;
    await expect(page.getByTestId("gallery-export-over-banner")).toBeVisible({
      timeout: 10_000,
    });
    await expect(page.getByTestId("gallery-export-estimate")).toContainText(
      `3840×2160 → ${est.width}×${est.height}`,
    );
    await expect(page.getByTestId("gallery-export-limit-tag")).toHaveClass(
      /gallery-export-result-size--ok/,
    );
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-over-limit-1280-dark.png",
      fullPage: false,
    });
  });

  test("completion toast", async ({ page }) => {
    await page.addInitScript(galleryExportFixtureInitScript("ok1920"));
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await waitForExportDialogReady(page);
    await page.getByTestId("gallery-export-submit").click();
    await expect(page.getByTestId("gallery-export-dialog")).toBeHidden({
      timeout: 10_000,
    });
    const toastLink = page.getByTestId("gallery-export-toast-open-folder");
    await expect(toastLink).toBeVisible({ timeout: 10_000 });
    await expect(page.getByText("書き出しました")).toBeVisible();
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-toast-1280-dark.png",
      fullPage: false,
    });
  });
});
