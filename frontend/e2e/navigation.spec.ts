import { test, expect } from "@playwright/test";
import { APP_ROUTES } from "./fixtures/app-routes";
import {
  E2E_ENCOUNTER_INSTANCE_KEY,
  E2E_TEST_USER_DISPLAY_NAME,
  E2E_TEST_USER_ID,
  E2E_WORLD_ID,
} from "./fixtures/seed-data";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

/** Sidebar.vue の el-menu-item（設定除く） */
const MAIN_SIDEBAR_PATHS = [
  "/",
  "/launcher",
  "/gallery",
  "/activity",
  "/friends",
  "/me",
  "/automation",
  "/video",
  "/config",
  "/config/particle-limiter",
] as const;

/**
 * navigation.spec.ts + gallery.spec.ts + self-profile.spec.ts で専用のナビ／ロードテストを持つルート名。
 * APP_ROUTES のうち 90% 以上を E2E でカバーする目標。
 */
const ROUTES_WITH_DEDICATED_E2E_TESTS = new Set([
  "dashboard",
  "launcher",
  "gallery",
  "activity",
  "friends",
  "me",
  "automation",
  "config",
  "config-particle-limiter",
  "video",
  "settings",
  "settings-account",
  "settings-general",
  "settings-data",
  "settings-about",
  "settings-reset",
  "licenses",
  "legal-privacy",
  "legal-terms",
  "encounter-history",
  "user-profile",
]);

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("Navigation", () => {
  for (const route of APP_ROUTES.filter((r) =>
    (MAIN_SIDEBAR_PATHS as readonly string[]).includes(r.path),
  )) {
    test(`sidebar click navigates to ${route.name}`, async ({ page }) => {
      await page.goto("/");
      await page.getByRole("menuitem", { name: route.titleJa }).click();
      await expect(page.getByRole("heading", { level: 1 })).toContainText(
        route.titleJa,
      );
    });
  }

  test("particle limiter route activates only particle limiter sidebar item", async ({
    page,
  }) => {
    await page.goto("/#/config/particle-limiter");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "アバターパーティクル制限",
    );
    const particleNav = page.getByRole("menuitem", {
      name: "アバターパーティクル制限",
    });
    const configOtherNav = page.getByRole("menuitem", {
      name: "その他の設定",
    });
    await expect(particleNav).toHaveClass(/is-active/);
    await expect(configOtherNav).not.toHaveClass(/is-active/);
  });

  test("config other route activates only config other sidebar item", async ({
    page,
  }) => {
    await page.goto("/#/config");
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "その他の設定",
    );
    const particleNav = page.getByRole("menuitem", {
      name: "アバターパーティクル制限",
    });
    const configOtherNav = page.getByRole("menuitem", {
      name: "その他の設定",
    });
    await expect(configOtherNav).toHaveClass(/is-active/);
    await expect(particleNav).not.toHaveClass(/is-active/);
  });

  test("footer settings navigates to settings", async ({ page }) => {
    await page.goto("/");
    await page
      .locator(".sidebar-footer")
      .getByRole("menuitem", { name: "設定" })
      .click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText("設定");
  });

  test("settings subpages render their panels", async ({ page }) => {
    const pages = [
      ["/settings/account", "settings-account-panel"],
      ["/settings/general", "settings-general-panel"],
      ["/settings/data", "settings-data-panel"],
      ["/settings/about", "settings-about-app-section"],
      ["/settings/reset", "settings-reset-setup-section"],
    ] as const;
    for (const [path, testId] of pages) {
      await page.goto(`/#${path}`);
      await expect(page.getByRole("heading", { level: 1 })).toContainText(
        "設定",
      );
      await expect(page.getByTestId(testId)).toBeVisible();
    }
  });

  test("settings OSS link navigates to licenses page", async ({ page }) => {
    await page.goto("/#/settings/about");
    await page.getByTestId("settings-oss-licenses-link").click();
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "OSSライセンス",
    );
  });

  test("settings privacy link navigates to in-app legal page", async ({
    page,
  }) => {
    await page.goto("/#/settings/about");
    await page.getByTestId("legal-link-privacy").click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "プライバシーポリシー",
    );
    await expect(page.getByTestId("legal-markdown-body")).toContainText(
      "VRChat Tweaker",
    );
    await expect(page.locator(".legal-markdown-body h1")).toHaveCount(0);
  });

  test("settings terms link navigates to in-app legal page", async ({
    page,
  }) => {
    await page.goto("/#/settings/about");
    await page.getByTestId("legal-link-terms").click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "利用規約・免責事項",
    );
    await expect(page.locator(".legal-markdown-body h1")).toHaveCount(0);
  });

  test("direct goto encounter-history shows user encounter history", async ({
    page,
  }) => {
    await page.goto(
      `/#/activity/encounter-history?kind=user&vrcUserId=${E2E_TEST_USER_ID}`,
    );
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "ユーザー別 遭遇履歴",
    );
    const instanceLink = page.getByTestId("encounter-instance-link").first();
    await expect(instanceLink).toBeVisible();
    await expect(instanceLink).toContainText("Public #88577 [JP]");
    await expect(instanceLink).toHaveAttribute("href", "#");
    await expect(instanceLink).toHaveAttribute(
      "data-external-url",
      `https://vrchat.com/home/launch?worldId=${E2E_WORLD_ID}&instanceId=88577%7Eregion%28jp%29`,
    );
    await expect(instanceLink).toHaveAttribute(
      "title",
      new RegExp(
        `Public #88577 \\[JP\\].*\\(${E2E_ENCOUNTER_INSTANCE_KEY.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}\\)`,
      ),
    );
  });

  test("direct goto user-profile shows title and display name", async ({
    page,
  }) => {
    const qs = new URLSearchParams({
      vrcUserId: E2E_TEST_USER_ID,
      displayName: E2E_TEST_USER_DISPLAY_NAME,
    });
    await page.goto(`/#/user-profile?${qs}`);
    await expect(page.getByRole("heading", { level: 1 })).toContainText(
      "ユーザー",
    );
    await expect(
      page.getByRole("heading", {
        name: E2E_TEST_USER_DISPLAY_NAME,
        level: 2,
      }),
    ).toBeVisible();
  });

  test("meta: >= 90% of APP_ROUTES have dedicated navigation/load E2E tests", () => {
    const covered = APP_ROUTES.filter((r) =>
      ROUTES_WITH_DEDICATED_E2E_TESTS.has(r.name),
    );
    const total = APP_ROUTES.length;
    const minCovered = Math.ceil(total * 0.9);
    expect(
      covered.length,
      `expected >= ${minCovered}/${total} routes covered, got ${covered.length}: ${covered.map((r) => r.name).join(", ")}`,
    ).toBeGreaterThanOrEqual(minCovered);
    expect(covered.length).toBeGreaterThanOrEqual(11);
  });
});
