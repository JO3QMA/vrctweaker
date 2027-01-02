import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("Gallery", () => {
  test("shows gallery page title", async ({ page }) => {
    await page.goto("/#/gallery");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "ギャラリー",
    );
  });

  test("seed screenshots populate grid after load", async ({ page }) => {
    await page.goto("/#/gallery");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "ギャラリー",
    );

    const grid = page.getByTestId("gallery-grid-scroll");
    const empty = page.getByTestId("gallery-empty");

    await expect(grid.or(empty)).toBeVisible({ timeout: 15_000 });
    await expect(empty).toBeHidden();
    await expect(grid).toBeVisible();
  });

  test("scan folder button completes scan via mock", async ({ page }) => {
    await page.goto("/#/gallery");
    await expect(page.getByTestId("gallery-grid-scroll")).toBeVisible({
      timeout: 15_000,
    });

    const scanBtn = page.getByTestId("gallery-scan-folder");
    await scanBtn.click();
    // E2E mock resolves ScanScreenshotDir immediately; progress may flash too fast to assert visible.
    await expect(page.getByTestId("gallery-scan-progress")).toBeHidden({
      timeout: 15_000,
    });
    await expect(scanBtn).toBeEnabled();
    await expect(page.getByTestId("gallery-grid-scroll")).toBeVisible();
  });

  test("world name filter reduces grid items", async ({ page }) => {
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });
    await expect(grid.locator(".grid-item")).toHaveCount(3);

    const filter = page.getByTestId("gallery-world-filter");
    await filter.fill("E2E Gallery");
    await filter.press("Enter");

    await expect(grid.locator(".grid-item")).toHaveCount(1);
  });

  test("1280 over 8K export shows toast and does not open dialog", async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.addInitScript(() => {
      const app = window.go?.wailsapp?.App;
      if (!app) return;
      app.GetScreenshotImageDimensions = () =>
        Promise.resolve({ width: 8000, height: 8000 });
    });
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });
    await grid.locator(".grid-item").first().click();
    await page.getByTestId("gallery-detail-export").click();
    await expect(page.getByTestId("gallery-export-dialog")).toBeHidden();
    const toast = page.locator(".el-message--error").last();
    await expect(toast).toBeVisible({ timeout: 10_000 });
    await expect(toast).toContainText(
      "8K（7680×4320）より大きい画像はリサイズ・クロップできません",
    );
    await expect(toast).toContainText("8000×8000");
    await toast.waitFor({ state: "visible" });
    await page.waitForTimeout(400);
    await page.screenshot({
      path: "/opt/cursor/artifacts/gallery-1280-over-8k-toast.png",
      fullPage: false,
    });
  });

  test("multi-select enables nearby and animation actions", async ({
    page,
  }) => {
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });

    await expect(page.getByTestId("gallery-gif-badge")).toBeVisible();
    await page.getByTestId("gallery-select-ss_e2e_001").check({ force: true });
    await expect(page.getByTestId("gallery-select-toolbar")).toBeVisible();
    await expect(page.getByTestId("gallery-create-animation")).toBeDisabled();
    await expect(grid.locator(".grid-item.checked")).toHaveCount(1);

    await page.getByTestId("gallery-select-nearby").click();
    await expect(page.getByTestId("gallery-select-count")).toContainText("1");

    await page.getByTestId("gallery-select-ss_e2e_002").check({ force: true });
    await expect(page.getByTestId("gallery-create-animation")).toBeEnabled();
    await page.getByTestId("gallery-clear-selection").click();
    await expect(page.getByTestId("gallery-select-toolbar")).toBeHidden();

    await page.getByTestId("gallery-select-ss_e2e_001").check({ force: true });
    await page.getByTestId("gallery-select-ss_e2e_002").check({ force: true });
    await page.getByTestId("gallery-create-animation").click();
    await expect(page.getByTestId("gallery-animation-dialog")).toBeVisible();
    await expect(page.getByTestId("gallery-animation-estimate")).toContainText(
      "X投稿目安:15MB以下",
    );
  });

  test("selecting first screenshot shows detail preview", async ({ page }) => {
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });

    const firstItem = grid.locator(".grid-item").first();
    await expect(firstItem).toBeVisible();
    await firstItem.click();
    await expect(page.getByTestId("gallery-detail-preview")).toBeVisible();
  });
});
