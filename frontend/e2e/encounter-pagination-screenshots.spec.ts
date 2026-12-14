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

async function expectEncounterLogFooterVisible(
  page: import("@playwright/test").Page,
  totalLabel: string,
  options?: { pager?: boolean },
): Promise<void> {
  const footer = page.getByTestId("encounter-log-footer");
  await expect(footer).toBeVisible();
  const footerBox = await footer.boundingBox();
  expect(footerBox).toBeTruthy();
  expect(footerBox!.width).toBeGreaterThan(48);
  expect(footerBox!.height).toBeGreaterThan(12);
  await expect(page.getByTestId("encounter-log-pagination-total")).toHaveText(
    totalLabel,
  );
  const pager = page.getByTestId("encounter-log-pager");
  if (options?.pager) {
    await expect(pager).toBeVisible();
    await expectLocatorHasNonTrivialBox(pager);
  } else {
    await expect(pager).toHaveCount(0);
  }
}

async function expectEncounterLogChromeVisible(
  page: import("@playwright/test").Page,
  totalLabel: string,
  options?: { pager?: boolean },
): Promise<void> {
  const encounterCard = page.locator(".section-card--encounters");
  const firstRow = encounterCard.locator(".el-table__row").first();
  await expectLocatorHasNonTrivialBox(firstRow);
  await expectEncounterLogFooterVisible(page, totalLabel, options);
  const footerBox = await page
    .getByTestId("encounter-log-footer")
    .boundingBox();
  const cardBox = await encounterCard.boundingBox();
  expect(footerBox && cardBox).toBeTruthy();
  expect(footerBox!.y + footerBox!.height).toBeLessThanOrEqual(
    cardBox!.y + cardBox!.height + 2,
  );
}

async function textContentLeftX(locator: Locator): Promise<number> {
  return locator.evaluate((root) => {
    const pick =
      root.querySelector<HTMLElement>(
        "button.timeline-link, a.timeline-link, .timeline-name-muted",
      ) ?? root;
    const range = document.createRange();
    range.selectNodeContents(pick);
    const rect = range.getBoundingClientRect();
    return rect.width > 0 ? rect.x : pick.getBoundingClientRect().x;
  });
}

async function textContentRightX(locator: Locator): Promise<number> {
  return locator.evaluate((root) => {
    const pick =
      root.querySelector<HTMLElement>(
        "button.timeline-link, a.timeline-link, .timeline-name-muted",
      ) ?? root;
    const range = document.createRange();
    range.selectNodeContents(pick);
    const rect = range.getBoundingClientRect();
    return rect.width > 0 ? rect.right : pick.getBoundingClientRect().right;
  });
}

async function expectFriendNameMarkGap(
  page: import("@playwright/test").Page,
  row: Locator,
): Promise<void> {
  const displayCell = row.locator("td").nth(2).locator(".cell");
  const mark = row.locator('[data-testid="encounter-friend-mark"]');
  await expect(mark).toBeVisible();
  const nameRight = await textContentRightX(displayCell);
  const markBox = await mark.boundingBox();
  expect(markBox).toBeTruthy();
  const gap = markBox!.x - nameRight;
  expect(gap).toBeGreaterThanOrEqual(2);
  expect(gap).toBeLessThanOrEqual(6);
}

async function expectDisplayNameAlignsWithHeader(
  page: import("@playwright/test").Page,
  row: Locator,
): Promise<void> {
  const table = page.locator(".section-card--encounters .encounter-log-table");
  const displayHeader = table
    .locator("thead th")
    .filter({ hasText: "表示名" })
    .locator(".cell");
  const displayCell = row.locator("td").nth(2).locator(".cell");
  const displayHeaderX = await textContentLeftX(displayHeader);
  const displayBodyX = await textContentLeftX(displayCell);
  expect(Math.abs(displayBodyX - displayHeaderX)).toBeLessThan(2);
}

async function expectEncounterNameColumnsAlignWithHeaders(
  page: import("@playwright/test").Page,
): Promise<void> {
  const table = page.locator(".section-card--encounters .encounter-log-table");
  const headerCells = table.locator("thead th");
  const worldHeader = headerCells
    .filter({ hasText: "ワールド名" })
    .locator(".cell");
  const firstRow = table.locator("tbody tr").first();
  const worldCell = firstRow.locator("td").nth(3).locator(".cell");

  await expectDisplayNameAlignsWithHeader(page, firstRow);

  const friendRow = table.locator("tbody tr").filter({
    has: page.locator('[data-testid="encounter-friend-mark"]'),
  });
  await expect(friendRow.first()).toBeVisible();
  await expectDisplayNameAlignsWithHeader(page, friendRow.first());
  await expectFriendNameMarkGap(page, friendRow.first());

  const worldHeaderX = await textContentLeftX(worldHeader);
  const worldBodyX = await textContentLeftX(worldCell);
  expect(Math.abs(worldBodyX - worldHeaderX)).toBeLessThan(2);
}

async function expectEncounterToolbarMetrics(
  page: import("@playwright/test").Page,
): Promise<void> {
  const dateWrap = page.getByTestId("encounter-date-range");
  await expect(dateWrap).toBeVisible();
  const dateBox = await dateWrap.boundingBox();
  expect(dateBox).toBeTruthy();
  expect(dateBox!.width).toBeGreaterThan(252);
  expect(dateBox!.width).toBeLessThan(268);

  const refresh = page.getByTestId("activity-refresh");
  await expect(refresh).toBeVisible();
  const refreshBox = await refresh.boundingBox();
  expect(refreshBox).toBeTruthy();
  expect(refreshBox!.width).toBeGreaterThanOrEqual(28);
  expect(refreshBox!.height).toBeGreaterThanOrEqual(28);
}

async function expectPlaytimeChartFillsCard(
  playtimeCard: Locator,
): Promise<void> {
  const body = playtimeCard.locator(".playtime-panel-body");
  const canvas = playtimeCard.locator("canvas");
  await expect(canvas).toBeVisible();
  const bodyBox = await body.boundingBox();
  const canvasBox = await canvas.boundingBox();
  expect(bodyBox && canvasBox).toBeTruthy();
  expect(canvasBox!.height).toBeGreaterThanOrEqual(240);
  expect(canvasBox!.height / bodyBox!.height).toBeGreaterThan(0.55);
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
    await expectEncounterLogFooterVisible(page, "全55件", { pager: true });
    await expectEncounterToolbarMetrics(page);
    await expectEncounterNameColumnsAlignWithHeaders(page);
    await expect(
      encounterCard.locator('[data-testid="encounter-friend-mark"]').first(),
    ).toBeVisible();
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(50);
    const scrollBox = await encounterCard
      .locator(".encounter-log-scroll")
      .boundingBox();
    const paginationBox = await page
      .getByTestId("encounter-log-footer")
      .boundingBox();
    expect(scrollBox && paginationBox).toBeTruthy();
    if (scrollBox && paginationBox) {
      expect(paginationBox.y).toBeGreaterThanOrEqual(
        scrollBox.y + scrollBox.height - 2,
      );
    }
    await expectEncounterLogChromeVisible(page, "全55件", { pager: true });
    await expectLocatorHasNonTrivialBox(encounterCard);
    await expandEncounterScroll(page);
    await page.screenshot({
      path: "/opt/cursor/artifacts/encounter-log-page1-ja.png",
      fullPage: true,
      animations: "disabled",
    });
  });

  test("friend mark tooltip on hover screenshot", async ({ page }) => {
    await page.addInitScript(getMockWailsInitScript({ largeEncounters: true }));
    await page.goto("/#/activity");
    const encounterCard = page.locator(".section-card--encounters");
    await expect(encounterCard.getByText("読み込み中")).toBeHidden({
      timeout: 15_000,
    });
    const friendMark = encounterCard
      .locator('[data-testid="encounter-friend-mark"]')
      .first();
    await friendMark.scrollIntoViewIfNeeded();
    await friendMark.hover();
    const tooltip = page.locator(".activity-refresh-tooltip.el-popper").last();
    await expect(tooltip).toBeVisible();
    await expect(tooltip).toContainText("フレンド");
    await page.waitForTimeout(350);
    await page.screenshot({
      path: "/opt/cursor/artifacts/activity-friend-mark-tooltip-ja.png",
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
      page.getByTestId("encounter-log-pager").getByRole("listitem", {
        name: "page 2",
      }),
    ).toHaveClass(/is-active/);
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(5, {
      timeout: 15_000,
    });
    await expectEncounterLogChromeVisible(page, "全55件", { pager: true });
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
    await expectPlaytimeChartFillsCard(playtimeCard);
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
    const empty = page.getByTestId("activity-playtime-empty");
    await expectLocatorHasNonTrivialBox(empty);
    const body = playtimeCard.locator(".playtime-panel-body");
    const bodyBox = await body.boundingBox();
    const emptyBox = await empty.boundingBox();
    expect(bodyBox && emptyBox).toBeTruthy();
    const emptyCenterY = emptyBox!.y + emptyBox!.height / 2;
    const bodyCenterY = bodyBox!.y + bodyBox!.height / 2;
    expect(Math.abs(emptyCenterY - bodyCenterY)).toBeLessThan(
      bodyBox!.height * 0.12,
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
    await expectEncounterLogFooterVisible(page, "全35件", { pager: false });
    await expectEncounterNameColumnsAlignWithHeaders(page);
    await expectEncounterLogChromeVisible(page, "全35件", { pager: false });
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
    await expectEncounterLogFooterVisible(page, "全3件", { pager: false });
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(3);
    await expectEncounterLogChromeVisible(page, "全3件", { pager: false });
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
