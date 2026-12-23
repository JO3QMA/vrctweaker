import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import SelfProfileView from "../SelfProfileView.vue";
import { App, SELF_PROFILE_UPDATE_OUTCOME } from "../../wails/app";
import { showToast } from "../../utils/showToast";
import { resetSessionUnlockForStorybook } from "../../composables/useSessionUnlock";

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/me", component: SelfProfileView },
    {
      path: "/settings/account",
      name: "settings-account",
      component: { template: "<div/>" },
    },
    {
      path: "/",
      name: "dashboard",
      component: { template: "<div/>" },
    },
  ],
});

const sampleSelf = {
  vrcUserId: "usr_me",
  displayName: "Self User",
  status: "active",
  isFavorite: false,
  lastUpdated: "2025-01-01T00:00:00Z",
  bio: "old bio",
  pronouns: "they/them",
};

function listFilesRecursive(dir: string): string[] {
  const out: string[] = [];
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      out.push(...listFilesRecursive(full));
    } else if (entry.isFile()) {
      out.push(full);
    }
  }
  return out;
}

describe("SelfProfileView", () => {
  beforeEach(async () => {
    vi.restoreAllMocks();
    resetSessionUnlockForStorybook();
    await router.push("/me");
    await router.isReady();
    vi.spyOn(App, "isLoggedIn").mockResolvedValue(false);
    vi.spyOn(App, "getSelfProfile").mockResolvedValue(sampleSelf);
  });

  it("shows login hint when not logged in", async () => {
    const wrapper = mount(SelfProfileView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    expect(wrapper.text()).toContain("ログインが必要");
    expect(wrapper.find(".settings-link").attributes("href")).toBe(
      "#/settings/account",
    );
  });

  it("loads self profile when logged in", async () => {
    vi.mocked(App.isLoggedIn).mockResolvedValue(true);
    const wrapper = mount(SelfProfileView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    expect(App.getSelfProfile).toHaveBeenCalledWith(false);
    expect(wrapper.text()).toContain("Self User");
  });

  it("applies returned user and shows success toast on saved outcome", async () => {
    vi.mocked(App.isLoggedIn).mockResolvedValue(true);
    const updatedUser = { ...sampleSelf, bio: "new bio", pronouns: "she/her" };
    vi.spyOn(App, "updateSelfProfile").mockResolvedValue({
      user: updatedUser,
      outcome: SELF_PROFILE_UPDATE_OUTCOME.saved,
    });
    const successSpy = vi
      .spyOn(showToast, "success")
      .mockReturnValue({ close: () => {} });

    const wrapper = mount(SelfProfileView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    await wrapper.get('[data-testid="self-profile-edit"]').trigger("click");
    await wrapper
      .get('[data-testid="self-profile-edit-save"]')
      .trigger("click");
    await flushPromises();

    expect(successSpy).toHaveBeenCalledTimes(1);
    expect(wrapper.text()).toContain("new bio");
  });

  it("handles structured partial_bio_saved outcome without extra getSelfProfile call", async () => {
    vi.mocked(App.isLoggedIn).mockResolvedValue(true);
    const partialUser = { ...sampleSelf, bio: "saved bio only" };
    vi.spyOn(App, "updateSelfProfile").mockResolvedValue({
      user: partialUser,
      outcome: SELF_PROFILE_UPDATE_OUTCOME.partialBioSaved,
    });
    const warningSpy = vi
      .spyOn(showToast, "warning")
      .mockReturnValue({ close: () => {} });

    const wrapper = mount(SelfProfileView, {
      global: { plugins: [router] },
    });
    await flushPromises();
    vi.mocked(App.getSelfProfile).mockClear();

    await wrapper.get('[data-testid="self-profile-edit"]').trigger("click");
    await wrapper
      .get('[data-testid="self-profile-edit-save"]')
      .trigger("click");
    await flushPromises();

    expect(warningSpy).toHaveBeenCalledTimes(1);
    expect(App.getSelfProfile).not.toHaveBeenCalled();
    expect(wrapper.text()).toContain("saved bio only");
  });

  it("shows error toast when updateSelfProfile rejects", async () => {
    vi.mocked(App.isLoggedIn).mockResolvedValue(true);
    vi.spyOn(App, "updateSelfProfile").mockRejectedValue(
      new Error("network failure"),
    );
    const errorSpy = vi
      .spyOn(showToast, "error")
      .mockReturnValue({ close: () => {} });

    const wrapper = mount(SelfProfileView, {
      global: { plugins: [router] },
    });
    await flushPromises();

    await wrapper.get('[data-testid="self-profile-edit"]').trigger("click");
    await wrapper
      .get('[data-testid="self-profile-edit-save"]')
      .trigger("click");
    await flushPromises();

    expect(errorSpy).toHaveBeenCalledTimes(1);
    expect(
      wrapper.find('[data-testid="self-profile-edit-form"]').exists(),
    ).toBe(true);
  });

  it("does not match raw Go partial-save sentinel strings in frontend source", () => {
    const srcRoot = path.resolve(__dirname, "../..");
    const sentinel =
      "self profile: bio and links saved; pronouns update failed";
    const offenders: string[] = [];
    for (const file of listFilesRecursive(srcRoot)) {
      if (file.endsWith(".spec.ts") || file.endsWith(".test.ts")) continue;
      if (!/\.(ts|tsx|vue|js|mjs)$/.test(file)) continue;
      const content = readFileSync(file, "utf8");
      if (content.includes(sentinel)) {
        offenders.push(path.relative(srcRoot, file));
      }
    }
    expect(offenders).toEqual([]);
  });
});
