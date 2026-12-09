import type { Router } from "vue-router";

/** Navigate to the world detail screen for the given `wrld_*` id. */
export function openWorldDetail(router: Router, worldId: string): void {
  const id = worldId.trim();
  if (!id) return;
  void router.push({ name: "world-detail", params: { worldId: id } });
}
