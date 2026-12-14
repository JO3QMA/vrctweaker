import { test, expect, type Page } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

const VIEWPORTS = [
  { width: 1280, height: 800, suffix: "1280" },
  { width: 768, height: 800, suffix: "768" },
] as const;

async function setUiLocaleJa(page: Page) {
  await page.goto("/#/settings/general");
  await page.getByTestId("settings-ui-language").click();
  await page
    .locator(".el-select-dropdown__item")
    .filter({ hasText: "日本語" })
    .last()
    .click();
  await page.keyboard.press("Escape");
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
});

async function prepareParticleLimiterPage(page: Page) {
  await page.goto("/#/config/particle-limiter");
  await expect(page.getByTestId("particle-limiter-save-btn")).toBeVisible();
  await expect(page.getByTestId("field-ps_trails_penalty")).toBeVisible();
  const particlesInput = page
    .getByTestId("input-ps_max_particles")
    .locator("input");
  await expect(particlesInput).toHaveValue("50000");
}

for (const vp of VIEWPORTS) {
  test(`particle limiter full page ja @ ${vp.width}px`, async ({ page }) => {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await setUiLocaleJa(page);
    await prepareParticleLimiterPage(page);
    await page.screenshot({
      path: `/opt/cursor/artifacts/particle-limiter-config-ui-${vp.suffix}.png`,
      fullPage: true,
    });
  });
}

test("particle limiter scrolled bottom ja @ 1280px", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await setUiLocaleJa(page);
  await prepareParticleLimiterPage(page);
  const scrollRoot = page.locator(".particle-limiter-view.route-scroll-root");
  await scrollRoot.evaluate((el) => {
    el.scrollTop = el.scrollHeight;
  });
  await expect(page.getByTestId("field-ps_trails_penalty")).toBeVisible();
  await page.screenshot({
    path: "/opt/cursor/artifacts/particle-limiter-config-ui-1280-bottom.png",
    fullPage: false,
  });
});
