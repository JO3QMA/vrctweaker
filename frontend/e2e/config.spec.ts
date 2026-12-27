import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("Config", () => {
  test("shows editor when VRChat config exists and camera preset interaction", async ({
    page,
  }) => {
    await page.goto("/#/config");
    await expect(page.locator("h1")).toContainText("その他の設定");

    // mock: VRChatConfigExists → true → editor mode with save button
    await expect(page.getByTestId("save-config-btn")).toBeVisible();

    await page.getByTestId("camera-preset-fhd").click();
    await expect(page.getByTestId("picture-output-folder-input")).toBeVisible();
    await expect(page.getByTestId("disk-usage-panel-cache")).toBeVisible();
    await expect(page.getByTestId("disk-usage-panel-picture")).toBeVisible();
    await expect(page.getByTestId("unity-temp-junction")).toBeVisible();
    await expect(page.getByTestId("unity-temp-create-btn")).toBeDisabled();
    await expect(page.getByTestId("unity-temp-recheck-btn")).toBeEnabled();
    await expect(
      page.getByTestId("unity-temp-unavailable-reason"),
    ).toContainText("保存すると利用できます");
    const clearBox = await page
      .getByTestId("asset-cache-clear-btn")
      .boundingBox();
    const unityBox = await page
      .getByTestId("unity-temp-junction")
      .boundingBox();
    expect(clearBox).toBeTruthy();
    expect(unityBox).toBeTruthy();
    expect(clearBox!.y).toBeLessThan(unityBox!.y);
  });

  test("particle limiter section on config view", async ({ page }) => {
    await page.goto("/#/config#config-particle-limiter");
    await expect(
      page.getByTestId("config-particle-restart-notice"),
    ).toBeVisible();
    await expect(page.getByTestId("save-config-btn")).toBeVisible();
    await expect(
      page.getByTestId("particle-limiter-enabled-switch"),
    ).toBeVisible();
    await expect(page.getByTestId("input-ps_max_particles")).toBeVisible();
  });

  test("legacy particle limiter URL redirects to config anchor", async ({
    page,
  }) => {
    await page.goto("/#/config/particle-limiter");
    await expect(page).toHaveURL(/#\/config#config-particle-limiter/);
    await expect(
      page.getByTestId("config-particle-limiter-section"),
    ).toBeVisible();
  });
});
