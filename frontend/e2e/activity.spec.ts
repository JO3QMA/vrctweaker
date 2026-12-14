import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import { E2E_TEST_USER_DISPLAY_NAME } from "./fixtures/seed-data";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(getMockWailsInitScript());
});

test.describe("Activity", () => {
  test("shows playtime and encounter sections with seeded data", async ({
    page,
  }) => {
    await page.goto("/#/activity");
    await expect(page.locator("h1")).toContainText("アクティビティ");

    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(
      page.locator(".activity-view-tabs .el-tabs__item.is-active"),
    ).toContainText("遭遇ログ");
    await expect(page.locator(".page-retention-hint")).toContainText("30");

    const playtimeTab = page.getByTestId("activity-tab-playtime");
    await expect(playtimeTab).toBeVisible();
    await expect(page.locator(".section-card--playtime")).toBeHidden();

    const encounterTable = encounterCard.locator(".el-table");
    await expect(encounterTable).toBeVisible();
    await expect(
      encounterTable
        .getByRole("button", { name: E2E_TEST_USER_DISPLAY_NAME })
        .first(),
    ).toBeVisible();
    await expect(encounterTable.locator(".el-table__row")).toHaveCount(3);
    await expect(page.getByTestId("encounter-log-pagination-total")).toHaveText(
      "全3件",
    );
    await expect(page.getByTestId("encounter-log-pager")).toHaveCount(0);
    const firstRowBox = await encounterTable
      .locator(".el-table__row")
      .first()
      .boundingBox();
    expect(firstRowBox?.height ?? 0).toBeGreaterThan(20);
    const encounterCardBox = await encounterCard.boundingBox();
    expect(encounterCardBox?.height ?? 0).toBeGreaterThan(120);
  });

  test("filters encounters by display name and refresh works", async ({
    page,
  }) => {
    await page.goto("/#/activity");
    await expect(page.locator("h1")).toContainText("アクティビティ");

    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });

    const displayNameInput = encounterCard.getByPlaceholder("表示名で検索");
    await displayNameInput.fill("E2E Test");
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(2, {
      timeout: 15_000,
    });

    await displayNameInput.fill("E2E Visitor");
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(1, {
      timeout: 15_000,
    });
    await expect(
      encounterCard.getByRole("button", { name: "E2E Visitor" }),
    ).toBeVisible();

    await displayNameInput.clear();
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(3, {
      timeout: 15_000,
    });

    await page.getByTestId("activity-refresh").click({ force: true });
    await expect(
      encounterCard.locator(".encounter-log-scroll .loading"),
    ).toHaveCount(0, { timeout: 15_000 });
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(3);
  });
});
