import { describe, it, expect } from "vitest";
import { mount } from "@vue/test-utils";
import type { LaunchProfileDTO } from "../../wails/app";
import LauncherProfileSidebar from "../launcher/LauncherProfileSidebar.vue";

const profiles: LaunchProfileDTO[] = [
  { id: "1", name: "Default", arguments: "", isDefault: true },
  { id: "2", name: "Second", arguments: "", isDefault: false },
];

function mountSidebar(
  props: Partial<InstanceType<typeof LauncherProfileSidebar>["$props"]> = {},
) {
  return mount(LauncherProfileSidebar, {
    props: {
      profiles,
      selectedId: "1",
      dirtyProfileId: null,
      open: true,
      ...props,
    },
  });
}

describe("LauncherProfileSidebar", () => {
  it("renders one card per profile with the default tag on the default profile", () => {
    const wrapper = mountSidebar();

    expect(wrapper.findAll("[data-testid^='profile-card-']")).toHaveLength(2);
    expect(wrapper.find("[data-testid='profile-card-1']").text()).toContain(
      "既定",
    );
    expect(wrapper.find("[data-testid='profile-card-2']").text()).not.toContain(
      "既定",
    );
    expect(wrapper.find(".profile-name").text()).toBe("Default");
  });

  it("marks only the selected profile as active", () => {
    const wrapper = mountSidebar({ selectedId: "2" });

    const active = wrapper.findAll(".profile-card.active");
    expect(active).toHaveLength(1);
    expect(active[0]!.attributes("data-testid")).toBe("profile-card-2");
  });

  it("shows the unsaved dot only next to the profile with unsaved edits", () => {
    const dirty = mountSidebar({ dirtyProfileId: "2" });
    const dots = dirty.findAll("[data-testid='unsaved-dot']");
    expect(dots).toHaveLength(1);
    expect(dots[0]!.attributes("title")).toBe("未保存の変更があります");
    expect(
      dirty
        .find("[data-testid='profile-card-2'] [data-testid='unsaved-dot']")
        .exists(),
    ).toBe(true);

    expect(
      mountSidebar({ dirtyProfileId: null })
        .find("[data-testid='unsaved-dot']")
        .exists(),
    ).toBe(false);
  });

  it("emits select with the clicked profile and addNew from the add button", async () => {
    const wrapper = mountSidebar();

    await wrapper.find("[data-testid='profile-card-2']").trigger("click");
    expect(wrapper.emitted("select")).toEqual([[profiles[1]]]);

    await wrapper.find(".btn-add").trigger("click");
    expect(wrapper.emitted("addNew")).toHaveLength(1);
  });

  it("emits toggle from the sidebar toggle button and exposes the expanded state", async () => {
    const wrapper = mountSidebar();
    const toggle = () => wrapper.get("[data-testid='sidebar-toggle-btn']");

    expect(toggle().attributes("aria-label")).toBe(
      "プロファイル一覧の表示切替",
    );
    expect(toggle().attributes("aria-expanded")).toBe("true");

    await toggle().trigger("click");
    expect(wrapper.emitted("toggle")).toHaveLength(1);

    await wrapper.setProps({ open: false });
    expect(toggle().attributes("aria-expanded")).toBe("false");
  });

  it("hides the profile list and the add button while collapsed", () => {
    const wrapper = mountSidebar({ open: false });

    // v-show で折りたたむ（jsdom では style の inline 指定で確認する）
    expect(
      (wrapper.get(".profiles-list").element as HTMLElement).style.display,
    ).toBe("none");
    expect((wrapper.get(".btn-add").element as HTMLElement).style.display).toBe(
      "none",
    );
    expect(
      (wrapper.get("[data-testid='sidebar-toggle-btn']").element as HTMLElement)
        .style.display,
    ).not.toBe("none");
  });
});
