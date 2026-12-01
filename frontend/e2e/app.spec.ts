import { test, expect } from "@playwright/test";
import { e2eScheduledMaintenanceWindow } from "./fixtures/maintenance-window";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

// window.go モックを全テストで注入（addInitScript はページ読み込み前に実行される）
test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("VRChat Tweaker", () => {
  test("shows dashboard", async ({ page }) => {
    await page.goto("/");
    await expect(page.locator("h1")).toContainText("ダッシュボード");
    await expect(page.getByTestId("dashboard-launch-block")).toBeVisible();
  });

  test("navigates to launcher", async ({ page }) => {
    await page.goto("/");
    await page.click("text=ランチャー");
    await expect(page.locator("h1")).toContainText("ランチャー");
  });

  test("navigates to settings", async ({ page }) => {
    await page.goto("/");
    await page.click("text=設定");
    await expect(page.locator("h1")).toContainText("設定");
  });

  test("navigates to video", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("menuitem", { name: "動画" }).click();
    await expect(page.locator("h1")).toContainText("動画");
    await expect(page.getByTestId("ytdlp-experimental-features")).toBeVisible();
    await expect(page.getByTestId("ytdlp-maintain-switch")).toBeVisible();
  });

  test.describe("Dashboard", () => {
    test("displays localized server maintenance details", async ({ page }) => {
      const { scheduledFor, scheduledUntil, localStart } =
        e2eScheduledMaintenanceWindow();
      await page.addInitScript(
        getMockWailsInitScript({
          serverStatus: {
            fetchState: "ok",
            maintenances: [
              {
                id: "mapped",
                name: "Maintenance Window",
                status: "scheduled",
                scheduledFor,
                scheduledUntil,
                updates: ["No service impact expected."],
              },
              {
                id: "unknown",
                name: "Partner API rollout",
                status: "scheduled",
                scheduledFor,
                scheduledUntil,
              },
            ],
          },
        }),
      );
      await page.goto("/");
      const lines = page.getByTestId("server-status-maintenance-line");
      await expect(lines).toHaveCount(2);
      await expect(lines.nth(0)).toContainText("定期メンテナンス");
      const mappedLine = (await lines.nth(0).textContent()) ?? "";
      const month = localStart.getMonth() + 1;
      const day = localStart.getDate();
      expect(mappedLine).toMatch(
        new RegExp(
          `・${month}/${day}\\(.\\) 10:00〜14:00 [A-Z]{3,5}([+-]\\d{1,2})?$`,
        ),
      );
      expect(mappedLine.match(/JST|UTC|GMT/g)?.length).toBe(1);
      await expect(lines.nth(1)).toContainText("Partner API rollout");
    });

    test("displays presence change section", async ({ page }) => {
      await page.goto("/");
      await expect(page.locator("h1")).toContainText("ダッシュボード");
      await expect(page.getByTestId("server-status-section")).toBeVisible();
      await expect(page.getByTestId("launch-block-quick-btn")).toBeVisible();
      await expect(
        page.getByTestId("launch-block-profile-select"),
      ).toBeVisible();
      await expect(page.getByTestId("presence-change-section")).toBeVisible();
      await expect(
        page.getByTestId("presence-change-color-join-me"),
      ).toBeVisible();
      await expect(
        page.getByTestId("presence-change-color-active"),
      ).toBeVisible();
      await expect(
        page.getByTestId("presence-change-color-ask-me"),
      ).toBeVisible();
      await expect(
        page.getByTestId("presence-change-color-busy"),
      ).toBeVisible();
    });

    test("can select color without immediate apply when logged in", async ({
      page,
    }) => {
      await page.addInitScript(getMockWailsInitScript({ loggedIn: true }));
      await page.goto("/");
      await page.getByTestId("presence-change-color-ask-me").click();
      await expect(page.getByTestId("presence-change-apply")).toBeEnabled();
      await expect(page.locator("h1")).toContainText("ダッシュボード");
    });
  });

  test.describe("Launcher", () => {
    test("displays profile list and editor", async ({ page }) => {
      await page.goto("/#/launcher");
      await expect(page.locator("h1")).toContainText("ランチャー");
      await expect(page.getByText("デフォルトプロファイル")).toBeVisible();
      // プロファイルカードの既定タグのみ対象（動画デコーディングの「既定」と区別）
      await expect(
        page.locator(".profiles-list .el-tag").getByText("既定"),
      ).toBeVisible();
    });

    test("can add new profile", async ({ page }) => {
      await page.goto("/#/launcher");
      await expect(page.locator("h1")).toContainText("ランチャー");
      await page.getByRole("button", { name: "+ 新規プロファイル" }).click();
      await expect(page.locator(".profile-editor")).toBeVisible();
      await expect(page.locator('input[type="text"]').first()).toHaveValue(
        "新しいプロファイル",
      );
      await expect(
        page
          .locator(".profiles-list .profile-name")
          .getByText("新しいプロファイル"),
      ).toBeVisible();
      await expect(page.getByTestId("unsaved-banner")).toHaveCount(0);
      await expect(page.getByTestId("duplicate-profile-btn")).toBeVisible();
      await expect(page.getByTestId("delete-profile-btn")).toBeVisible();
      await expect(page.getByTestId("profile-overflow-btn")).toHaveCount(0);
    });

    test("can edit profile and click save", async ({ page }) => {
      await page.goto("/#/launcher");
      await expect(page.locator("h1")).toContainText("ランチャー");
      await page.getByText("デフォルトプロファイル").click();
      await expect(page.locator(".profile-editor")).toBeVisible();
      const nameInput = page
        .locator('.profile-editor input[type="text"]')
        .first();
      await nameInput.fill("編集したプロファイル");
      await expect(nameInput).toHaveValue("編集したプロファイル");
      await page.getByRole("button", { name: "保存" }).click();
      // 保存後も画面が正常であることを確認（モックは固定データのためリストは変わらない）
      await expect(page.locator("h1")).toContainText("ランチャー");
    });
  });

  test.describe("Settings", () => {
    test("displays path settings and log retention", async ({ page }) => {
      await page.goto("/#/settings/data");
      await expect(page.locator("h1")).toContainText("設定");
      await expect(page.getByText("パス", { exact: true })).toBeVisible();
      await expect(
        page.getByText("ログ・データ", { exact: true }),
      ).toBeVisible();
      await expect(page.getByText(/Activityデータの保存期間/)).toBeVisible();
    });

    test("log retention input has default value", async ({ page }) => {
      await page.goto("/#/settings/data");
      await expect(page.locator("h1")).toContainText("設定");
      const retentionRow = page
        .locator(".setting-row")
        .filter({ hasText: /Activityデータの保存期間/ });
      const retentionInput = retentionRow.locator(".el-input__inner").first();
      await retentionInput.scrollIntoViewIfNeeded();
      await expect(retentionInput).toHaveValue("30");
    });
  });
});
