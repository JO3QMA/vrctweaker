import { describe, it, expect } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import Sidebar from "../Sidebar.vue";

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: "/", component: { template: "<div />" } },
    { path: "/activity", component: { template: "<div />" } },
    {
      path: "/worlds/:worldId",
      component: { template: "<div />" },
      meta: { sidebarMenuPath: "/activity" },
    },
    { path: "/video", component: { template: "<div />" } },
    { path: "/config", component: { template: "<div />" } },
    { path: "/settings", component: { template: "<div />" } },
  ],
});

describe("Sidebar", () => {
  it("renders menu items", async () => {
    await router.push("/");
    await router.isReady();
    const wrapper = mount(Sidebar, {
      global: {
        plugins: [router],
      },
    });
    await flushPromises();
    const links = wrapper.findAll(".el-menu-item");
    expect(links.length).toBeGreaterThanOrEqual(7); // 7 main + settings
  });

  it("has dashboard link", async () => {
    const wrapper = mount(Sidebar, {
      global: {
        plugins: [router],
      },
    });
    await flushPromises();
    expect(wrapper.text()).toContain("ダッシュボード");
  });

  it("shows video and avatar moderations nav", async () => {
    const wrapper = mount(Sidebar, {
      global: {
        plugins: [router],
      },
    });
    await flushPromises();
    expect(wrapper.text()).toContain("動画");
    expect(wrapper.text()).toContain("アバター表示設定");
  });

  it("highlights config other on /config", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(Sidebar, {
      global: { plugins: [router] },
    });
    await flushPromises();
    const configOtherItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("その他の設定"));
    expect(configOtherItem?.classes()).toContain("is-active");
  });

  it("highlights activity for world detail route", async () => {
    await router.push("/worlds/wrld_test");
    await router.isReady();
    const wrapper = mount(Sidebar, {
      global: { plugins: [router] },
    });
    await flushPromises();
    const activityItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("アクティビティ"));
    expect(activityItem?.classes()).toContain("is-active");
    const dashboardItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("ダッシュボード"));
    expect(dashboardItem?.classes()).not.toContain("is-active");
  });

  it("renders VtIcon navigation glyphs without emoji", async () => {
    const wrapper = mount(Sidebar, {
      global: {
        plugins: [router],
      },
    });
    await flushPromises();
    expect(wrapper.findAll(".vt-icon").length).toBeGreaterThanOrEqual(8);
    expect(wrapper.html()).not.toMatch(/[\u{1F300}-\u{1FAFF}]/u);
  });
});
