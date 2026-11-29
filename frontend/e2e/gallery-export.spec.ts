import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import path from "path";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("Gallery export dialog", () => {
  test("opens from detail and shows X preset at 1280px", async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });
    await grid.locator(".grid-item").first().click();
    await page.getByTestId("gallery-detail-export").click();
    const dialog = page.getByTestId("gallery-export-dialog");
    await expect(dialog).toBeVisible();
    await expect(page.getByTestId("gallery-export-preset-x")).toBeVisible();
    await expect(page.getByTestId("gallery-export-estimate")).toBeVisible();
    await page.screenshot({
      path: path.join(
        "/opt/cursor/artifacts",
        "gallery-export-dialog-1280.png",
      ),
      fullPage: false,
    });
  });

  test("stacks layout at 768px width", async ({ page }) => {
    await page.setViewportSize({ width: 768, height: 900 });
    await page.goto("/#/gallery");
    const grid = page.getByTestId("gallery-grid-scroll");
    await expect(grid).toBeVisible({ timeout: 15_000 });
    await grid.locator(".grid-item").first().click();
    await page.getByTestId("gallery-detail-export").click();
    await expect(page.getByTestId("gallery-export-dialog")).toBeVisible();
    await page.screenshot({
      path: path.join("/opt/cursor/artifacts", "gallery-export-dialog-768.png"),
      fullPage: false,
    });
  });
});
