import { describe, it, expect, vi, beforeEach } from "vitest";
import { flushPromises } from "@vue/test-utils";
import LauncherJoinWorldSection from "../launcher/LauncherJoinWorldSection.vue";
import { mountLauncherOptions } from "./launcherOptionTestModels";

vi.mock("../../wails/app", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../wails/app")>();
  return {
    ...actual,
    App: {
      ...actual.App,
      getVRChatCurrentUser: vi.fn().mockResolvedValue(null),
      parseLaunchJoinInput: vi.fn(),
    },
  };
});

describe("LauncherJoinWorldSection", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("renders world, instance, region, and paste controls without a standalone card title", async () => {
    const { wrapper } = mountLauncherOptions(LauncherJoinWorldSection);
    await flushPromises();

    expect(wrapper.find('[data-testid="join-world-section"]').exists()).toBe(
      true,
    );
    expect(wrapper.find('[data-testid="join-world-id-input"]').exists()).toBe(
      true,
    );
    expect(
      wrapper.find('[data-testid="join-instance-type-select"]').exists(),
    ).toBe(true);
    expect(
      wrapper.find('[data-testid="join-instance-region-select"]').exists(),
    ).toBe(true);
    expect(
      wrapper.find('[data-testid="join-instance-id-input"]').exists(),
    ).toBe(true);
    expect(wrapper.find('[data-testid="join-world-paste-btn"]').exists()).toBe(
      true,
    );
    expect(wrapper.text()).toContain(
      "設定すると、他の起動オプションの後にvrchat://launchで指定ワールド・インスタンスへ参加します。",
    );
    expect(wrapper.text()).not.toContain("起動時ワールド設定");
    expect(wrapper.find(".join-world-title").exists()).toBe(false);
  });

  it("updates joinWorldId on the shared form model", async () => {
    const { wrapper, launcherFormModel } = mountLauncherOptions(
      LauncherJoinWorldSection,
    );
    await flushPromises();

    const worldId = "wrld_11111111-1111-4111-8111-111111111111";
    await wrapper.find('[data-testid="join-world-id-input"]').setValue(worldId);
    expect(launcherFormModel.joinWorldId).toBe(worldId);
  });
});
