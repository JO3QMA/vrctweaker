import { describe, it, expect } from "vitest";
import { mount } from "@vue/test-utils";
import LauncherEditorToolbar from "../launcher/LauncherEditorToolbar.vue";

describe("LauncherEditorToolbar", () => {
  it("shows the unsaved banner only when there are unsaved edits", () => {
    const dirty = mount(LauncherEditorToolbar, { props: { isDirty: true } });
    const banner = dirty.find("[data-testid='unsaved-banner']");
    expect(banner.exists()).toBe(true);
    expect(banner.text()).toContain("未保存の変更があります");

    expect(
      mount(LauncherEditorToolbar, { props: { isDirty: false } })
        .find("[data-testid='unsaved-banner']")
        .exists(),
    ).toBe(false);
  });

  it("labels the launch, save, duplicate, and delete actions", () => {
    const wrapper = mount(LauncherEditorToolbar, { props: { isDirty: false } });

    expect(wrapper.find(".btn-launch").text()).toBe("この設定で起動");
    expect(wrapper.find(".btn-save").text()).toBe("保存");
    expect(wrapper.find("[data-testid='duplicate-profile-btn']").text()).toBe(
      "複製",
    );
    expect(wrapper.find("[data-testid='delete-profile-btn']").text()).toBe(
      "削除",
    );
    expect(wrapper.find("[data-testid='profile-overflow-btn']").exists()).toBe(
      false,
    );
  });

  it("emits one event per editor action", async () => {
    const wrapper = mount(LauncherEditorToolbar, { props: { isDirty: false } });

    await wrapper.find(".btn-launch").trigger("click");
    await wrapper.find(".btn-save").trigger("click");
    await wrapper
      .find("[data-testid='duplicate-profile-btn']")
      .trigger("click");
    await wrapper.find("[data-testid='delete-profile-btn']").trigger("click");

    expect(wrapper.emitted("launch")).toHaveLength(1);
    expect(wrapper.emitted("save")).toHaveLength(1);
    expect(wrapper.emitted("duplicate")).toHaveLength(1);
    expect(wrapper.emitted("delete")).toHaveLength(1);
  });
});
