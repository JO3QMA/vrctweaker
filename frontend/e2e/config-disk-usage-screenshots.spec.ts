import { test, expect, type Page } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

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

function diskUsageOverrideScript(
  payload: Record<string, unknown>,
  delayMs = 0,
): string {
  return `
    (function () {
      var app = window.go && window.go.wailsapp && window.go.wailsapp.App;
      if (!app) return;
      var base = ${JSON.stringify(payload)};
      app.GetVRChatConfigDiskUsage = function (kind) {
        return new Promise(function (resolve, reject) {
          var run = function () {
            if (base.reject) {
              reject(new Error(base.reject));
              return;
            }
            var dto = Object.assign({}, base.dto || base);
            if (kind !== "cache") {
              delete dto.limitBytes;
            }
            resolve(dto);
          };
          if (${delayMs} > 0) setTimeout(run, ${delayMs});
          else run();
        });
      };
    })();
  `;
}

async function gotoConfigSections(page: Page) {
  await page.goto("/#/config");
  await expect(page.getByTestId("save-config-btn")).toBeVisible();
  await expect(page.getByTestId("disk-usage-panel-cache")).toBeVisible({
    timeout: 15_000,
  });
  await expect(
    page.getByTestId("disk-usage-loading").first(),
  ).toHaveCount(0, { timeout: 15_000 });
}

for (const locale of ["ja", "en"] as const) {
  for (const width of [1280, 768] as const) {
    test(`config disk usage normal ${locale} @ ${width}px`, async ({
      browser,
    }) => {
      const context = await browser.newContext({
        viewport: { width, height: 900 },
        locale: locale === "ja" ? "ja-JP" : "en-US",
      });
      const page = await context.newPage();
      await page.addInitScript(getMockWailsInitScript());
      if (locale === "en") await setUiLocale(page, "en");
      await gotoConfigSections(page);
      await page.locator(".config-editor").screenshot({
        path: `/opt/cursor/artifacts/config-disk-usage-normal-${locale}-${width}.png`,
      });
      await context.close();
    });
  }
}

test("config disk usage loading ja @ 1280px", async ({ browser }) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    diskUsageOverrideScript(
      {
        dto: {
          resolvedPath: "/mock/cache",
          directoryBytes: 1,
          limitBytes: 30_000_000_000,
          volumeTotalBytes: 100,
          volumeFreeBytes: 50,
        },
      },
      120_000,
    ),
  );
  await page.goto("/#/config");
  await expect(page.getByTestId("save-config-btn")).toBeVisible();
  await expect(page.getByTestId("disk-usage-loading").first()).toBeVisible();
  await page.waitForTimeout(400);
  await page.locator(".config-editor").screenshot({
    path: "/opt/cursor/artifacts/config-disk-usage-loading-ja-1280.png",
  });
  await context.close();
});

test("config disk usage error ja @ 1280px", async ({ browser }) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    diskUsageOverrideScript({ reject: "disk usage path does not exist" }),
  );
  await gotoConfigSections(page);
  await expect(page.getByTestId("disk-usage-error-cache")).toBeVisible();
  await page.locator(".config-editor").screenshot({
    path: "/opt/cursor/artifacts/config-disk-usage-error-ja-1280.png",
  });
  await context.close();
});

test("config disk usage threshold colors ja @ 1280px", async ({ browser }) => {
  const context = await browser.newContext({
    viewport: { width: 1280, height: 900 },
    locale: "ja-JP",
  });
  const page = await context.newPage();
  await page.addInitScript(getMockWailsInitScript());
  await page.addInitScript(
    diskUsageOverrideScript({
      dto: {
        resolvedPath: "/mock/cache",
        directoryBytes: 30_000_000_000,
        limitBytes: 30_000_000_000,
        volumeTotalBytes: 100_000_000_000,
        volumeFreeBytes: 4_000_000_000,
      },
    }),
  );
  await gotoConfigSections(page);
  await expect(page.getByTestId("drive-pct-cache")).toContainText("96");
  await expect(page.getByTestId("cache-limit-pct-cache")).toContainText("100");
  await page.locator(".config-editor").screenshot({
    path: "/opt/cursor/artifacts/config-disk-usage-threshold-ja-1280.png",
  });
  await context.close();
});