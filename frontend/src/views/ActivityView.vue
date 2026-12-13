<template>
  <div class="activity-view main-scroll-region">
    <h1 class="page-title">{{ t("activity.title") }}</h1>
    <p class="retention-hint page-retention-hint">
      {{ t("activity.retentionHint", { days: logRetentionDays }) }}
    </p>

    <el-tabs
      v-model="activityPanel"
      class="activity-view-tabs"
      :aria-label="t('activity.panelSwitchLabel')"
      @tab-change="onActivityTabChange"
    >
      <el-tab-pane name="encounters">
        <template #label>
          <span data-testid="activity-tab-encounters">{{
            t("activity.tabEncounters")
          }}</span>
        </template>
        <el-card
          class="section-card section-card--encounters activity-panel"
          shadow="never"
          role="tabpanel"
          :aria-label="t('activity.encounterSection')"
        >
          <div class="encounter-log-stack">
            <div class="filters">
              <div class="filters-primary">
                <el-input
                  v-model="displayNameFilter"
                  data-testid="encounter-display-name-filter"
                  :placeholder="t('activity.searchDisplayName')"
                  clearable
                  class="encounter-display-name-filter"
                >
                  <template #prefix>
                    <VtIcon size="default"><Search /></VtIcon>
                  </template>
                </el-input>
                <div
                  class="encounter-date-range-wrap"
                  data-testid="encounter-date-range"
                >
                  <el-date-picker
                    v-model="encounterDateRange"
                    type="daterange"
                    :start-placeholder="t('gallery.dateRangeStart')"
                    :end-placeholder="t('gallery.dateRangeEnd')"
                    format="YYYY/MM/DD"
                    value-format="YYYY-MM-DD"
                    :range-separator="t('activity.dateRangeSeparator')"
                    :shortcuts="encounterDateShortcuts"
                    clearable
                    class="encounter-date-range"
                    @change="onEncounterDateRangeChange"
                  />
                </div>
              </div>
              <el-tooltip
                :content="t('activity.refreshTooltip')"
                placement="top"
                effect="light"
                popper-class="activity-refresh-tooltip"
              >
                <span class="activity-refresh-tooltip-anchor">
                  <VtButton
                    variant="tertiary"
                    size="small"
                    class="activity-refresh-btn"
                    data-testid="activity-refresh"
                    :loading="activityRefreshLoading"
                    :aria-label="t('activity.refreshAria')"
                    @click="refreshActivity(false)"
                  >
                    <VtIcon size="default"><Refresh /></VtIcon>
                  </VtButton>
                </span>
              </el-tooltip>
            </div>

            <div ref="encounterLogScrollRef" class="encounter-log-scroll">
              <div v-if="encountersLoading" class="loading">
                {{ t("common.loading") }}
              </div>
              <el-table
                v-else
                ref="encounterTableRef"
                class="encounter-log-table"
                :data="encounters"
                :height="encounterTableHeight"
                style="width: 100%"
                size="small"
                :border="false"
                stripe
                :aria-label="t('activity.encounterSection')"
                :empty-text="encounterTableEmptyText"
              >
                <template #empty>
                  <div class="empty">
                    <p class="empty-title">{{ encounterTableEmptyText }}</p>
                    <p
                      v-if="encounterTotal === 0 && !encounterHasActiveFilters"
                      class="empty-hint text-body-sm"
                    >
                      {{ t("activity.noEncountersHint") }}
                    </p>
                  </div>
                </template>
                <el-table-column
                  :label="t('activity.colJoin')"
                  :width="ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH"
                >
                  <template #default="{ row }">
                    <span class="timeline-time">{{
                      formatEncounterJoinLocal(row.joinedAt)
                    }}</span>
                  </template>
                </el-table-column>
                <el-table-column
                  :label="t('activity.colLeave')"
                  :width="ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH"
                >
                  <template #default="{ row }">
                    <span class="timeline-time">{{
                      row.leftAt
                        ? formatEncounterLeaveLocal(row.joinedAt, row.leftAt)
                        : t("common.stillPresent")
                    }}</span>
                  </template>
                </el-table-column>
                <el-table-column
                  :label="t('activity.colDisplayName')"
                  min-width="96"
                >
                  <template #default="{ row }">
                    <div class="encounter-name-cell">
                      <span class="encounter-name-label">
                        <VtButton
                          v-if="row.vrcUserId"
                          variant="primary"
                          link
                          class="timeline-link"
                          @click="
                            openUserFromEncounter(row as UserEncounterDTO)
                          "
                        >
                          {{ row.displayName }}
                        </VtButton>
                        <span v-else class="timeline-name-muted">{{
                          row.displayName
                        }}</span>
                        <el-tooltip
                          v-if="row.isListableFriend"
                          :content="t('activity.friendMark')"
                          placement="top"
                          effect="light"
                          popper-class="activity-refresh-tooltip"
                        >
                          <span class="encounter-friend-mark-tooltip-anchor">
                            <VtIcon
                              size="compact"
                              :decorative="false"
                              class="encounter-friend-mark"
                              data-testid="encounter-friend-mark"
                              role="img"
                              :aria-label="t('activity.friendMark')"
                            >
                              <UserFilled />
                            </VtIcon>
                          </span>
                        </el-tooltip>
                      </span>
                    </div>
                  </template>
                </el-table-column>
                <el-table-column
                  :label="t('activity.colWorldName')"
                  min-width="96"
                >
                  <template #default="{ row }">
                    <VtButton
                      v-if="row.worldId"
                      variant="primary"
                      link
                      class="timeline-link"
                      :title="row.worldId"
                      @click="openWorldHistory(row.worldId)"
                    >
                      {{ row.worldDisplayName || row.worldId }}
                    </VtButton>
                    <span v-else>{{ t("common.dash") }}</span>
                  </template>
                </el-table-column>
              </el-table>
            </div>
            <div
              class="encounter-log-footer encounter-log-pagination"
              data-testid="encounter-log-footer"
            >
              <span
                class="encounter-log-pagination-total"
                data-testid="encounter-log-pagination-total"
                >{{
                  t("activity.paginationTotal", { count: encounterTotal })
                }}</span
              >
              <el-pagination
                v-if="encounterTotal > encounterPageSize"
                data-testid="encounter-log-pager"
                :current-page="encounterPage"
                :page-size="encounterPageSize"
                :total="encounterTotal"
                layout="prev, pager, next"
                @current-change="onEncounterPageChange"
              />
            </div>
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane name="playtime">
        <template #label>
          <span data-testid="activity-tab-playtime">{{
            t("activity.tabPlaytime")
          }}</span>
        </template>
        <el-card
          class="section-card section-card--playtime activity-panel"
          shadow="never"
          role="tabpanel"
          :aria-label="t('activity.tabPlaytime')"
        >
          <h2 class="playtime-panel-title">
            {{ playtimePanelTitle }}
          </h2>
          <div class="playtime-panel-body">
            <div v-if="statsLoading" class="loading">
              {{ t("common.loading") }}
            </div>
            <div v-else-if="!statsRangeFrom" class="empty-stats">
              <p class="empty-title">{{ t("activity.noData") }}</p>
              <p class="empty-hint text-body-sm">
                {{ t("activity.noDataHint") }}
              </p>
            </div>
            <div
              v-else-if="!playtimeHasRecordedSeconds"
              class="empty-stats"
              data-testid="activity-playtime-empty"
            >
              <p class="empty-title">
                {{ playtimeEmptyRecentText }}
              </p>
            </div>
            <PlayTimeChart v-else :series="dailyPlayChartSeries" />
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { Refresh, Search, UserFilled } from "@element-plus/icons-vue";
import type { TableInstance } from "element-plus";
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import VtButton from "../components/VtButton.vue";
import VtIcon from "../components/VtIcon.vue";
import {
  App,
  type ActivityStatsDTO,
  type UserEncounterDTO,
} from "../wails/app";
import { getRuntime } from "../wails/runtime";
import PlayTimeChart, {
  type PlayTimeDayPoint,
} from "../components/PlayTimeChart.vue";
import { openEncounterHistoryWindow } from "../utils/openEncounterHistoryWindow";
import { navigateToUserProfile } from "../utils/userProfileNavigation";
import {
  addLocalDays,
  eachLocalDateISO,
  localDateISO,
} from "../utils/localDate";
import {
  ACTIVITY_ENCOUNTER_LOG_TIME_COL_WIDTH,
  formatActivityEncounterJoinDisplay,
  formatActivityEncounterLeaveDisplay,
} from "../utils/formatEncounteredAt";

const PLAYTIME_CHART_MAX_DAYS = 14;
const ACTIVITY_ENCOUNTERS_CHANGED_DEBOUNCE_MS = 400;
const ENCOUNTER_FILTER_DEBOUNCE_MS = 300;
/** el-table :height 用。flex 計測が 0 になる瞬間の下限（ResizeObserver フォールバック） */
const ENCOUNTER_LOG_SCROLL_MIN_HEIGHT_PX = 300;
const ENCOUNTER_TABLE_HEIGHT_MAX_RETRIES = 30;

const route = useRoute();
const router = useRouter();
const { t } = useI18n();

function formatEncounterJoinLocal(iso: string): string {
  return formatActivityEncounterJoinDisplay(iso) ?? t("common.dash");
}

function formatEncounterLeaveLocal(joinedIso: string, leftIso: string): string {
  return (
    formatActivityEncounterLeaveDisplay(joinedIso, leftIso) ?? t("common.dash")
  );
}

type ActivityPanel = "encounters" | "playtime";

const activityPanel = ref<ActivityPanel>("encounters");
const logRetentionDays = ref(30);

const playtimeChartDays = computed(() =>
  Math.min(
    PLAYTIME_CHART_MAX_DAYS,
    Math.max(1, logRetentionDays.value || PLAYTIME_CHART_MAX_DAYS),
  ),
);

const playtimePanelTitle = computed(() =>
  t("activity.playtimePanelTitle", { days: playtimeChartDays.value }),
);

const playtimeEmptyRecentText = computed(() =>
  t("activity.playtimeEmptyRecent", { days: playtimeChartDays.value }),
);

const activityRefreshLoading = computed(
  () => encountersLoading.value || statsLoading.value,
);

const playtimeHasRecordedSeconds = computed(() =>
  dailyPlayChartSeries.value.some((d) => d.seconds > 0),
);

const encounters = ref<UserEncounterDTO[]>([]);
const encounterTotal = ref(0);
const encounterPage = ref(1);
const encounterPageSize = ref(50);
const encounterLogScrollRef = ref<HTMLElement | null>(null);
const encounterTableRef = ref<TableInstance>();
const encounterTableHeight = ref<number | undefined>(undefined);
let encounterLogScrollResizeObserver: ResizeObserver | undefined;
let encounterTableHeightRetryHandle: number | undefined;
let encounterTableHeightRetryCount = 0;
let displayNameFilterDebounceTimer: ReturnType<typeof setTimeout> | null = null;
const encountersLoading = ref(false);
const displayNameFilter = ref("");
const encounterDateRange = ref<[string, string] | null>(null);

const encounterDateShortcuts = computed(() => {
  const rangeEndingToday = (daysBack: number): [Date, Date] => {
    const now = new Date();
    return [
      new Date(localDateISO(addLocalDays(now, -daysBack)) + "T12:00:00"),
      new Date(localDateISO(now) + "T12:00:00"),
    ];
  };
  return [
    {
      text: t("activity.dateShortcutToday"),
      value: () => rangeEndingToday(0),
    },
    {
      text: t("activity.dateShortcutLast7Days"),
      value: () => rangeEndingToday(6),
    },
    {
      text: t("activity.dateShortcutLast30Days"),
      value: () => rangeEndingToday(29),
    },
  ];
});

const encounterHasActiveFilters = computed(
  () =>
    Boolean(displayNameFilter.value.trim()) ||
    Boolean(encounterDateRange.value && encounterDateRange.value.length === 2),
);

const stats = ref<ActivityStatsDTO>({ dailyPlaySeconds: [], topWorlds: [] });
const statsLoading = ref(false);
const statsRangeFrom = ref("");
const statsRangeTo = ref("");

const dailyPlayChartSeries = computed((): PlayTimeDayPoint[] => {
  const from = statsRangeFrom.value;
  const to = statsRangeTo.value;
  if (!from || !to) return [];
  const byDate = new Map(
    stats.value.dailyPlaySeconds.map((d) => [d.date, d.seconds]),
  );
  const out: PlayTimeDayPoint[] = [];
  for (const iso of eachLocalDateISO(from, to)) {
    out.push({
      date: iso,
      label: formatDateShort(iso),
      seconds: byDate.get(iso) ?? 0,
    });
  }
  return out;
});

const encounterTableEmptyText = computed(() => {
  if (encounterHasActiveFilters.value) {
    return t("activity.encounterTableEmptyFiltered");
  }
  if (encounterTotal.value === 0) {
    return t("activity.encounterTableEmpty");
  }
  return t("activity.encounterTableEmpty");
});

function parseEncounterPageQuery(raw: unknown): number {
  const s = Array.isArray(raw) ? raw[0] : raw;
  const n = Number(s);
  return Number.isFinite(n) && n >= 2 ? Math.floor(n) : 1;
}

function syncEncounterPageQuery(page: number): void {
  const nextQuery = { ...route.query };
  if (page <= 1) {
    delete nextQuery.page;
  } else {
    nextQuery.page = String(page);
  }
  router.replace({ query: nextQuery });
}

function parseEncounterDateRangeQuery(
  fromRaw: unknown,
  toRaw: unknown,
): [string, string] | null {
  const from = Array.isArray(fromRaw) ? fromRaw[0] : fromRaw;
  const to = Array.isArray(toRaw) ? toRaw[0] : toRaw;
  const dateRe = /^\d{4}-\d{2}-\d{2}$/;
  if (
    typeof from === "string" &&
    typeof to === "string" &&
    dateRe.test(from) &&
    dateRe.test(to)
  ) {
    if (from > to) {
      return [to, from];
    }
    return [from, to];
  }
  return null;
}

function encounterDateRangeISOs(): { from: string; to: string } {
  const range = encounterDateRange.value;
  if (!range || range.length !== 2) {
    return { from: "", to: "" };
  }
  return { from: range[0] ?? "", to: range[1] ?? "" };
}

function onEncounterDateRangeChange(): void {
  encounterPage.value = 1;
  const nextQuery = { ...route.query };
  delete nextQuery.page;
  const range = encounterDateRange.value;
  if (!range) {
    delete nextQuery.from;
    delete nextQuery.to;
  } else {
    nextQuery.from = range[0];
    nextQuery.to = range[1];
  }
  router.replace({ query: nextQuery });
  void loadEncounters();
}

function parseActivityPanelQuery(raw: unknown): ActivityPanel {
  const s = Array.isArray(raw) ? raw[0] : raw;
  return s === "playtime" ? "playtime" : "encounters";
}

function onActivityTabChange(name: string | number): void {
  const panel: ActivityPanel = name === "playtime" ? "playtime" : "encounters";
  const nextQuery = { ...route.query };
  if (panel === "playtime") {
    nextQuery.tab = "playtime";
  } else {
    delete nextQuery.tab;
  }
  router.replace({ query: nextQuery });
  if (panel === "encounters") {
    void nextTick().then(() => observeEncounterLogScroll());
  }
}

function scrollEncounterLogToTop(): void {
  encounterTableRef.value?.setScrollTop(0);
}

function scheduleEncounterTableHeightRetry(): void {
  if (encounterTableHeightRetryHandle !== undefined) return;
  encounterTableHeightRetryHandle = requestAnimationFrame(() => {
    encounterTableHeightRetryHandle = undefined;
    void nextTick().then(() => syncEncounterTableHeight());
  });
}

function syncEncounterTableHeight(): void {
  if (activityPanel.value !== "encounters") {
    return;
  }
  const el = encounterLogScrollRef.value;
  if (!el) {
    encounterTableHeight.value = undefined;
    return;
  }
  const measured = el.clientHeight;
  if (measured === 0) {
    encounterTableHeight.value = undefined;
    encounterTableHeightRetryCount = 0;
    return;
  }
  if (measured < ENCOUNTER_LOG_SCROLL_MIN_HEIGHT_PX) {
    encounterTableHeight.value = ENCOUNTER_LOG_SCROLL_MIN_HEIGHT_PX;
    if (encounterTableHeightRetryCount < ENCOUNTER_TABLE_HEIGHT_MAX_RETRIES) {
      encounterTableHeightRetryCount++;
      scheduleEncounterTableHeightRetry();
    }
    return;
  }
  encounterTableHeightRetryCount = 0;
  encounterTableHeight.value = measured;
}

function observeEncounterLogScroll(): void {
  encounterLogScrollResizeObserver?.disconnect();
  const el = encounterLogScrollRef.value;
  if (!el || typeof ResizeObserver === "undefined") {
    syncEncounterTableHeight();
    return;
  }
  encounterLogScrollResizeObserver = new ResizeObserver(() => {
    syncEncounterTableHeight();
  });
  encounterLogScrollResizeObserver.observe(el);
  syncEncounterTableHeight();
}

function onEncounterPageChange(page: number): void {
  encounterPage.value = page;
  syncEncounterPageQuery(page);
  scrollEncounterLogToTop();
  void loadEncounters();
}

function formatDateShort(dateStr: string): string {
  try {
    const d = new Date(dateStr + "T12:00:00Z");
    const m = d.getMonth() + 1;
    const day = d.getDate();
    return `${m}/${day}`;
  } catch {
    return dateStr;
  }
}

async function openUserFromEncounter(row: UserEncounterDTO): Promise<void> {
  const vrcUserId = row.vrcUserId;
  if (!vrcUserId) return;
  await navigateToUserProfile(router, vrcUserId, row.displayName ?? "");
}

function openWorldHistory(worldId: string): void {
  openEncounterHistoryWindow(router, "world", worldId);
}

let encountersChangedDebounceTimer: ReturnType<typeof setTimeout> | null = null;
let unsubscribeEncountersChanged: (() => void) | undefined;

function scheduleActivityRefresh(): void {
  if (encountersChangedDebounceTimer !== null) {
    clearTimeout(encountersChangedDebounceTimer);
  }
  encountersChangedDebounceTimer = setTimeout(() => {
    encountersChangedDebounceTimer = null;
    // バックグラウンド更新: loading を立てずにデータだけ差し替えることで、
    // 遭遇ログのスクロール位置を保持する（#27）。
    void refreshActivity(true);
  }, ACTIVITY_ENCOUNTERS_CHANGED_DEBOUNCE_MS);
}

let encountersLoadGeneration = 0;
let encountersForegroundGeneration = 0;
let statsLoadGeneration = 0;
let statsForegroundGeneration = 0;

async function loadEncounters(background = false): Promise<void> {
  const gen = ++encountersLoadGeneration;
  if (!background) {
    encountersLoading.value = true;
    encountersForegroundGeneration = gen;
  }
  try {
    const { from, to } = encounterDateRangeISOs();
    const page = await App.encountersPage(
      encounterPage.value,
      displayNameFilter.value,
      from,
      to,
    );
    if (gen !== encountersLoadGeneration) return;
    encounters.value = page.items;
    encounterTotal.value = page.total;
    if (page.pageSize > 0) {
      encounterPageSize.value = page.pageSize;
    }
    const size = encounterPageSize.value;
    const maxPage = Math.max(1, Math.ceil(page.total / size));
    if (page.total > 0 && encounterPage.value > maxPage) {
      encounterPage.value = maxPage;
      syncEncounterPageQuery(maxPage);
      await loadEncounters(background);
      return;
    }
    if (page.total === 0 && encounterPage.value > 1) {
      encounterPage.value = 1;
      syncEncounterPageQuery(1);
    }
  } finally {
    if (!background && gen === encountersForegroundGeneration) {
      encountersLoading.value = false;
    }
    if (!background) {
      await nextTick();
      observeEncounterLogScroll();
    }
  }
}

async function loadStats(background = false): Promise<void> {
  const gen = ++statsLoadGeneration;
  if (!background) {
    statsLoading.value = true;
    statsForegroundGeneration = gen;
  }
  try {
    const days = playtimeChartDays.value;
    const to = new Date();
    const from = addLocalDays(to, -(days - 1));
    const fromStr = localDateISO(from);
    const toStr = localDateISO(to);
    statsRangeFrom.value = fromStr;
    statsRangeTo.value = toStr;
    const next = await App.getActivityStats(fromStr, toStr);
    if (gen !== statsLoadGeneration) return;
    stats.value = next;
  } finally {
    if (!background && gen === statsForegroundGeneration) {
      statsLoading.value = false;
    }
  }
}

async function refreshActivity(background = false): Promise<void> {
  await Promise.all([loadEncounters(background), loadStats(background)]);
}

watch(
  () => displayNameFilter.value,
  () => {
    if (encounterPage.value !== 1) {
      encounterPage.value = 1;
      syncEncounterPageQuery(1);
    }
    if (displayNameFilterDebounceTimer !== null) {
      clearTimeout(displayNameFilterDebounceTimer);
    }
    displayNameFilterDebounceTimer = setTimeout(() => {
      displayNameFilterDebounceTimer = null;
      void loadEncounters();
    }, ENCOUNTER_FILTER_DEBOUNCE_MS);
  },
);

onMounted(() => {
  encounterPage.value = parseEncounterPageQuery(route.query.page);
  encounterDateRange.value = parseEncounterDateRangeQuery(
    route.query.from,
    route.query.to,
  );
  activityPanel.value = parseActivityPanelQuery(route.query.tab);
  const rt = getRuntime();
  const off = rt?.EventsOn?.("activity:encounters-changed", () => {
    scheduleActivityRefresh();
  });
  if (typeof off === "function") {
    unsubscribeEncountersChanged = off;
  }
  void loadEncounters();
  void loadStats();
  void nextTick().then(() => observeEncounterLogScroll());
  void App.getLogRetentionDays().then((days) => {
    logRetentionDays.value = days;
  });
});

watch(
  () => activityPanel.value,
  (panel) => {
    if (panel === "encounters") {
      void nextTick().then(() => observeEncounterLogScroll());
    }
  },
);

onUnmounted(() => {
  if (encounterTableHeightRetryHandle !== undefined) {
    cancelAnimationFrame(encounterTableHeightRetryHandle);
    encounterTableHeightRetryHandle = undefined;
  }
  encounterLogScrollResizeObserver?.disconnect();
  if (encountersChangedDebounceTimer !== null) {
    clearTimeout(encountersChangedDebounceTimer);
    encountersChangedDebounceTimer = null;
  }
  if (displayNameFilterDebounceTimer !== null) {
    clearTimeout(displayNameFilterDebounceTimer);
    displayNameFilterDebounceTimer = null;
  }
  unsubscribeEncountersChanged?.();
});
</script>

<style scoped>
/* メイン領域（router-outlet-host）の残り高さを使い、遭遇ログはカード内でスクロール */
.activity-view {
  display: flex;
  flex-direction: column;
  gap: var(--space-section);
  min-width: 0;
  width: 100%;
  min-height: 0;
  flex: 1 1 0;
  overflow: hidden;
}

.activity-view > .page-title {
  flex-shrink: 0;
}

.section-card {
  width: 100%;
  min-width: 0;
  margin-bottom: 0;
}

.activity-view-tabs {
  flex: 1 1 0;
  min-height: 0;
  min-width: 0;
  width: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.activity-view-tabs :deep(.el-tabs__header) {
  flex-shrink: 0;
  margin: 0 0 var(--space-action-group);
}

.activity-view-tabs :deep(.el-tabs__nav-wrap::after) {
  background-color: var(--color-border);
}

.activity-view-tabs :deep(.el-tabs__item) {
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-600);
  color: var(--color-text-secondary);
}

.activity-view-tabs :deep(.el-tabs__item:hover) {
  color: var(--color-text-primary);
}

.activity-view-tabs :deep(.el-tabs__item.is-active) {
  color: var(--color-text-primary);
}

.activity-view-tabs :deep(.el-tabs__active-bar) {
  background-color: var(--color-brand);
}

.activity-view-tabs :deep(.el-tabs__content) {
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.activity-view-tabs :deep(.el-tab-pane) {
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  width: 100%;
  box-sizing: border-box;
}

.activity-view-tabs :deep(.el-tab-pane) > .activity-panel {
  flex: 1 1 0;
  min-height: 0;
  width: 100%;
}

.activity-panel {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.activity-panel :deep(.el-card__body) {
  display: flex;
  flex-direction: column;
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  width: 100%;
  box-sizing: border-box;
}

.section-card--playtime :deep(.el-card__body) {
  align-items: stretch;
  justify-content: flex-start;
}

.playtime-panel-title {
  margin: 0 0 var(--space-block);
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-600);
  color: var(--color-text-primary);
  flex-shrink: 0;
  width: 100%;
}

.playtime-panel-body {
  flex: 1 1 0;
  min-height: 240px;
  display: flex;
  flex-direction: column;
  width: 100%;
  overflow: hidden;
}

.section-card--playtime :deep(.el-card__body) > * {
  width: 100%;
}

.section-card--playtime :deep(.el-card__body) .loading {
  padding: var(--space-block);
}

.playtime-panel-body > .empty-stats {
  flex: 1 1 0;
  min-height: 240px;
  margin: 0;
  padding: var(--space-block);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  box-sizing: border-box;
}

.encounter-log-stack {
  display: flex;
  flex-direction: column;
  flex: 1 1 0;
  min-height: 0;
  overflow: hidden;
  width: 100%;
}

.filters {
  display: flex;
  gap: var(--space-action-group);
  align-items: center;
  margin-bottom: var(--space-action-group);
  flex-shrink: 0;
  width: 100%;
}

.filters-primary {
  display: flex;
  flex: 0 1 auto;
  gap: var(--space-action-group);
  align-items: center;
  flex-wrap: wrap;
  min-width: 0;
}

.encounter-display-name-filter {
  max-width: 220px;
  flex: 0 1 220px;
}

.encounter-date-range-wrap {
  flex: 0 0 260px;
  width: 260px;
  max-width: 260px;
  min-width: 260px;
}

.encounter-date-range-wrap :deep(.el-date-editor) {
  --el-date-editor-daterange-width: 260px;
  --el-date-editor-width: 260px;
  width: 260px;
  max-width: 260px;
  min-width: 260px;
  box-sizing: border-box;
}

.encounter-date-range-wrap :deep(.el-range-editor.el-input__wrapper) {
  display: inline-flex;
  align-items: center;
  padding-inline: 8px;
  gap: 0;
}

.encounter-date-range-wrap :deep(.el-range__icon) {
  float: none;
  flex: 0 0 auto;
  margin-inline-end: 8px;
}

.encounter-date-range-wrap :deep(.el-range-input) {
  flex: 1 1 0;
  width: auto;
  min-width: 0;
  max-width: none;
  text-align: start;
  padding-inline: 4px;
}

.encounter-date-range-wrap :deep(.el-range-separator) {
  flex: 0 0 auto;
  padding-inline: 8px;
}

.activity-refresh-tooltip-anchor {
  flex-shrink: 0;
  margin-left: auto;
  display: inline-flex;
}

.activity-refresh-btn {
  min-width: 28px;
  min-height: 28px;
  width: 28px;
  height: 28px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-secondary);
  border-radius: var(--radius);
}

.activity-refresh-btn:hover {
  color: var(--color-text-primary);
  background-color: var(--color-bg-muted);
}

.encounter-log-table :deep(td.el-table__cell) {
  vertical-align: middle;
}

.encounter-log-table :deep(.cell) {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  min-height: 32px;
}

.encounter-log-table :deep(.timeline-link.el-button) {
  padding: 0;
  margin: 0;
  height: auto;
  min-height: 0;
  justify-content: flex-start;
}

.encounter-log-table :deep(.timeline-link.el-button > span) {
  justify-content: flex-start;
  margin: 0;
  padding: 0;
}

.encounter-name-cell :deep(.timeline-link.el-button) {
  margin-inline-start: 0;
}

.retention-hint {
  margin: 0 0 var(--space-block);
  font-size: var(--font-size-12);
  color: var(--color-text-secondary);
  flex-shrink: 0;
}

.page-retention-hint {
  margin-top: calc(-1 * var(--space-form-field));
}

/* セクションカードの残り高さに合わせてスクロール（親チェーンに flex + min-height:0 あり） */
.encounter-log-scroll {
  flex: 1 1 0;
  min-height: 300px;
  overflow: hidden;
  width: 100%;
  box-sizing: border-box;
}

.loading,
.empty,
.empty-stats {
  padding: var(--space-page);
  text-align: center;
  color: var(--color-text-secondary);
}

.empty-title {
  margin: 0;
}

.empty-hint {
  margin: var(--space-action-group) 0 0;
  color: var(--color-text-muted);
}

.timeline-time {
  font-size: var(--font-size-12);
  color: var(--color-text-secondary);
  white-space: nowrap;
}

.timeline-link {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
  min-width: 0;
}

.timeline-name-muted {
  color: var(--color-text-secondary);
}

.encounter-name-cell {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  width: 100%;
  max-width: 100%;
  min-width: 0;
}

.encounter-name-label {
  display: inline-flex;
  align-items: center;
  justify-content: flex-start;
  max-width: 100%;
  min-width: 0;
}

.encounter-name-label .timeline-link,
.encounter-name-label .timeline-name-muted {
  flex: 0 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100%;
}

.encounter-friend-mark-tooltip-anchor {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  margin-inline-start: var(--space-inline-tight);
}

.encounter-friend-mark {
  flex-shrink: 0;
  color: var(--color-text-secondary);
}

.encounter-log-footer {
  flex-shrink: 0;
  margin-top: var(--space-action-group);
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--space-action-group);
  width: 100%;
  box-sizing: border-box;
}

.encounter-log-pagination-total {
  font-size: var(--font-size-13);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
</style>

<style>
.activity-refresh-tooltip.el-popper.is-light {
  --el-popper-bg-color-light: #2b3a4f;
  background-color: #2b3a4f;
  color: #e5eaf0;
  border-color: var(--color-border);
}

.activity-refresh-tooltip.el-popper.is-light > .el-popper__arrow::before {
  background: #2b3a4f;
  border-color: var(--color-border);
}
</style>
