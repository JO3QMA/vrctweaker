import { createApp } from "vue";
import { createRouter, createWebHashHistory } from "vue-router";
/** Dark theme is fixed; requires `class="dark"` on `<html>` (see docs/agents/dark-mode-fixed.md). */
import "element-plus/theme-chalk/dark/css-vars.css";
import App from "./App.vue";
import type { RouteRecordRaw } from "vue-router";
import { i18n } from "./i18n";
import { settingsChildRoutes } from "./views/settings/settingsSections";
import "./element-plus/function-api-styles";
import "./assets/style.css";

declare module "vue-router" {
  interface RouteMeta {
    /** vue-i18n key under `routes.*` */
    titleKey?: string;
    bare?: boolean;
    /**
     * ルート内のネストした要素が縦スクロールする。App.vue はルート直下に
     * `overflow-y: auto` を当てず、`main-scroll-region` で余白を当てる。
     */
    selfScroll?: boolean;
    /** Sidebar el-menu `index` override (e.g. world detail → activity). */
    sidebarMenuPath?: string;
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "dashboard",
    component: () => import("./views/DashboardView.vue"),
    meta: { titleKey: "routes.dashboard" },
  },
  {
    path: "/launcher",
    name: "launcher",
    component: () => import("./views/LauncherView.vue"),
    meta: { titleKey: "routes.launcher" },
  },
  {
    path: "/gallery",
    name: "gallery",
    component: () => import("./views/GalleryView.vue"),
    meta: { titleKey: "routes.gallery", selfScroll: true },
  },
  {
    path: "/activity",
    name: "activity",
    component: () => import("./views/ActivityView.vue"),
    meta: { titleKey: "routes.activity", selfScroll: true },
  },
  {
    path: "/activity/encounter-history",
    name: "encounter-history",
    component: () => import("./views/EncounterHistoryDetailView.vue"),
    meta: { titleKey: "routes.encounterHistory", bare: true },
  },
  {
    path: "/me",
    name: "me",
    component: () => import("./views/SelfProfileView.vue"),
    meta: { titleKey: "routes.me", selfScroll: true },
  },
  {
    path: "/friends",
    name: "friends",
    component: () => import("./views/FriendsView.vue"),
    meta: { titleKey: "routes.friends", selfScroll: true },
  },
  {
    path: "/user-profile",
    name: "user-profile",
    component: () => import("./views/UserProfileDetailView.vue"),
    meta: { titleKey: "routes.user", selfScroll: true },
  },
  {
    path: "/worlds/:worldId",
    name: "world-detail",
    component: () => import("./views/WorldDetailView.vue"),
    meta: {
      titleKey: "routes.worldDetail",
      selfScroll: true,
      sidebarMenuPath: "/activity",
    },
  },
  {
    path: "/automation",
    name: "automation",
    component: () => import("./views/AutomationView.vue"),
    meta: { titleKey: "routes.automation", selfScroll: true },
  },
  {
    path: "/config",
    name: "config",
    component: () => import("./views/ConfigView.vue"),
    meta: { titleKey: "routes.configOther" },
  },
  {
    path: "/avatar-moderations",
    name: "avatar-moderations",
    component: () => import("./views/LocalPlayerModerationsView.vue"),
    meta: { titleKey: "routes.avatarModerations", selfScroll: true },
  },
  {
    path: "/config/particle-limiter",
    redirect: { path: "/config", hash: "#config-particle-limiter" },
  },
  {
    path: "/osc-hub",
    name: "osc-hub",
    component: () => import("./views/OscHubView.vue"),
    meta: { titleKey: "routes.oscHub", selfScroll: true },
  },
  {
    path: "/video",
    name: "video",
    component: () => import("./views/VideoView.vue"),
    meta: { titleKey: "routes.video" },
  },
  {
    path: "/settings",
    component: () => import("./views/SettingsView.vue"),
    meta: { titleKey: "routes.settings", selfScroll: true },
    children: settingsChildRoutes(),
  },
  {
    path: "/licenses",
    name: "licenses",
    component: () => import("./views/LicensesView.vue"),
    meta: { titleKey: "routes.licenses" },
  },
  {
    path: "/legal/privacy",
    name: "legal-privacy",
    component: () => import("./views/LegalDocumentView.vue"),
    props: { kind: "privacy" },
    meta: { titleKey: "routes.legalPrivacy" },
  },
  {
    path: "/legal/terms",
    name: "legal-terms",
    component: () => import("./views/LegalDocumentView.vue"),
    props: { kind: "terms" },
    meta: { titleKey: "routes.legalTerms" },
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes,
});

const app = createApp(App);
app.use(router);
app.use(i18n);
app.mount("#app");
