import type { RouteLocationRaw, Router } from "vue-router";

export function navigateBackWithFallback(
  router: Router,
  fallback: RouteLocationRaw,
): void {
  const back = window.history.state?.back;
  if (typeof back === "string" && back.trim() !== "") {
    router.back();
    return;
  }
  void router.push(fallback);
}
