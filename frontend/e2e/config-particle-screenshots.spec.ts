import { test, expect, type Page } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  disablePageMotionAfterNav,
  disablePageMotionEarly,
  waitForRouteFadeComplete,
} from "./fixtures/route-transition-stable";

const CONFIG_SCROLLER = ".config-view.route-scroll-root";

const VIEWPORTS = [
  { width: 1280, height: 800, suffix: "1280" },
  { width: 768, height: 800, suffix: "768" },
] as const;

test.beforeEach(async ({ page }) => {
  await disablePageMotionEarly(page);
  await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
});

async function waitForConfigEditor(page: Page) {
  await disablePageMotionAfterNav(page);
  await expect(
    page.getByRole("menuitem", { name: "ダッシュボード" }),
  ).toBeVisible();
  await waitForRouteFadeComplete(page, ".config-view");
  await expect(page.getByTestId("save-config-btn")).toBeVisible();
  await expect(page.locator(".config-view")).toHaveCSS("opacity", "1");
}

/** Scroll inside `.config-view.route-scroll-root`, not the window. */
async function scrollScrollerSoTargetNearTop(
  page: Page,
  targetSelector: string,
  insetPx = 24,
) {
  await page.evaluate(
    ({ scrollerSel, targetSel, inset }) => {
      const scroller = document.querySelector(
        scrollerSel,
      ) as HTMLElement | null;
      const target = document.querySelector(targetSel) as HTMLElement | null;
      if (!scroller || !target) {
        throw new Error(`scroll targets missing: ${scrollerSel} ${targetSel}`);
      }
      const scrollerRect = scroller.getBoundingClientRect();
      const targetRect = target.getBoundingClientRect();
      scroller.scrollTop += targetRect.top - scrollerRect.top - inset;
    },
    {
      scrollerSel: CONFIG_SCROLLER,
      targetSel: targetSelector,
      inset: insetPx,
    },
  );
  await page.waitForTimeout(80);
}

/** Scroll scroller so `targetSelector` sits near the bottom of the scrollport. */
async function scrollScrollerSoTargetNearBottom(
  page: Page,
  targetSelector: string,
  insetPx = 24,
) {
  await page.evaluate(
    ({ scrollerSel, targetSel, inset }) => {
      const scroller = document.querySelector(
        scrollerSel,
      ) as HTMLElement | null;
      const target = document.querySelector(targetSel) as HTMLElement | null;
      if (!scroller || !target) {
        throw new Error(`scroll targets missing: ${scrollerSel} ${targetSel}`);
      }
      const scrollerRect = scroller.getBoundingClientRect();
      const targetRect = target.getBoundingClientRect();
      scroller.scrollTop += targetRect.bottom - scrollerRect.bottom + inset;
    },
    {
      scrollerSel: CONFIG_SCROLLER,
      targetSel: targetSelector,
      inset: insetPx,
    },
  );
  await page.waitForTimeout(80);
}

async function prepareExpandedParticleSection(page: Page) {
  await page.goto("/#/config#config-particle-limiter");
  await waitForConfigEditor(page);
  await expect(
    page.getByTestId("config-particle-limiter-section"),
  ).toBeVisible();
  await expect(
    page.getByTestId("particle-limiter-enabled-switch"),
  ).toBeVisible();
  await expect(page.getByTestId("limiter-state-tag")).toHaveText(
    "ファイルで有効",
  );
  await expect(page.getByTestId("input-ps_max_particles")).toBeVisible();
  await scrollScrollerSoTargetNearTop(page, "#config-particle-limiter", 24);
  await expect(
    page.getByTestId("config-particle-restart-notice"),
  ).toBeInViewport();
  await expect(page.getByTestId("limiter-state-tag")).toBeInViewport();
  await expect(page.getByTestId("input-ps_max_particles")).toBeInViewport();
}

for (const vp of VIEWPORTS) {
  test(`config particle section in viewport ja @ ${vp.width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: vp.width, height: vp.height });
    await prepareExpandedParticleSection(page);
    await page.screenshot({
      path: `/opt/cursor/artifacts/config-view-particle-${vp.suffix}.png`,
    });
  });
}

test("config bottom save and last particle fields ja @ 1280px", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await prepareExpandedParticleSection(page);
  await scrollScrollerSoTargetNearBottom(
    page,
    "[data-testid='save-config-btn']",
    32,
  );
  await expect(page.getByTestId("field-ps_trails_penalty")).toBeInViewport();
  await expect(page.getByTestId("save-config-btn")).toBeInViewport();
  await page.screenshot({
    path: "/opt/cursor/artifacts/config-view-particle-bottom-1280.png",
  });
});

test("config particle section collapsed ja @ 1280px", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/#/config");
  await waitForConfigEditor(page);
  const particleToggle = page
    .getByTestId("config-particle-limiter-section")
    .getByRole("button", { expanded: false });
  await expect(particleToggle).toBeVisible();
  await expect(
    page.getByTestId("particle-limiter-enabled-switch"),
  ).toBeHidden();
  await scrollScrollerSoTargetNearTop(page, "#config-particle-limiter", 24);
  await expect(
    page.getByTestId("config-particle-limiter-section"),
  ).toBeInViewport();
  await page.screenshot({
    path: "/opt/cursor/artifacts/config-view-particle-collapsed-1280.png",
  });
});
