import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import ActivityView from "../ActivityView.vue";
import type { UserEncounterDTO } from "../../wails/app";

const ENCOUNTER_PAGE_SIZE = 50;

function stubEncounter(
  row: Partial<UserEncounterDTO> & Pick<UserEncounterDTO, "id" | "joinedAt">,
): UserEncounterDTO {
  return {
    vrcUserId: "",
    displayName: "",
    instanceId: "",
    isFirstEncounter: false,
    isListableFriend: false,
    ...row,
  };
}

type EncounterSeed = Partial<UserEncounterDTO> &
  Pick<UserEncounterDTO, "id" | "joinedAt">;

function encounterStayOverlapsRange(
  joinedAt: string,
  leftAt: string | undefined,
  fromISO: string,
  toISO: string,
): boolean {
  if (!fromISO || !toISO) return true;
  const rangeStart = new Date(`${fromISO}T00:00:00`);
  const rangeEnd = new Date(`${toISO}T23:59:59.999`);
  const joined = new Date(joinedAt);
  if (Number.isNaN(joined.getTime()) || joined > rangeEnd) return false;
  const leftStr = (leftAt ?? "").trim();
  if (!leftStr) return true;
  const left = new Date(leftStr);
  if (Number.isNaN(left.getTime())) return true;
  return left >= rangeStart;
}

function paginateEncounters(
  all: EncounterSeed[],
  page: number,
  displayNameFilter: string,
  fromISO: string,
  toISO: string,
): { items: UserEncounterDTO[]; total: number; pageSize: number } {
  const q = displayNameFilter.trim().toLowerCase();
  let normalized = all.map((e) => stubEncounter(e));
  if (q) {
    normalized = normalized.filter((e) =>
      e.displayName.toLowerCase().includes(q),
    );
  }
  const filtered = normalized.filter((e) =>
    encounterStayOverlapsRange(e.joinedAt, e.leftAt, fromISO, toISO),
  );
  const start = (page - 1) * ENCOUNTER_PAGE_SIZE;
  return {
    items: filtered.slice(start, start + ENCOUNTER_PAGE_SIZE),
    total: filtered.length,
    pageSize: ENCOUNTER_PAGE_SIZE,
  };
}

const {
  mockEncountersPage,
  encounterFixture,
  mockGetActivityStats,
  mockGetLogRetentionDays,
  mockResolveUserProfileNavigation,
} = vi.hoisted(() => {
  const encounterFixture = { value: [] as EncounterSeed[] };
  return {
    encounterFixture,
    mockEncountersPage: vi.fn(
      (
        page: number,
        displayNameFilter: string,
        fromISO: string,
        toISO: string,
      ) =>
        Promise.resolve(
          paginateEncounters(
            encounterFixture.value,
            page,
            displayNameFilter,
            fromISO,
            toISO,
          ),
        ),
    ),
    mockGetActivityStats: vi.fn().mockResolvedValue({
      dailyPlaySeconds: [],
      topWorlds: [],
    }),
    mockGetLogRetentionDays: vi.fn().mockResolvedValue(30),
    mockResolveUserProfileNavigation: vi.fn().mockResolvedValue({
      openInFriendsView: false,
      openInSelfProfile: false,
      user: {
        vrcUserId: "stub",
        displayName: "Stub",
        status: "",
        isFavorite: false,
        lastUpdated: "",
      },
    }),
  };
});

const runtimeHooks = vi.hoisted(() => ({
  encountersChangedHandler: null as (() => void) | null,
}));

vi.mock("../../utils/openEncounterHistoryWindow", () => ({
  openEncounterHistoryWindow: vi.fn(),
}));

vi.mock("../../components/PlayTimeChart.vue", () => ({
  default: {
    name: "PlayTimeChartStub",
    template: '<div class="playtime-chart-stub" />',
  },
}));

vi.mock("../../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      encountersPage: mockEncountersPage,
      getActivityStats: mockGetActivityStats,
      getLogRetentionDays: mockGetLogRetentionDays,
      resolveUserProfileNavigation: mockResolveUserProfileNavigation,
    },
  };
});

vi.mock("../../wails/runtime", () => ({
  getRuntime: () => ({
    EventsOn: (event: string, handler: () => void) => {
      if (event === "activity:encounters-changed") {
        runtimeHooks.encountersChangedHandler = handler;
      }
      return () => {};
    },
  }),
}));

import { openEncounterHistoryWindow } from "../../utils/openEncounterHistoryWindow";

describe("ActivityView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    runtimeHooks.encountersChangedHandler = null;
    encounterFixture.value = [];
    mockEncountersPage.mockClear();
    mockGetActivityStats.mockResolvedValue({
      dailyPlaySeconds: [],
      topWorlds: [],
    });
    mockGetLogRetentionDays.mockResolvedValue(30);
  });

  async function mountActivity() {
    const router = createRouter({
      history: createWebHashHistory(),
      routes: [
        { path: "/activity", component: ActivityView },
        {
          path: "/friends",
          name: "friends",
          component: { template: "<div/>" },
        },
        {
          path: "/user-profile",
          name: "user-profile",
          component: { template: "<div/>" },
        },
      ],
    });
    await router.push("/activity");
    await router.isReady();
    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();
    await wrapper.vm.$nextTick();
    return { wrapper, router };
  }

  async function clickPlaytimeTab(
    wrapper: Awaited<ReturnType<typeof mountActivity>>["wrapper"],
  ) {
    const items = wrapper.findAll(".el-tabs__item");
    const playtime = items.find((tab) => tab.text().includes("プレイ時間"));
    if (!playtime) throw new Error("playtime tab not found");
    await playtime.trigger("click");
    await flushPromises();
  }

  it("uses tab layout with encounter scroll region and playtime panel", async () => {
    const { wrapper } = await mountActivity();

    expect(wrapper.find(".activity-view-tabs").exists()).toBe(true);
    expect(wrapper.find(".el-tabs__item.is-active").text()).toContain(
      "遭遇ログ",
    );
    expect(wrapper.find(".encounter-log-scroll").exists()).toBe(true);
  });

  it("starts on the encounter log tab by default", async () => {
    const { wrapper } = await mountActivity();
    expect(wrapper.find(".el-tabs__item.is-active").text()).toContain(
      "遭遇ログ",
    );
    expect(wrapper.find(".encounter-log-scroll").exists()).toBe(true);
  });

  it("switches to playtime tab when clicked", async () => {
    mockGetActivityStats.mockImplementation(async (fromISO: string) => ({
      dailyPlaySeconds: [{ date: fromISO, seconds: 1200 }],
      topWorlds: [],
    }));
    const { wrapper } = await mountActivity();
    await clickPlaytimeTab(wrapper);
    expect(wrapper.find(".el-tabs__item.is-active").text()).toContain(
      "プレイ時間",
    );
    expect(wrapper.find(".playtime-chart-stub").exists()).toBe(true);
  });

  it("display name click pushes friends route when resolve says friend", async () => {
    encounterFixture.value = [
      stubEncounter({
        id: "1",
        vrcUserId: "u1",
        displayName: "EncUser",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      }),
    ];
    mockResolveUserProfileNavigation.mockResolvedValue({
      openInFriendsView: true,
      openInSelfProfile: false,
      user: {
        vrcUserId: "u1",
        displayName: "EncUser",
        status: "active",
        isFavorite: false,
        lastUpdated: "",
      },
    });

    const router = createRouter({
      history: createWebHashHistory(),
      routes: [
        { path: "/activity", component: ActivityView },
        {
          path: "/friends",
          name: "friends",
          component: { template: "<div/>" },
        },
        {
          path: "/user-profile",
          name: "user-profile",
          component: { template: "<div/>" },
        },
      ],
    });
    await router.push("/activity");
    await router.isReady();
    const pushSpy = vi.spyOn(router, "push");

    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();
    await wrapper.vm.$nextTick();

    await wrapper.find(".timeline-link").trigger("click");
    await flushPromises();

    expect(mockResolveUserProfileNavigation).toHaveBeenCalledWith("u1");
    expect(pushSpy).toHaveBeenCalledWith({
      name: "friends",
      query: { vrcUserId: "u1" },
    });
  });

  it("display name click pushes user-profile when resolve says non-friend", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u2",
        displayName: "Stranger",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    mockResolveUserProfileNavigation.mockResolvedValue({
      openInFriendsView: false,
      openInSelfProfile: false,
      user: {
        vrcUserId: "u2",
        displayName: "Stranger",
        status: "",
        isFavorite: false,
        lastUpdated: "",
      },
    });

    const router = createRouter({
      history: createWebHashHistory(),
      routes: [
        { path: "/activity", component: ActivityView },
        {
          path: "/friends",
          name: "friends",
          component: { template: "<div/>" },
        },
        {
          path: "/user-profile",
          name: "user-profile",
          component: { template: "<div/>" },
        },
      ],
    });
    await router.push("/activity");
    await router.isReady();
    const pushSpy = vi.spyOn(router, "push");

    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();
    await wrapper.vm.$nextTick();

    await wrapper.find(".timeline-link").trigger("click");
    await flushPromises();

    expect(pushSpy).toHaveBeenCalledWith({
      name: "user-profile",
      query: { vrcUserId: "u2", displayName: "Stranger" },
    });
  });

  it("display name click pushes me route when resolve says self", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "usr_self",
        displayName: "Me",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    mockResolveUserProfileNavigation.mockResolvedValue({
      openInFriendsView: false,
      openInSelfProfile: true,
      user: {
        vrcUserId: "usr_self",
        displayName: "Me",
        status: "active",
        isFavorite: false,
        lastUpdated: "",
      },
    });

    const router = createRouter({
      history: createWebHashHistory(),
      routes: [
        { path: "/activity", component: ActivityView },
        { path: "/me", name: "me", component: { template: "<div/>" } },
      ],
    });
    await router.push("/activity");
    await router.isReady();
    const pushSpy = vi.spyOn(router, "push");

    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    await wrapper.find(".timeline-link").trigger("click");
    await flushPromises();

    expect(pushSpy).toHaveBeenCalledWith({ name: "me" });
  });

  it("display name click falls back to user-profile when resolve rejects", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u3",
        displayName: "FailUser",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    mockResolveUserProfileNavigation.mockRejectedValue(new Error("boom"));

    const router = createRouter({
      history: createWebHashHistory(),
      routes: [
        { path: "/activity", component: ActivityView },
        {
          path: "/friends",
          name: "friends",
          component: { template: "<div/>" },
        },
        {
          path: "/user-profile",
          name: "user-profile",
          component: { template: "<div/>" },
        },
      ],
    });
    await router.push("/activity");
    await router.isReady();
    const pushSpy = vi.spyOn(router, "push");

    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();
    await wrapper.vm.$nextTick();

    await wrapper.find(".timeline-link").trigger("click");
    await flushPromises();

    expect(pushSpy).toHaveBeenCalledWith({
      name: "user-profile",
      query: { vrcUserId: "u3", displayName: "FailUser" },
    });
  });

  it("shows encounter friend mark only for listable friends", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "FriendUser",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
        isListableFriend: true,
      },
      {
        id: "2",
        vrcUserId: "u2",
        displayName: "Stranger",
        instanceId: "inst",
        joinedAt: "2024-01-02T12:00:00.000Z",
        isListableFriend: false,
      },
      {
        id: "3",
        vrcUserId: "",
        displayName: "Anonymous",
        instanceId: "inst",
        joinedAt: "2024-01-03T12:00:00.000Z",
        isListableFriend: false,
      },
    ];
    const { wrapper } = await mountActivity();

    const marks = wrapper.findAll('[data-testid="encounter-friend-mark"]');
    expect(marks).toHaveLength(1);
    expect(marks[0]!.attributes("aria-label")).toBe("フレンド");
    expect(marks[0]!.attributes("title")).toBeUndefined();

    const friendCell = wrapper
      .findAll(".encounter-name-label")
      .find((c) => c.find('[data-testid="encounter-friend-mark"]').exists());
    expect(friendCell).toBeDefined();
    const linkEl = friendCell!.find(".timeline-link").element;
    const markEl = marks[0]!.element;
    expect(linkEl.compareDocumentPosition(markEl)).toBe(
      Node.DOCUMENT_POSITION_FOLLOWING,
    );
  });

  it("loads encounters, stats, and retention days on mount", async () => {
    await mountActivity();
    expect(mockEncountersPage).toHaveBeenCalled();
    expect(mockGetActivityStats).toHaveBeenCalled();
    expect(mockGetLogRetentionDays).toHaveBeenCalled();
  });

  it("shows retention hint at page level with configured days", async () => {
    mockGetLogRetentionDays.mockResolvedValue(45);
    const { wrapper } = await mountActivity();
    const hint = wrapper.find(".page-retention-hint");
    expect(hint.exists()).toBe(true);
    expect(hint.text()).toContain("45");
    expect(
      wrapper.find(".section-card--encounters .retention-hint").exists(),
    ).toBe(false);
  });

  it("shows dynamic playtime panel title from retention cap", async () => {
    mockGetLogRetentionDays.mockResolvedValue(7);
    const { wrapper } = await mountActivity();
    await clickPlaytimeTab(wrapper);
    expect(wrapper.find(".playtime-panel-title").text()).toContain("7");
  });

  it("shows playtime chart when stats are available on playtime tab", async () => {
    mockGetActivityStats.mockImplementation(async (fromISO: string) => ({
      dailyPlaySeconds: [{ date: fromISO, seconds: 3600 }],
      topWorlds: [],
    }));
    const { wrapper } = await mountActivity();
    await clickPlaytimeTab(wrapper);
    expect(wrapper.find(".playtime-chart-stub").exists()).toBe(true);
  });

  it("shows playtime empty state when recent days are all zero", async () => {
    mockGetActivityStats.mockResolvedValue({
      dailyPlaySeconds: [],
      topWorlds: [],
    });
    const { wrapper } = await mountActivity();
    await flushPromises();
    await clickPlaytimeTab(wrapper);
    expect(
      wrapper.find('[data-testid="activity-playtime-empty"]').exists(),
    ).toBe(true);
    expect(wrapper.find(".playtime-chart-stub").exists()).toBe(false);
  });

  it("filters encounters by display name", async () => {
    vi.useFakeTimers();
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "Alpha",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
      {
        id: "2",
        vrcUserId: "u2",
        displayName: "Beta",
        instanceId: "inst",
        joinedAt: "2024-01-02T12:00:00.000Z",
      },
    ];
    const { wrapper } = await mountActivity();

    const input = wrapper.find(".filters .el-input input");
    await input.setValue("beta");
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();

    expect(mockEncountersPage).toHaveBeenCalledWith(1, "beta", "", "");
    expect(wrapper.text()).toContain("Beta");
    expect(wrapper.text()).not.toContain("Alpha");
    vi.useRealTimers();
  });

  it("reloads encounters and stats when refresh button is clicked", async () => {
    const { wrapper } = await mountActivity();
    mockEncountersPage.mockClear();
    mockGetActivityStats.mockClear();

    await wrapper.get('[data-testid="activity-refresh"]').trigger("click");
    await flushPromises();

    expect(mockEncountersPage).toHaveBeenCalledTimes(1);
    expect(mockGetActivityStats).toHaveBeenCalledTimes(1);
  });

  it("resets to page 1 when encounter date range changes", async () => {
    const many: EncounterSeed[] = Array.from({ length: 55 }, (_, i) => ({
      id: `enc-${i}`,
      vrcUserId: `u-${i}`,
      displayName: `User${i}`,
      instanceId: "inst",
      joinedAt: `2024-01-01T12:${String(i).padStart(2, "0")}:00.000Z`,
    }));
    encounterFixture.value = many;
    const router = createRouter({
      history: createWebHashHistory(),
      routes: [{ path: "/activity", component: ActivityView }],
    });
    await router.push({ path: "/activity", query: { page: "2" } });
    const wrapper = mount(ActivityView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    mockEncountersPage.mockClear();
    const picker = wrapper.findComponent({ name: "ElDatePicker" });
    await picker.setValue(["2024-06-01", "2024-06-07"]);
    await picker.vm.$emit("change", ["2024-06-01", "2024-06-07"]);
    await flushPromises();

    expect(mockEncountersPage).toHaveBeenCalledWith(
      1,
      "",
      "2024-06-01",
      "2024-06-07",
    );
    expect(router.currentRoute.value.query.page).toBeUndefined();
    expect(router.currentRoute.value.query.from).toBe("2024-06-01");
    expect(router.currentRoute.value.query.to).toBe("2024-06-07");
  });

  it("renders muted display name when encounter has no vrcUserId", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "",
        displayName: "Anonymous",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    const { wrapper } = await mountActivity();

    expect(wrapper.find(".timeline-name-muted").text()).toBe("Anonymous");
    expect(wrapper.find(".timeline-link").exists()).toBe(false);
  });

  it("shows still-present label for open encounter", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "StillHere",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
        leftAt: "",
      },
    ];
    const { wrapper } = await mountActivity();
    expect(wrapper.text()).toContain("滞在中");
  });

  it("opens world encounter history when world link is clicked", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "User",
        worldId: "wrld_abc",
        worldDisplayName: "Test World",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    const { wrapper, router } = await mountActivity();

    const worldLinks = wrapper.findAll(".timeline-link");
    await worldLinks[worldLinks.length - 1]!.trigger("click");

    expect(openEncounterHistoryWindow).toHaveBeenCalledWith(
      router,
      "world",
      "wrld_abc",
    );
  });

  it("debounces activity refresh on activity:encounters-changed event", async () => {
    vi.useFakeTimers();
    await mountActivity();
    mockEncountersPage.mockClear();
    mockGetActivityStats.mockClear();

    runtimeHooks.encountersChangedHandler?.();
    runtimeHooks.encountersChangedHandler?.();
    expect(mockEncountersPage).not.toHaveBeenCalled();
    expect(mockGetActivityStats).not.toHaveBeenCalled();

    await vi.advanceTimersByTimeAsync(400);
    expect(mockEncountersPage).toHaveBeenCalledTimes(1);
    expect(mockGetActivityStats).toHaveBeenCalledTimes(1);
    vi.useRealTimers();
  });

  it("shows empty encounters message when list is empty", async () => {
    encounterFixture.value = [];
    mockEncountersPage.mockClear();
    const { wrapper } = await mountActivity();
    expect(wrapper.find(".empty").text()).toContain("遭遇");
  });

  it("keeps the encounter table mounted during background refresh", async () => {
    vi.useFakeTimers();
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "Alpha",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    const { wrapper } = await mountActivity();
    expect(wrapper.find(".el-table").exists()).toBe(true);

    // バックグラウンド更新が保留中でも loading でテーブルを差し替えず維持する（#27）
    mockEncountersPage.mockReturnValue(
      new Promise(() => {}) as ReturnType<typeof mockEncountersPage>,
    );
    runtimeHooks.encountersChangedHandler?.();
    await vi.advanceTimersByTimeAsync(400);

    expect(wrapper.find(".encounter-log-scroll .loading").exists()).toBe(false);
    expect(wrapper.find(".el-table").exists()).toBe(true);
    vi.useRealTimers();
  });

  it("shows loading when the refresh button is explicitly clicked", async () => {
    vi.useFakeTimers();
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "Alpha",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    const { wrapper } = await mountActivity();

    // 明示的な「更新」ボタンは loading 付き更新のまま（イベントオブジェクトが
    // background に入らないよう false を明示的に渡す）
    mockEncountersPage.mockReturnValue(
      new Promise(() => {}) as ReturnType<typeof mockEncountersPage>,
    );
    await wrapper.get('[data-testid="activity-refresh"]').trigger("click");
    await wrapper.vm.$nextTick();

    expect(wrapper.find(".encounter-log-scroll .loading").exists()).toBe(true);
    expect(wrapper.find(".el-table").exists()).toBe(false);
    vi.useRealTimers();
  });

  it("discards a stale background encounters response after a foreground load", async () => {
    encounterFixture.value = [
      {
        id: "1",
        vrcUserId: "u1",
        displayName: "Alpha",
        instanceId: "inst",
        joinedAt: "2024-01-01T12:00:00.000Z",
      },
    ];
    const { wrapper } = await mountActivity();

    // バックグラウンド更新を保留にし、その後に明示更新（新世代）を完了させる
    let resolveBg!: (v: {
      items: UserEncounterDTO[];
      total: number;
      pageSize: number;
    }) => void;
    const backgroundPromise = new Promise<{
      items: UserEncounterDTO[];
      total: number;
      pageSize: number;
    }>((res) => {
      resolveBg = res;
    });
    let deferBackgroundResponse = false;
    mockEncountersPage.mockImplementation(
      (page, displayNameFilter, fromISO, toISO) => {
        if (deferBackgroundResponse) {
          deferBackgroundResponse = false;
          return backgroundPromise;
        }
        return Promise.resolve(
          paginateEncounters(
            encounterFixture.value,
            page,
            displayNameFilter,
            fromISO,
            toISO,
          ),
        );
      },
    );
    deferBackgroundResponse = true;
    vi.useFakeTimers();
    runtimeHooks.encountersChangedHandler?.();
    await vi.advanceTimersByTimeAsync(400);
    await flushPromises();
    vi.useRealTimers();
    expect(deferBackgroundResponse).toBe(false);

    encounterFixture.value = [
      {
        id: "2",
        vrcUserId: "u2",
        displayName: "Beta",
        instanceId: "inst",
        joinedAt: "2024-01-02T12:00:00.000Z",
      },
    ];
    vi.useFakeTimers();
    const filterInput = wrapper.find(".filters .el-input input");
    await filterInput.setValue("Beta");
    await vi.advanceTimersByTimeAsync(300);
    await flushPromises();
    vi.useRealTimers();
    expect(mockEncountersPage.mock.calls.length).toBeGreaterThanOrEqual(3);
    expect(wrapper.find(".section-card--encounters").text()).toContain("Beta");

    // 古いバックグラウンド応答が後から届いても上書きしない
    resolveBg({
      items: [
        {
          id: "3",
          vrcUserId: "u3",
          displayName: "Stale",
          instanceId: "inst",
          joinedAt: "2024-01-03T12:00:00.000Z",
          isFirstEncounter: false,
          isListableFriend: false,
        },
      ],
      total: 1,
      pageSize: ENCOUNTER_PAGE_SIZE,
    });
    await flushPromises();

    expect(wrapper.find(".section-card--encounters").text()).toContain("Beta");
    expect(wrapper.find(".section-card--encounters").text()).not.toContain(
      "Stale",
    );
  });

  it("requests the selected page and scrolls the log on page change", async () => {
    const many: EncounterSeed[] = Array.from({ length: 55 }, (_, i) => ({
      id: `enc-${i}`,
      vrcUserId: `u-${i}`,
      displayName: `User${i}`,
      instanceId: "inst",
      joinedAt: `2024-01-01T12:${String(i).padStart(2, "0")}:00.000Z`,
    }));
    encounterFixture.value = many;
    const { wrapper } = await mountActivity();
    await flushPromises();

    expect(wrapper.find(".encounter-log-pagination").exists()).toBe(true);
    expect(wrapper.findAll(".el-table__row")).toHaveLength(50);

    const pageButtons = wrapper.findAll(
      ".encounter-log-pagination .el-pager li.number",
    );
    await pageButtons[pageButtons.length - 1]!.trigger("click");
    await flushPromises();

    expect(mockEncountersPage).toHaveBeenCalledWith(2, "", "", "");
    expect(wrapper.findAll(".el-table__row")).toHaveLength(5);
  });

  it("keeps pagination outside the scroll region", async () => {
    const many: EncounterSeed[] = Array.from({ length: 55 }, (_, i) => ({
      id: `enc-${i}`,
      vrcUserId: `u-${i}`,
      displayName: `User${i}`,
      instanceId: "inst",
      joinedAt: `2024-01-01T12:${String(i).padStart(2, "0")}:00.000Z`,
    }));
    encounterFixture.value = many;
    const { wrapper } = await mountActivity();
    await flushPromises();
    const card = wrapper.find(".section-card--encounters");
    expect(card.find(".encounter-log-scroll").exists()).toBe(true);
    expect(card.find(".encounter-log-pagination").exists()).toBe(true);
  });
});
