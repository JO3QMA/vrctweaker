import { describe, it, expect, vi, beforeEach } from "vitest";
import { mount, flushPromises } from "@vue/test-utils";
import { createRouter, createWebHashHistory } from "vue-router";
import Sidebar from "../Sidebar.vue";
import { App } from "../../wails/app";

vi.mock("../../wails/app", () => ({
  App: {
    runtimeIsWindows: vi.fn(),
  },
}));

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
    {
      path: "/config/particle-limiter",
      component: { template: "<div />" },
    },
    { path: "/settings", component: { template: "<div />" } },
  ],
});

describe("Sidebar", () => {
  beforeEach(() => {
    vi.mocked(App.runtimeIsWindows).mockResolvedValue(false);
  });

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

  it("shows video nav on Windows", async () => {
    vi.mocked(App.runtimeIsWindows).mockResolvedValue(true);
    const wrapper = mount(Sidebar, {
      global: {
        plugins: [router],
      },
    });
    await flushPromises();
    expect(wrapper.text()).toContain("動画");
  });

  it("highlights particle limiter nav on particle limiter route", async () => {
    await router.push("/config/particle-limiter");
    await router.isReady();
    const wrapper = mount(Sidebar, {
      global: { plugins: [router] },
    });
    await flushPromises();
    const particleItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("アバターパーティクル制限"));
    const configOtherItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("その他の設定"));
    expect(particleItem?.classes()).toContain("is-active");
    expect(configOtherItem?.classes()).not.toContain("is-active");
  });

  it("highlights config other on /config only", async () => {
    await router.push("/config");
    await router.isReady();
    const wrapper = mount(Sidebar, {
      global: { plugins: [router] },
    });
    await flushPromises();
    const particleItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("アバターパーティクル制限"));
    const configOtherItem = wrapper
      .findAll(".el-menu-item")
      .find((w) => w.text().includes("その他の設定"));
    expect(configOtherItem?.classes()).toContain("is-active");
    expect(particleItem?.classes()).not.toContain("is-active");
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
