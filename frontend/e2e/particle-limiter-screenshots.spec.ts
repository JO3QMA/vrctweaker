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

async function expandParticleLimiterForFullPage(page: Page) {
  await page.evaluate(() => {
    const selectors = [
      ".particle-limiter-view.route-scroll-root",
      ".main-content",
      ".router-outlet-host",
    ];
    for (const sel of selectors) {
      for (const el of document.querySelectorAll(sel)) {
        const node = el as HTMLElement;
        node.style.overflow = "visible";
        node.style.maxHeight = "none";
        node.style.height = "auto";
      }
    }
    document.documentElement.style.overflow = "auto";
    document.body.style.overflow = "auto";
  });
}

test.beforeEach(async ({ page }) => {
  await disablePageMotionEarly(page);
  await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
});

async function prepareParticleLimiterPage(page: Page) {
  await page.goto("/#/config/particle-limiter");
  await disablePageMotionAfterNav(page);
  await expect(
    page.getByRole("menuitem", { name: "ダッシュボード" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/particle-limiter/);
  await waitForRouteFadeComplete(page, ".particle-limiter-view");
  await expect(page.getByTestId("particle-limiter-save-btn")).toBeVisible();
  await expect(page.getByTestId("field-ps_trails_penalty")).toBeVisible();
  const particlesInput = page
    .getByTestId("input-ps_max_particles")
    .locator("input");
  await expect(particlesInput).toHaveValue("50000");
  const limiterTag = page.getByTestId("limiter-state-tag");
  await expect(limiterTag).toHaveText("ファイルで有効");
  await expect(
    page
      .getByTestId("field-ps_max_systems")
      .locator(".particle-limiter-state-tag"),
  ).toHaveText("既定");
  await expect(
    page
      .getByTestId("field-ps_max_particles")
      .locator(".particle-limiter-state-tag"),
  ).toHaveText("カスタム");
  await expect(page.locator(".particle-limiter-view")).toHaveCSS(
    "opacity",
    "1",
  );
  await expect(page.locator(".page-title")).toHaveCSS("opacity", "1");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "アバターパーティクル制限",
  );
}

for (const vp of VIEWPORTS) {
  test(`particle limiter full page ja @ ${vp.width}px`, async ({ page }) => {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await prepareParticleLimiterPage(page);
    await expandParticleLimiterForFullPage(page);
    await page.screenshot({
      path: `/opt/cursor/artifacts/particle-limiter-config-ui-${vp.suffix}.png`,
      fullPage: true,
    });
  });
}

test("particle limiter scrolled bottom ja @ 1280px", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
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
