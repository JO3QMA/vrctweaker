import { test } from "@playwright/test";
import { getMockWailsInitScript } from "./fixtures/mock-wails";

type OscHubScene = "idle" | "running" | "error";

function initFor(scene: OscHubScene): string {
  if (scene === "running") {
    return getMockWailsInitScript({ oscHub: { running: true } });
  }
  if (scene === "error") {
    return getMockWailsInitScript({
      oscHub: { runtimeError: "oscHubPortInUse" },
    });
  }
  return getMockWailsInitScript({});
}

const scenes: { scene: OscHubScene; suffix: string }[] = [
  { scene: "idle", suffix: "idle" },
  { scene: "running", suffix: "running" },
  { scene: "error", suffix: "error" },
];

for (const { scene, suffix } of scenes) {
  for (const width of [1280, 390] as const) {
    test(`osc hub ${suffix} ja full page @ ${width}px`, async ({ browser }) => {
      const context = await browser.newContext({
        viewport: { width, height: 900 },
        timezoneId: "Asia/Tokyo",
        locale: "ja-JP",
      });
      const page = await context.newPage();
      await page.addInitScript({ content: initFor(scene) });
      await page.goto("/#/osc-hub");
      await page.waitForSelector('[data-testid="osc-hub-panel"]');
      await page.waitForSelector('[data-testid="osc-hub-target-row-0"]');
      await page.waitForSelector('[data-testid="osc-hub-target-row-1"]');
      await page.waitForSelector('[data-testid="osc-hub-save-btn"]');
      await page.screenshot({
        path: `/opt/cursor/artifacts/osc-hub-${suffix}-ja-${width}px.png`,
        fullPage: true,
      });
      await context.close();
    });
  }
}
