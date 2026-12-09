import { describe, expect, it, vi } from "vitest";
import { createRouter, createMemoryHistory } from "vue-router";
import { openWorldDetail } from "../openWorldDetail";

describe("openWorldDetail", () => {
  it("pushes world-detail route with trimmed id", () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: "/worlds/:worldId", name: "world-detail", component: {} },
      ],
    });
    const push = vi.spyOn(router, "push");
    openWorldDetail(router, "  wrld_abc  ");
    expect(push).toHaveBeenCalledWith({
      name: "world-detail",
      params: { worldId: "wrld_abc" },
    });
  });

  it("ignores empty world id", () => {
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [],
    });
    const push = vi.spyOn(router, "push");
    openWorldDetail(router, "   ");
    expect(push).not.toHaveBeenCalled();
  });
});
