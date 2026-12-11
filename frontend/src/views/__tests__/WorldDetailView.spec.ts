import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import WorldDetailView from "../WorldDetailView.vue";

const mockGetWorldDetail = vi.fn();

vi.mock("../../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      getWorldDetail: (...args: unknown[]) => mockGetWorldDetail(...args),
    },
  };
});

vi.mock("../../utils/openEncounterHistoryWindow", () => ({
  openEncounterHistoryWindow: vi.fn(),
}));

async function mountView(worldId: string) {
  const router = createRouter({
    history: createWebHashHistory(),
    routes: [
      {
        path: "/worlds/:worldId",
        name: "world-detail",
        component: WorldDetailView,
      },
      {
        path: "/activity",
        name: "activity",
        component: { template: "<div />" },
      },
      {
        path: "/activity/encounter-history",
        name: "encounter-history",
        component: { template: "<div />" },
      },
    ],
  });
  await router.push({ name: "world-detail", params: { worldId } });
  await router.isReady();
  const wrapper = mount(WorldDetailView, {
    global: { plugins: [router] },
  });
  await flushPromises();
  return { wrapper, router };
}

describe("WorldDetailView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("shows warning when world id param is empty", async () => {
    const { wrapper } = await mountView("   ");
    expect(
      wrapper.get('[data-testid="world-detail-load-error"]').text(),
    ).toContain("ワールドID");
    expect(mockGetWorldDetail).not.toHaveBeenCalled();
  });

  it("loads detail and renders readable tag chip labels", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_test",
      displayName: "Test World",
      description: "About",
      tags: ["author_tag_game", "author_tag_chill", "system_approved"],
      metadataStatus: "ok",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_test");
    expect(mockGetWorldDetail).toHaveBeenCalledWith("wrld_test");
    expect(wrapper.get(".world-display-name").text()).toBe("Test World");
    const chips = wrapper.findAll('[data-testid="world-detail-tag-chip"]');
    expect(chips).toHaveLength(3);
    const labels = chips.map((c) => c.text().trim());
    expect(labels).toEqual(["game", "chill", "Approved"]);
    for (const chip of chips) {
      expect(chip.text().trim().length).toBeGreaterThan(0);
    }
  });

  it("navigates to activity when back is clicked without history", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_test",
      displayName: "Test World",
      description: "",
      tags: [],
      metadataStatus: "ok",
      visits: [],
    });
    const { wrapper, router } = await mountView("wrld_test");
    const pushSpy = vi.spyOn(router, "push");
    await wrapper.get('[data-testid="world-detail-back"]').trigger("click");
    expect(pushSpy).toHaveBeenCalledWith({ name: "activity" });
  });

  it("shows thumbnail placeholder when image fails", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_test",
      displayName: "Test World",
      description: "",
      tags: [],
      thumbnailUrl: "https://example.invalid/thumb.png",
      metadataStatus: "ok",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_test");
    const img = wrapper.get('[data-testid="world-detail-thumbnail"]');
    await img.trigger("error");
    expect(
      wrapper
        .find('[data-testid="world-detail-thumbnail-placeholder"]')
        .exists(),
    ).toBe(true);
  });

  it("shows last visited label with full-width colon", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_test",
      displayName: "Test World",
      description: "",
      tags: [],
      metadataStatus: "ok",
      lastVisitedAt: "2025-06-01T10:00:00Z",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_test");
    const text = wrapper.get(".world-last-visited").text();
    expect(text).toContain("最終訪問：");
    expect(text).not.toMatch(/最終訪問:\s/);
  });

  it("places refresh control on the right of the visit toolbar", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_test",
      displayName: "Test World",
      description: "",
      tags: [],
      metadataStatus: "ok",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_test");
    const toolbar = wrapper.get(".visit-toolbar");
    const children = toolbar.element.children;
    expect(children.length).toBeGreaterThanOrEqual(2);
    const last = children[children.length - 1];
    expect(
      last.querySelector('[data-testid="world-detail-refresh"]'),
    ).toBeTruthy();
  });

  it("shows metadata retry only when API unavailable", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_sess",
      displayName: "Local",
      description: "",
      tags: [],
      metadataStatus: "session_expired",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_sess");
    expect(
      wrapper.find('[data-testid="world-detail-metadata-alert"]').exists(),
    ).toBe(true);
    expect(
      wrapper.find('[data-testid="world-detail-metadata-retry"]').exists(),
    ).toBe(false);
  });

  it("shows metadata alert when API unavailable", async () => {
    mockGetWorldDetail.mockResolvedValue({
      worldId: "wrld_x",
      displayName: "Local",
      description: "",
      tags: [],
      metadataStatus: "unavailable",
      visits: [],
    });
    const { wrapper } = await mountView("wrld_x");
    expect(
      wrapper.find('[data-testid="world-detail-metadata-alert"]').exists(),
    ).toBe(true);
  });
});
