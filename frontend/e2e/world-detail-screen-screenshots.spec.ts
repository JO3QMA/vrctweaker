import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  E2E_WORLD_ID,
  E2E_WORLD_ID_API_ERROR,
  E2E_WORLD_ID_EMPTY_VISITS,
} from "./fixtures/seed-data";

const MOTION_KILL_STYLE = `
  *, *::before, *::after {
    transition-duration: 0ms !important;
    animation-duration: 0ms !important;
  }
  .fade-enter-active,
  .fade-leave-active,
  .fade-enter-from,
  .fade-leave-to {
    transition: none !important;
    opacity: 1 !important;
  }
`;

async function disablePageMotionEarly(page: import("@playwright/test").Page) {
  await page.addInitScript((css) => {
    const install = () => {
      if (document.getElementById("e2e-motion-kill")) return;
      const style = document.createElement("style");
      style.id = "e2e-motion-kill";
      style.textContent = css;
      document.head.appendChild(style);
    };
    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", install);
    } else {
      install();
    }
  }, MOTION_KILL_STYLE);
}

async function disablePageMotionAfterNav(
  page: import("@playwright/test").Page,
) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.addStyleTag({ content: MOTION_KILL_STYLE });
}

async function waitForRouteFadeComplete(page: import("@playwright/test").Page) {
  await page.waitForFunction(() => {
    const routeRoot = document.querySelector(
      ".router-outlet-host > *",
    ) as HTMLElement | null;
    const view = document.querySelector(
      '[data-testid="world-detail-view"]',
    ) as HTMLElement | null;
    if (!routeRoot || !view) return false;
    const opaque = (el: HTMLElement) =>
      Number.parseFloat(getComputedStyle(el).opacity) >= 0.99;
    return opaque(routeRoot) && opaque(view);
  });
}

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

async function prepareWorldDetailScreenshotPage(
  page: import("@playwright/test").Page,
  worldId: string,
) {
  await disablePageMotionEarly(page);
  await page.goto(`/#/worlds/${worldId}`);
  await disablePageMotionAfterNav(page);
  await page.waitForSelector('[data-testid="world-detail-view"]');
  await waitForRouteFadeComplete(page);
}

test.describe("World detail screenshots (ja @ 1280px)", () => {
  test.use({ viewport: { width: 1280, height: 800 }, locale: "ja-JP" });

  test("with data", async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await prepareWorldDetailScreenshotPage(page, E2E_WORLD_ID);
    await page.waitForSelector('[data-testid="world-detail-description"]');
    await page.waitForSelector('[data-testid="world-detail-thumbnail"]');
    await page.waitForSelector('[data-testid="world-detail-tag-chip"]', {
      state: "visible",
    });
    const tagTexts = await page
      .locator('[data-testid="world-detail-tag-chip"]')
      .allTextContents();
    expect(tagTexts.map((t) => t.trim())).toEqual([
      "game",
      "chill",
      "Approved",
    ]);
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-with-data-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });

  test("empty visit history", async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await prepareWorldDetailScreenshotPage(page, E2E_WORLD_ID_EMPTY_VISITS);
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-empty-visits-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });

  test("metadata unavailable / offline", async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await page.addInitScript(getMockWailsInitScript());
    await prepareWorldDetailScreenshotPage(page, E2E_WORLD_ID_API_ERROR);
    await page.waitForSelector('[data-testid="world-detail-metadata-alert"]');
    await waitForRouteFadeComplete(page);
    await expandScrollRootsForFullPage(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/world-detail-ja-1280-metadata-error-fullpage.png",
      fullPage: true,
    });
    await context.close();
  });
});
