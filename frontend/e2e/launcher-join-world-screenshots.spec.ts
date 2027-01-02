import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  disablePageMotionAfterNav,
  disablePageMotionEarly,
  waitForRouteFadeComplete,
} from "./fixtures/route-transition-stable";
const E2E_SCREENSHOT_WORLD_ID = "wrld_e055f1a3-6fcb-4d19-9945-f0a1c92cc19b";
const E2E_SCREENSHOT_USER_ID = "usr_11111111-1111-4111-8111-111111111111";

const LAUNCHER_SCROLLER = ".launcher-view.route-scroll-root";

/** Runner間のフォント・アンチエイリアス差を吸収（CI ubuntu-latest 対応）。 */
const JOIN_WORLD_SCREENSHOT_OPTS = {
  maxDiffPixelRatio: 0.05,
} as const;

async function dismissFloatingUi(page: import("@playwright/test").Page) {
  await page.keyboard.press("Escape");
  await page
    .locator(".el-select-dropdown:visible")
    .waitFor({ state: "hidden", timeout: 5000 })
    .catch(() => undefined);
}

test.beforeEach(async ({ page }) => {
  await disablePageMotionEarly(page);
  await page.addInitScript(getMockWailsInitScript());
});

async function openLauncherJoinSection(page: import("@playwright/test").Page) {
  await page.goto("/#/launcher");
  await disablePageMotionAfterNav(page);
  await waitForRouteFadeComplete(page, ".launcher-view");
  const collapse = page.locator(".args-collapse .el-collapse-item");
  if (!(await collapse.evaluate((el) => el.classList.contains("is-active")))) {
    await page.locator(".args-collapse .el-collapse-item__header").click();
  }
  await expect(collapse).toHaveClass(/is-active/);
  await expect(page.getByTestId("join-world-section")).toBeVisible();
}

async function scrollJoinSectionIntoView(
  page: import("@playwright/test").Page,
) {
  await page.evaluate((selector) => {
    const root = document.querySelector(selector) as HTMLElement | null;
    const section = document.querySelector(
      '[data-testid="join-world-section"]',
    ) as HTMLElement | null;
    if (root && section) {
      const top =
        section.getBoundingClientRect().top -
        root.getBoundingClientRect().top +
        root.scrollTop;
      root.scrollTop = Math.max(0, top - 16);
    }
  }, LAUNCHER_SCROLLER);
}

test.describe("Launcher join world section screenshots", () => {
  test("Public instance @ 1280px", async ({ page }) => {
    test.setTimeout(60_000);
    await page.setViewportSize({ width: 1280, height: 720 });
    await openLauncherJoinSection(page);
    await page.getByTestId("join-world-id-input").fill(E2E_SCREENSHOT_WORLD_ID);
    await page.getByTestId("join-instance-type-select").click();
    await page.getByRole("option", { name: "Public" }).click();
    await dismissFloatingUi(page);
    await scrollJoinSectionIntoView(page);
    await expect(page.getByTestId("join-world-section")).toHaveScreenshot(
      "launcher-join-world-public-1280.png",
      JOIN_WORLD_SCREENSHOT_OPTS,
    );
  });

  test("Friends+ instance @ 768px", async ({ page }) => {
    test.setTimeout(60_000);
    await page.setViewportSize({ width: 768, height: 1024 });
    await openLauncherJoinSection(page);
    await page.getByTestId("join-world-id-input").fill(E2E_SCREENSHOT_WORLD_ID);
    await page.getByTestId("join-instance-type-select").click();
    await page.getByRole("option", { name: "Friends+" }).click();
    await page
      .getByTestId("join-instance-owner-input")
      .fill(E2E_SCREENSHOT_USER_ID);
    await dismissFloatingUi(page);
    await scrollJoinSectionIntoView(page);
    await expect(page.getByTestId("join-world-section")).toHaveScreenshot(
      "launcher-join-world-friends-plus-768.png",
      JOIN_WORLD_SCREENSHOT_OPTS,
    );
  });
});
