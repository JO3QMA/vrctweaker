import type { Page } from "@playwright/test";

/** Stabilize App.vue route fade for deterministic screenshots. */
export const MOTION_KILL_STYLE = `
  *, *::before, *::after {
    transition-duration: 0ms !important;
    animation-duration: 0ms !important;
  }
  .fade-enter-active,
  .fade-leave-active,
  .fade-enter-from,
  .fade-leave-to {
    transition: none !important;
    opacity: 1 !important;
  }
`;

export async function disablePageMotionEarly(page: Page) {
  await page.addInitScript((css) => {
    const install = () => {
      if (document.getElementById("e2e-motion-kill")) return;
      const style = document.createElement("style");
      style.id = "e2e-motion-kill";
      style.textContent = css;
      document.head.appendChild(style);
    };
    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", install);
    } else {
      install();
    }
  }, MOTION_KILL_STYLE);
}

export async function disablePageMotionAfterNav(page: Page) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.addStyleTag({ content: MOTION_KILL_STYLE });
}

export async function waitForRouteFadeComplete(
  page: Page,
  viewSelector: string,
) {
  await page.waitForFunction(
    (selector) => {
      const routeRoot = document.querySelector(
        ".router-outlet-host > *",
      ) as HTMLElement | null;
      const view = document.querySelector(selector) as HTMLElement | null;
      if (!routeRoot || !view) return false;
      const opaque = (el: HTMLElement) =>
        Number.parseFloat(getComputedStyle(el).opacity) >= 0.99;
      return opaque(routeRoot) && opaque(view);
    },
    viewSelector,
    { timeout: 15_000 },
  );
}
