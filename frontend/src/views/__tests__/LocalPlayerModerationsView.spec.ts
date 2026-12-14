import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import { i18n } from "../../i18n";
import LocalPlayerModerationsView from "../LocalPlayerModerationsView.vue";
import { App, type UserCacheDTO } from "../../wails/app";
import {
  sampleModerationAccounts,
  sampleModerationEntries,
  sampleModerationStatus,
} from "../../stories/fixtures/avatarModerationsWails";

describe("LocalPlayerModerationsView", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders table rows when supported", async () => {
    vi.spyOn(App, "getLocalPlayerModerationStatus").mockResolvedValue(
      sampleModerationStatus,
    );
    vi.spyOn(App, "listLocalPlayerModerationAccounts").mockResolvedValue(
      sampleModerationAccounts,
    );
    vi.spyOn(App, "listLocalPlayerModerationEntries").mockResolvedValue(
      sampleModerationEntries,
    );
    vi.spyOn(App, "getSelfProfile").mockResolvedValue({
      vrcUserId: sampleModerationAccounts[0].accountUserId,
      displayName: "Self",
      status: "",
      isFavorite: false,
      lastUpdated: "",
    } satisfies UserCacheDTO);

    const wrapper = mount(LocalPlayerModerationsView, {
      global: { plugins: [i18n] },
    });
    await flushPromises();

    const table = wrapper.find('[data-testid="avatar-moderations-table"]');
    expect(table.exists()).toBe(true);
    expect(wrapper.text()).toContain("Cached Friend");
  });

  it("shows VRChat running warning", async () => {
    vi.spyOn(App, "getLocalPlayerModerationStatus").mockResolvedValue({
      ...sampleModerationStatus,
      vrchatRunning: true,
    });
    vi.spyOn(App, "listLocalPlayerModerationAccounts").mockResolvedValue([]);
    vi.spyOn(App, "listLocalPlayerModerationEntries").mockResolvedValue([]);
    vi.spyOn(App, "getSelfProfile").mockResolvedValue({
      vrcUserId: "",
      displayName: "",
      status: "",
      isFavorite: false,
      lastUpdated: "",
    } satisfies UserCacheDTO);

    const wrapper = mount(LocalPlayerModerationsView, {
      global: { plugins: [i18n] },
    });
    await flushPromises();

    expect(
      wrapper
        .find('[data-testid="avatar-moderations-vrchat-running"]')
        .exists(),
    ).toBe(true);
  });
});
