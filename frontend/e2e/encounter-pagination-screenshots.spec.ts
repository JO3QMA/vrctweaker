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
    await expect(encounterCard.locator(".el-table__row")).toHaveCount(50);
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
