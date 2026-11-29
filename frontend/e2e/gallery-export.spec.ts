import path from "node:path";
import { fileURLToPath } from "node:url";
import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

const MOCK_HTML = path.join(
  path.dirname(fileURLToPath(import.meta.url)),
  "fixtures",
  "vrct-mock-13",
  "export-dialog.html",
);

function overEstimatePatch() {
  return `(() => {
    const app = window.go?.wailsapp?.App;
    if (!app) return;
    app.EstimateScreenshotExport = () =>
      Promise.resolve({
        width: 3840,
        height: 2160,
        byteSize: 6400000,
        jpegQuality: 82,
      });
    app.GetScreenshotImageDimensions = () =>
      Promise.resolve({ width: 3840, height: 2160 });
  })();`;
}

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
    await page.addInitScript(getMockWailsInitScript());
  });

  test("1280 dark ok state", async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await expect(page.getByTestId("gallery-export-preset-x")).toBeVisible();
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-dark.png",
      fullPage: false,
    });
  });

  test("768 dark stacked layout", async ({ page }) => {
    await page.setViewportSize({ width: 768, height: 900 });
    await openExportDialog(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-768-dark.png",
      fullPage: false,
    });
  });

  test("1280 dark over-limit state", async ({ page }) => {
    await page.addInitScript(overEstimatePatch());
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await expect(page.getByTestId("gallery-export-over-banner")).toBeVisible({
      timeout: 10_000,
    });
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-over-limit-1280-dark.png",
      fullPage: false,
    });
  });

  test("completion toast", async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await openExportDialog(page);
    await page.getByTestId("gallery-export-submit").click();
    await expect(
      page.getByTestId("gallery-export-toast-open-folder"),
    ).toBeVisible({ timeout: 10_000 });
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-toast-1280-dark.png",
      fullPage: false,
    });
  });

  test("1280 light reference (designer mock; app is dark-only)", async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto(`file://${MOCK_HTML}?theme=light&state=ok`);
    await page.screenshot({
      path: "/opt/cursor/artifacts/export-dialog-1280-light.png",
      fullPage: false,
    });
  });
});
