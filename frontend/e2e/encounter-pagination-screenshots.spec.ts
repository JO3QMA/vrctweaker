import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { test, expect } from "@playwright/test";
import type { Locator } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

const SCREENSHOT_PATHS = [
  "/opt/cursor/artifacts/encounter-log-page1-ja.png",
  "/opt/cursor/artifacts/encounter-log-page2-ja.png",
  "/opt/cursor/artifacts/encounter-log-no-pagination-ja.png",
  "/opt/cursor/artifacts/encounter-log-date-filter-ja.png",
  "/opt/cursor/artifacts/activity-playtime-tab-ja.png",
  "/opt/cursor/artifacts/activity-playtime-empty-ja.png",
] as const;

async function expectLocatorHasNonTrivialBox(locator: Locator): Promise<void> {
  await expect(locator).toBeVisible();
  const box = await locator.boundingBox();
  expect(box).toBeTruthy();
  expect(box!.width).toBeGreaterThan(40);
  expect(box!.height).toBeGreaterThan(24);
}

async function expectEncounterLogChromeVisible(
  page: import("@playwright/test").Page,
): Promise<void> {
  const encounterCard = page.locator(".section-card--encounters");
  const firstRow = encounterCard.locator(".el-table__row").first();
  await expectLocatorHasNonTrivialBox(firstRow);
  const pagination = page.getByTestId("encounter-log-pagination");
  if ((await pagination.count()) > 0) {
    await expectLocatorHasNonTrivialBox(pagination);
  }
}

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
    const playtimeCard = document.querySelector(".section-card--playtime");
    if (playtimeCard instanceof HTMLElement) {
      playtimeCard.style.maxHeight = "none";
      playtimeCard.style.height = "auto";
    }
    const tabsContent = document.querySelector(
      ".activity-view-tabs .el-tabs__content",
    );
    if (tabsContent instanceof HTMLElement) {
      tabsContent.style.overflow = "visible";
      tabsContent.style.maxHeight = "none";
    }
  });
}

test.describe("Encounter log pagination screenshots", () => {
  test.describe.configure({ mode: "serial" });

  test.use({
    viewport: { width: 1280, height: 900 },
    deviceScaleFactor: 1,
    locale: "ja-JP",
  });

  test("page 1 with more than 50 rows", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity");
    await expect(page.locator("h1")).toContainText("アクティビティ");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(page.getByTestId("encounter-log-pagination")).toBeVisible();
    await expect(page.getByTestId("encounter-log-pagination-total")).toHaveText(
      "全55件",
    );
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(50);
    const scrollBox = await encounterCard
      .locator(".encounter-log-scroll")
      .boundingBox();
    const paginationBox = await page
      .getByTestId("encounter-log-pagination")
      .boundingBox();
    expect(scrollBox && paginationBox).toBeTruthy();
    if (scrollBox && paginationBox) {
      expect(paginationBox.y).toBeGreaterThanOrEqual(
        scrollBox.y + scrollBox.height - 2,
      );
    }
    await expectEncounterLogChromeVisible(page);
    await expectLocatorHasNonTrivialBox(encounterCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-page1-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("page 2 with more than 50 rows", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity?page=2");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(
      page.getByTestId("encounter-log-pagination").getByRole("listitem", {
        name: "page 2",
      }),
    ).toHaveClass(/is-active/);
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(5, {
      timeout: 15_000,
    });
    await expectEncounterLogChromeVisible(page);
    await expectLocatorHasNonTrivialBox(encounterCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-page2-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("playtime tab with data screenshot", async ({ page }) => {
    await page.addInitScript(
      getMockWailsInitScript({
        largeEncounters: true,
        activityPlaytimeWithData: true,
      }),
    );
    await page.goto("/#/activity");
    await page.getByTestId("activity-tab-playtime").click();
    const playtimeCard = page.locator(".section-card--playtime");
    await expect(playtimeCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(playtimeCard.locator("canvas")).toBeVisible();
    await expect(playtimeCard.getByText("直近14日のプレイ時間")).toBeVisible();
    await expectLocatorHasNonTrivialBox(playtimeCard.locator("canvas"));
    await expectLocatorHasNonTrivialBox(playtimeCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/activity-playtime-tab-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("playtime tab empty state screenshot", async ({ page }) => {
    await page.addInitScript(
      getMockWailsInitScript({
        largeEncounters: true,
        activityPlaytimeEmpty: true,
      }),
    );
    await page.goto("/#/activity");
    await page.getByTestId("activity-tab-playtime").click();
    const playtimeCard = page.locator(".section-card--playtime");
    await expect(playtimeCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    await expect(page.getByTestId("activity-playtime-empty")).toBeVisible();
    await expect(
      playtimeCard.getByText("直近14日のプレイ記録はありません"),
    ).toBeVisible();
    await expectLocatorHasNonTrivialBox(
      page.getByTestId("activity-playtime-empty"),
    );
    await expectLocatorHasNonTrivialBox(playtimeCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/activity-playtime-empty-ja.png",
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
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(35);
    await expect(page.getByTestId("encounter-log-pagination")).toHaveCount(0);
    await expect(encounterCard).not.toContainText("全55件");
    await expectEncounterLogChromeVisible(page);
    await expectLocatorHasNonTrivialBox(encounterCard);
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
    await expect(page.getByTestId("encounter-log-pagination")).toHaveCount(0);
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(3);
    await expectEncounterLogChromeVisible(page);
    await expectLocatorHasNonTrivialBox(encounterCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-no-pagination-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("screenshot artifacts are distinct PNGs", () => {
    const digests = SCREENSHOT_PATHS.map((path) =>
      createHash("md5").update(readFileSync(path)).digest("hex"),
    );
    expect(new Set(digests).size).toBe(SCREENSHOT_PATHS.length);
  });
});
