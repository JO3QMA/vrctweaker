import { test, type Page } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

type OscHubScene = "idle" | "running" | "error";

function initFor(scene: OscHubScene): string {
  if (scene === "running") {
    return getMockWailsInitScript({ oscHub: { running: true } });
  }
  if (scene === "error") {
    return getMockWailsInitScript({
      oscHub: { runtimeError: "oscHubPortInUse" },
    });
  }
  return getMockWailsInitScript({});
}

/** App shell uses nested overflow:hidden scrollers; expand before capture. */
async function expandOscHubForScreenshot(page: Page): Promise<void> {
  const viewport = page.viewportSize();
  if (!viewport) return;

  await page.evaluate(() => {
    const unlockScroll = (el: HTMLElement) => {
      el.style.overflow = "visible";
      el.style.overflowY = "visible";
      el.style.height = "auto";
      el.style.maxHeight = "none";
    };
    for (const sel of [
      ".osc-hub-view",
      ".router-outlet-host",
      ".main-content",
    ]) {
      const el = document.querySelector(sel) as HTMLElement | null;
      if (el) unlockScroll(el);
    }
  });

  const contentHeight = await page.evaluate(() => {
    const root = document.querySelector(".osc-hub-view") as HTMLElement | null;
    return root?.scrollHeight ?? document.documentElement.scrollHeight;
  });

  await page.setViewportSize({
    width: viewport.width,
    height: Math.max(contentHeight + 32, 400),
  });
}

async function waitForStatusBadgeReady(page: Page): Promise<void> {
  await page.waitForFunction(() => {
    const tag = document.querySelector(
      '[data-testid="osc-hub-status-badge"]',
    ) as HTMLElement | null;
    if (!tag || !(tag.textContent ?? "").trim()) {
      return false;
    }
    const style = getComputedStyle(tag);
    return (
      style.opacity === "1" &&
      style.visibility !== "hidden" &&
      tag.getBoundingClientRect().width > 40 &&
      !tag.classList.contains("el-zoom-in-center-enter-active")
    );
  });
}

const scenes: { scene: OscHubScene; suffix: string }[] = [
  { scene: "idle", suffix: "idle" },
  { scene: "running", suffix: "running" },
  { scene: "error", suffix: "error" },
];

for (const { scene, suffix } of scenes) {
  for (const width of [1280, 390] as const) {
    test(`osc hub ${suffix} ja full page @ ${width}px`, async ({ browser }) => {
      const context = await browser.newContext({
        viewport: { width, height: 900 },
        timezoneId: "Asia/Tokyo",
        locale: "ja-JP",
      });
      const page = await context.newPage();
      await page.addInitScript({ content: initFor(scene) });
      await page.goto("/#/osc-hub");
      await page.waitForSelector('[data-testid="osc-hub-panel"]');
      await page.waitForSelector('[data-testid="osc-hub-target-row-0"]');
      await page.waitForSelector('[data-testid="osc-hub-target-row-1"]');
      await page.waitForSelector('[data-testid="osc-hub-save-btn"]');
      if (scene === "error") {
        await page.waitForSelector(
          '[data-testid="osc-hub-target-error-tag-0"]',
        );
      }
      await waitForStatusBadgeReady(page);
      await expandOscHubForScreenshot(page);
      await page.screenshot({
        path: `/opt/cursor/artifacts/osc-hub-${suffix}-ja-${width}px.png`,
        fullPage: true,
      });
      await context.close();
    });
  }
}
