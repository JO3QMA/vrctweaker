import { test, expect, type Page, type Locator } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";
import {
  DISK_USAGE_MOCK_CACHE_LIMIT_100,
  DISK_USAGE_MOCK_DRIVE_DANGER,
  DISK_USAGE_MOCK_DRIVE_WARNING,
  DISK_USAGE_MOCK_ERROR,
  getDiskUsagePairOverrideScript,
} from "./fixtures/disk-usage-mock";

type PanelKind = "picture" | "cache";

async function setUiLocale(page: Page, locale: "ja" | "en") {
  await page.goto("/#/settings/general");
  await page.getByTestId("settings-ui-language").click();
  const label = locale === "ja" ? "日本語" : "English";
  await page
    .locator(".el-select-dropdown__item")
    .filter({ hasText: label })
    .last()
    .click();
  await page.keyboard.press("Escape");
}

function sectionCard(panel: Locator): Locator {
  return panel.locator(
    "xpath=ancestor::div[contains(@class,'section-card')][1]",
  );
}

async function gotoConfigEditor(page: Page) {
  await page.goto("/#/config");
  await expect(page.getByTestId("save-config-btn")).toBeVisible();
}

async function waitForPanelLoaded(page: Page, kind: PanelKind) {
  const panel = page.getByTestId(`disk-usage-panel-${kind}`);
  await panel.scrollIntoViewIfNeeded();
  await expect(panel).toBeVisible();
  await expect(panel.getByTestId("disk-usage-loading")).toHaveCount(0, {
    timeout: 20_000,
  });
}

async function waitForBothPanelsLoaded(page: Page) {
  await waitForPanelLoaded(page, "picture");
  await waitForPanelLoaded(page, "cache");
  await page.waitForTimeout(350);
}

async function assertRefreshTooltipDarkStyles(page: Page) {
  const tooltip = page.locator(".disk-usage-refresh-tooltip.el-popper").last();
  await expect(tooltip).toBeVisible();
  await expect(tooltip).toHaveClass(/is-light/);
  const colors = await tooltip.evaluate((el) => {
    const style = getComputedStyle(el);
    return {
      backgroundColor: style.backgroundColor,
      color: style.color,
    };
  });
  expect(colors.backgroundColor).toBe("rgb(43, 58, 79)");
  expect(colors.color).toBe("rgb(229, 234, 240)");
  return colors;
}

async function screenshotPanelCard(
  page: Page,
  kind: PanelKind,
  artifactPath: string,
) {
  const panel = page.getByTestId(`disk-usage-panel-${kind}`);
  await panel.scrollIntoViewIfNeeded();
  await sectionCard(panel).screenshot({ path: artifactPath });
}

async function captureBothPanels(page: Page, prefix: string, loaded = true) {
  if (loaded) {
    await waitForBothPanelsLoaded(page);
  }
  for (const kind of ["picture", "cache"] as const) {
    await screenshotPanelCard(
      page,
      kind,
      `/opt/cursor/artifacts/${prefix}-${kind}.png`,
    );
  }
}

for (const locale of ["ja", "en"] as const) {
  for (const width of [1280, 768] as const) {
    test(`config disk usage normal ${locale} @ ${width}px (both panels)`, async ({
      browser,
    }) => {
      const context = await browser.newContext({
        viewport: { width, height: 900 },
        locale: locale === "ja" ? "ja-JP" : "en-US",
      });
      const page = await context.newPage();
      await page.addInitScript(getMockWailsInitScript());
      if (locale === "en") await setUiLocale(page, "en");
      await gotoConfigEditor(page);
      await captureBothPanels(
        page,
        `config-disk-usage-normal-${locale}-${width}`,
      );
      await context.close();
    });
  }
}

test("config disk usage loading ja @ 1280px (both panels)", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(
      {
        cache: {
          resolvedPath: "C:\\VRChat\\Cache-WindowsPlayer",
          directoryBytes: 1,
          limitBytes: 30_000_000_000,
          volumeTotalBytes: 100,
          volumeFreeBytes: 50,
        },
        picture: {
          resolvedPath: "C:\\Pictures\\VRChat",
          directoryBytes: 1,
          volumeTotalBytes: 100,
          volumeFreeBytes: 50,
        },
      },
      120_000,
    ),
  );
  await gotoConfigEditor(page);
  await expect(page.getByTestId("disk-usage-loading").first()).toBeVisible();
  await page.waitForTimeout(400);
  await captureBothPanels(page, "config-disk-usage-loading-ja-1280", false);
  await context.close();
});

test("config disk usage error ja @ 1280px (both panels)", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(DISK_USAGE_MOCK_ERROR),
  );
  await gotoConfigEditor(page);
  await waitForBothPanelsLoaded(page);
  await expect(page.getByTestId("disk-usage-error-cache")).toBeVisible();
  await expect(page.getByTestId("disk-usage-error-picture")).toBeVisible();
  await expect(
    page.getByTestId("disk-usage-resolved-path-cache"),
  ).toContainText("Cache-WindowsPlayer");
  await expect(
    page.getByTestId("disk-usage-resolved-path-picture"),
  ).toContainText("Pictures");
  await captureBothPanels(page, "config-disk-usage-error-ja-1280", true);
  await context.close();
});

test("config disk usage error en @ 1280px (cache panel)", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "en-US",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(DISK_USAGE_MOCK_ERROR),
  );
  await setUiLocale(page, "en");
  await gotoConfigEditor(page);
  await waitForPanelLoaded(page, "cache");
  await expect(page.getByTestId("disk-usage-error-cache")).toContainText(
    "Cache directory",
  );
  await screenshotPanelCard(
    page,
    "cache",
    "/opt/cursor/artifacts/config-disk-usage-error-en-1280-cache.png",
  );
  await context.close();
});

test("config disk usage refresh tooltip ja @ 1280px", async ({ browser }) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await gotoConfigEditor(page);
  await waitForBothPanelsLoaded(page);

  const refreshPicture = page.getByTestId("disk-usage-refresh-picture");
  await refreshPicture.scrollIntoViewIfNeeded();
  await refreshPicture.hover();
  const tooltipLocator = page.locator(".disk-usage-refresh-tooltip.el-popper");
  await expect(tooltipLocator.last()).toContainText("再取得", {
    timeout: 5000,
  });
  await assertRefreshTooltipDarkStyles(page);
  await page.waitForTimeout(300);
  await screenshotPanelCard(
    page,
    "picture",
    "/opt/cursor/artifacts/config-disk-usage-tooltip-ja-1280-picture.png",
  );

  await page.mouse.move(0, 0);
  await expect(tooltipLocator).toHaveCount(0, { timeout: 5000 });
  const refreshCache = page.getByTestId("disk-usage-refresh-cache");
  await refreshCache.scrollIntoViewIfNeeded();
  await refreshCache.hover();
  await expect(tooltipLocator.last()).toContainText("再取得", {
    timeout: 5000,
  });
  await assertRefreshTooltipDarkStyles(page);
  await page.waitForTimeout(300);
  await screenshotPanelCard(
    page,
    "cache",
    "/opt/cursor/artifacts/config-disk-usage-tooltip-ja-1280-cache.png",
  );
  await context.close();
});

test("config disk usage threshold cache limit 100% ja @ 1280px", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(DISK_USAGE_MOCK_CACHE_LIMIT_100),
  );
  await gotoConfigEditor(page);
  await waitForBothPanelsLoaded(page);
  await expect(page.getByTestId("cache-limit-pct-cache")).toContainText("100");
  await screenshotPanelCard(
    page,
    "cache",
    "/opt/cursor/artifacts/config-disk-usage-threshold-cache-limit-100-ja-1280-cache.png",
  );
  await screenshotPanelCard(
    page,
    "picture",
    "/opt/cursor/artifacts/config-disk-usage-threshold-cache-limit-100-ja-1280-picture.png",
  );
  await context.close();
});

test("config disk usage threshold drive warning 90-94% ja @ 1280px", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(DISK_USAGE_MOCK_DRIVE_WARNING),
  );
  await gotoConfigEditor(page);
  await waitForBothPanelsLoaded(page);
  const cacheDrivePct = page.getByTestId("drive-pct-cache");
  await expect(cacheDrivePct).toContainText("92.0%");
  await expect(page.getByTestId("drive-pct-picture")).toContainText("92.0%");
  await captureBothPanels(
    page,
    "config-disk-usage-threshold-drive-warning-ja-1280",
  );
  await context.close();
});

test("config disk usage threshold drive danger >=95% ja @ 1280px", async ({
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    getDiskUsagePairOverrideScript(DISK_USAGE_MOCK_DRIVE_DANGER),
  );
  await gotoConfigEditor(page);
  await waitForBothPanelsLoaded(page);
  await expect(page.getByTestId("drive-pct-cache")).toContainText("96.0%");
  await expect(page.getByTestId("drive-pct-picture")).toContainText("96.0%");
  await captureBothPanels(
    page,
    "config-disk-usage-threshold-drive-danger-ja-1280",
  );
  await context.close();
});
