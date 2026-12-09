import { test } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  E2E_WORLD_ID,
  E2E_WORLD_ID_API_ERROR,
  E2E_WORLD_ID_EMPTY_VISITS,
} from "./fixtures/seed-data";

async function expandScrollRootsForFullPage(
  page: import("@playwright/test").Page,
) {
  await page.evaluate(() => {
    const selectors = [
      ".world-detail-view.main-scroll-region",
      ".visit-table-scroll",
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

test.describe("World detail screenshots (ja @ 1280px)", () => {
  test("with data", async ({ browser }) => {
    const context = await browser.newContext({
      viewport: { width: 1280, height: 800 },
      locale: "ja-JP",
    });
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await page.goto(`/#/worlds/${E2E_WORLD_ID}`);
    await page.waitForSelector('[data-testid="world-detail-view"]');
    await page.waitForSelector('[data-testid="world-detail-description"]');
    await page.waitForSelector('[data-testid="world-detail-thumbnail"]');
    await page.waitForSelector('[data-testid="world-detail-tags"]');
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-with-data-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });

  test("empty visit history", async ({ browser }) => {
    const context = await browser.newContext({
      viewport: { width: 1280, height: 800 },
      locale: "ja-JP",
    });
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await page.goto(`/#/worlds/${E2E_WORLD_ID_EMPTY_VISITS}`);
    await page.waitForSelector('[data-testid="world-detail-view"]');
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-empty-visits-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });

  test("metadata unavailable / offline", async ({ browser }) => {
    const context = await browser.newContext({
      viewport: { width: 1280, height: 800 },
      locale: "ja-JP",
    });
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await page.goto(`/#/worlds/${E2E_WORLD_ID_API_ERROR}`);
    await page.waitForSelector('[data-testid="world-detail-metadata-alert"]');
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-metadata-error-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });
});
