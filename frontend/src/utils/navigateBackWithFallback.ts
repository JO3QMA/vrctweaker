import type { RouteLocationRaw, Router } from "vue-router";

export function navigateBackWithFallback(
  router: Router,
  fallback: RouteLocationRaw,
): void {
  const back = window.history.state?.back as string | null | undefined;
  if (back != null && back !== "") {
    router.back();
    return;
  }
  void router.push(fallback);
}
