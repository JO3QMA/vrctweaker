import { test, expect, type Page } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  disablePageMotionAfterNav,
  disablePageMotionEarly,
  waitForRouteFadeComplete,
} from "./fixtures/route-transition-stable";

const VIEWPORTS = [
  { width: 1280, height: 800, suffix: "1280" },
  { width: 768, height: 800, suffix: "768" },
] as const;

test.beforeEach(async ({ page }) => {
  await disablePageMotionEarly(page);
  await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
});

async function prepareConfigWithParticle(page: Page) {
  await page.goto("/#/config#config-particle-limiter");
  await disablePageMotionAfterNav(page);
  await expect(
    page.getByRole("menuitem", { name: "ダッシュボード" }),
  ).toBeVisible();
  await waitForRouteFadeComplete(page, ".config-view");
  await expect(page.getByTestId("save-config-btn")).toBeVisible();
  await expect(page.getByTestId("field-ps_trails_penalty")).toBeVisible();
  await expect(page.getByTestId("limiter-state-tag")).toHaveText(
    "ファイルで有効",
  );
  await expect(page.locator(".config-view")).toHaveCSS("opacity", "1");
}

for (const vp of VIEWPORTS) {
  test(`config view with particle section ja @ ${vp.width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await prepareConfigWithParticle(page);
    await page.screenshot({
      path: `/opt/cursor/artifacts/config-view-particle-${vp.suffix}.png`,
      fullPage: true,
    });
  });
}

test("config particle section only ja @ 1280px", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await prepareConfigWithParticle(page);
  await page.locator("#config-particle-limiter").screenshot({
    path: "/opt/cursor/artifacts/config-particle-section-1280.png",
  });
});
