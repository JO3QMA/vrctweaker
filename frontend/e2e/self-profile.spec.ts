import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import { E2E_SELF_DISPLAY_NAME, E2E_SELF_USER_ID } from "./fixtures/seed-data";
import {
  disablePageMotionEarly,
  waitForRouteFadeComplete,
} from "./fixtures/route-transition-stable";
import { MAIN_SCROLL_LAYOUT_VIEWPORT_WIDTHS } from "./fixtures/main-scroll-layout";

test.describe("Self profile (not logged in)", () => {
  test.beforeEach(async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript());
  });

  test("shows login hint at /me", async ({ page }) => {
    await page.goto("/#/me");
    await expect(page.getByRole("heading", { level: 1 })).toContainText("自分");
    await expect(page.locator(".login-hint")).toContainText(
      "ログインが必要です",
    );
  });

  test("login hint links to settings", async ({ page }) => {
    await page.goto("/#/me");
    await page.locator(".settings-link").click();
    await expect(page).toHaveURL(/#\/settings\/account$/);
    await expect(page.getByRole("heading", { level: 1 })).toContainText("設定");
    await expect(page.getByTestId("settings-credential-keyring")).toBeVisible();
  });

  test("sidebar navigates to /me", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("menuitem", { name: "自分" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("自分");
    await expect(page.locator(".login-hint")).toBeVisible();
  });
});

test.describe("Self profile (logged in)", () => {
  test.beforeEach(async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
  });

  test("shows self profile display name", async ({ page }) => {
    await page.goto("/#/me");
    await expect(page.getByText("読み込み中")).toBeHidden({ timeout: 15_000 });
    await expect(page.locator(".profile-display-name")).toHaveText(
      E2E_SELF_DISPLAY_NAME,
    );
  });

  test("hides favorite and encounters tab in self variant", async ({
    page,
  }) => {
    await page.goto("/#/me");
    await expect(page.getByText("読み込み中")).toBeHidden({ timeout: 15_000 });
    await expect(page.getByText("お気に入り")).toBeHidden();
    await expect(page.getByRole("tab", { name: "遭遇履歴" })).toBeHidden();
    await expect(page.getByTestId("self-profile-refresh")).toBeVisible();
  });

  test("refresh button updates profile", async ({ page }) => {
    await page.goto("/#/me");
    await expect(page.getByText("読み込み中")).toBeHidden({ timeout: 15_000 });
    await expect(page.locator(".profile-status-desc")).toContainText(
      "E2E 自己プロフィール",
    );
    await page.getByTestId("self-profile-refresh").click();
    await expect(page.locator(".profile-status-desc")).toContainText(
      "E2E refreshed 1",
    );
  });

  test("settings view details navigates to /me", async ({ page }) => {
    await page.goto("/#/settings");
    await expect(page.getByTestId("settings-view-self-profile")).toBeVisible({
      timeout: 15_000,
    });
    await page.getByTestId("settings-view-self-profile").click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("自分");
    await expect(page.locator(".profile-display-name")).toHaveText(
      E2E_SELF_DISPLAY_NAME,
    );
  });

  async function openEditFormWithThreeBioLinks(
    page: import("@playwright/test").Page,
  ) {
    await page.getByTestId("self-profile-edit").click();
    await expect(page.getByTestId("self-profile-edit-form")).toBeVisible();
    const add = page.getByTestId("self-profile-edit-bio-link-add");
    while (
      (await page
        .locator('input[data-testid^="self-profile-edit-bio-link-"]')
        .count()) < 3
    ) {
      await add.click();
    }
    await page
      .getByTestId("self-profile-edit-bio-link-0")
      .fill("https://example.com/a");
    await page
      .getByTestId("self-profile-edit-bio-link-1")
      .fill("https://example.com/b");
    await page
      .getByTestId("self-profile-edit-bio-link-2")
      .fill("https://example.com/c");
  }

  for (const width of MAIN_SCROLL_LAYOUT_VIEWPORT_WIDTHS) {
    test(`screenshot view state at ${width}px`, async ({ page }) => {
      await disablePageMotionEarly(page);
      await page.setViewportSize({ width, height: 800 });
      await page.goto("/#/me");
      await expect(page.getByText("読み込み中")).toBeHidden({
        timeout: 15_000,
      });
      await waitForRouteFadeComplete(page, ".self-profile-view");
      await page.locator(".route-scroll-root").evaluate((el) => {
        el.scrollTop = 0;
      });
      await page.screenshot({
        path: `/opt/cursor/artifacts/self-profile-view-${width}.png`,
        fullPage: true,
      });
    });

    test(`screenshot edit state at ${width}px (3 bio links)`, async ({
      page,
    }) => {
      await disablePageMotionEarly(page);
      await page.setViewportSize({ width, height: 800 });
      await page.goto("/#/me");
      await expect(page.getByText("読み込み中")).toBeHidden({
        timeout: 15_000,
      });
      await waitForRouteFadeComplete(page, ".self-profile-view");
      await openEditFormWithThreeBioLinks(page);
      await page.locator(".route-scroll-root").evaluate((el) => {
        el.scrollTop = 0;
      });
      await page.screenshot({
        path: `/opt/cursor/artifacts/self-profile-edit-${width}.png`,
        fullPage: true,
      });
    });

    test(`screenshot edit actions visible at ${width}px (3 bio links)`, async ({
      page,
    }) => {
      await disablePageMotionEarly(page);
      await page.setViewportSize({ width, height: 800 });
      await page.goto("/#/me");
      await expect(page.getByText("読み込み中")).toBeHidden({
        timeout: 15_000,
      });
      await waitForRouteFadeComplete(page, ".self-profile-view");
      await openEditFormWithThreeBioLinks(page);
      const scrollRoot = page.locator(".route-scroll-root");
      await page.getByTestId("self-profile-edit-save").scrollIntoViewIfNeeded();
      await scrollRoot.evaluate((el) => {
        el.scrollTop = el.scrollHeight;
      });
      await expect(page.getByTestId("self-profile-edit-save")).toBeInViewport();
      await expect(
        page.getByTestId("self-profile-edit-cancel"),
      ).toBeInViewport();
      await page.screenshot({
        path: `/opt/cursor/artifacts/self-profile-edit-actions-${width}.png`,
        fullPage: true,
      });
    });
  }

  test("user-profile redirects to /me for self vrcUserId", async ({ page }) => {
    const qs = new URLSearchParams({
      vrcUserId: E2E_SELF_USER_ID,
      displayName: E2E_SELF_DISPLAY_NAME,
    });
    await page.goto(`/#/user-profile?${qs}`);
    await expect(page.getByRole("heading", { level: 1 })).toContainText("自分");
    await expect(page.locator(".profile-display-name")).toHaveText(
      E2E_SELF_DISPLAY_NAME,
    );
  });
});
