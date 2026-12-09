import { test, expect } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

async function expandEncounterScroll(page: import("@playwright/test").Page) {
  await page.evaluate(() => {
    const host = document.querySelector(".router-outlet-host");
    const scroll = document.querySelector(".encounter-log-scroll");
    if (host instanceof HTMLElement) {
      host.style.overflow = "visible";
      host.style.maxHeight = "none";
      host.style.height = "auto";
    }
    if (scroll instanceof HTMLElement) {
      scroll.style.overflow = "visible";
      scroll.style.maxHeight = "none";
      scroll.style.height = "auto";
    }
    const encounterCard = document.querySelector(".section-card--encounters");
    if (encounterCard instanceof HTMLElement) {
      encounterCard.style.maxHeight = "none";
      encounterCard.style.height = "auto";
    }
  });
}

test.describe("Encounter log pagination screenshots", () => {
  test.use({ viewport: { width: 1280, height: 900 }, locale: "ja-JP" });

  test("page 1 with more than 50 rows", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity");
    await expect(page.locator("h1")).toContainText("アクティビティ");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(
      encounterCard.locator(".encounter-log-pagination"),
    ).toBeVisible();
    await expect(
      encounterCard.locator(".encounter-log-pagination").getByText("総計"),
    ).toBeVisible();
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(50);
    const scrollBox = await encounterCard
      .locator(".encounter-log-scroll")
      .boundingBox();
    const paginationBox = await encounterCard
      .locator(".encounter-log-pagination")
      .boundingBox();
    expect(scrollBox && paginationBox).toBeTruthy();
    if (scrollBox && paginationBox) {
      expect(paginationBox.y).toBeGreaterThanOrEqual(
        scrollBox.y + scrollBox.height - 2,
      );
    }
    await expect(
      encounterCard.locator(".encounter-log-pagination .el-pagination__total"),
    ).toBeVisible();
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-page1-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("page 2 with more than 50 rows", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await encounterCard.locator(".encounter-log-pagination .btn-next").click();
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(5, {
      timeout: 15_000,
    });
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-page2-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("playtime tab screenshot", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity");
    await page.locator('[data-testid="activity-tab-playtime"]').click();
    const playtimeCard = page.locator(".section-card--playtime");
    await expect(playtimeCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/activity-playtime-tab-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("encounter log with date filter screenshot", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity?from=2025-06-01&to=2025-06-30");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(page.getByRole("combobox", { name: "開始日" })).toHaveValue(
      "2025-06-01",
    );
    await expect(page.getByRole("combobox", { name: "終了日" })).toHaveValue(
      "2025-06-30",
    );
    await expect(encounterCard.locator(".el-table__row").first()).toBeVisible();
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-date-filter-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("no pagination when at most 50 rows", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript());
    await page.goto("/#/activity");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(
      encounterCard.locator(".encounter-log-pagination"),
    ).toHaveCount(0);
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(3);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-no-pagination-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });
});
