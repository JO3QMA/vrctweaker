<template>
  <div class="activity-view main-scroll-region">
    <h1 class="page-title">{{ t("activity.title") }}</h1>
    <p class="retention-hint page-retention-hint">
      {{ t("activity.retentionHint", { days: logRetentionDays }) }}
    </p>

    <div
      class="activity-view-tabs"
      role="tablist"
      :aria-label="t('activity.panelSwitchLabel')"
    >
      <button
        type="button"
        class="activity-view-tab"
        role="tab"
        data-testid="activity-tab-encounters"
        :aria-selected="activityPanel === 'encounters'"
        :class="{ 'activity-view-tab--active': activityPanel === 'encounters' }"
        @click="setActivityPanel('encounters')"
      >
        {{ t("activity.tabEncounters") }}
      </button>
      <button
        type="button"
        class="activity-view-tab"
        role="tab"
        data-testid="activity-tab-playtime"
        :aria-selected="activityPanel === 'playtime'"
        :class="{ 'activity-view-tab--active': activityPanel === 'playtime' }"
        @click="setActivityPanel('playtime')"
      >
        {{ playtimeSectionTitle }}
      </button>
    </div>

    <div class="activity-view-panels">
      <el-card
        v-show="activityPanel === 'encounters'"
        class="section-card section-card--encounters activity-panel"
        shadow="never"
        role="tabpanel"
        :aria-label="t('activity.encounterSection')"
      >
        <div class="encounter-log-stack">
          <div class="filters">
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
            <el-date-picker
              v-model="encounterDateRange"
              data-testid="encounter-date-range"
              type="daterange"
              :start-placeholder="t('gallery.dateRangeStart')"
              :end-placeholder="t('gallery.dateRangeEnd')"
              format="YYYY-MM-DD"
              value-format="YYYY-MM-DD"
              :shortcuts="encounterDateShortcuts"
              clearable
              class="encounter-date-range"
              @change="onEncounterDateRangeChange"
            />
            <VtButton variant="tertiary" @click="refreshActivity(false)">{{
              t("common.refresh")
            }}</VtButton>
          </div>

          <div ref="encounterLogScrollRef" class="encounter-log-scroll">
            <div v-if="encountersLoading" class="loading">
              {{ t("common.loading") }}
            </div>
            <el-table
              v-else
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
                    v-if="encounterTotal === 0"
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
                    formatEncounterLocal(row.joinedAt)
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
                      ? formatEncounterLocal(row.leftAt)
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
                    <span class="encounter-friend-mark-slot">
                      <VtIcon
                        v-if="row.isListableFriend"
                        size="compact"
                        :decorative="false"
                        class="encounter-friend-mark"
                        data-testid="encounter-friend-mark"
                        role="img"
                        :title="t('activity.friendMark')"
                        :aria-label="t('activity.friendMark')"
                      >
                        <UserFilled />
                      </VtIcon>
                    </span>
                    <VtButton
                      v-if="row.vrcUserId"
                      variant="primary"
                      link
                      class="timeline-link"
                      @click="openUserFromEncounter(row as UserEncounterDTO)"
                    >
                      {{ row.displayName }}
                    </VtButton>
                    <span v-else class="timeline-name-muted">{{
                      row.displayName
                    }}</span>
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
          <el-pagination
            v-if="encounterTotal > ENCOUNTER_PAGE_SIZE"
            class="encounter-log-pagination"
            :current-page="encounterPage"
            :page-size="ENCOUNTER_PAGE_SIZE"
            :total="encounterTotal"
            layout="total, prev, pager, next"
            :hide-on-single-page="true"
            data-testid="encounter-log-pagination"
            @current-change="onEncounterPageChange"
          />
        </div>
      </el-card>

      <el-card
        v-show="activityPanel === 'playtime'"
        class="section-card section-card--playtime activity-panel"
        shadow="never"
        role="tabpanel"
        :aria-label="playtimeSectionTitle"
      >
        <div v-if="statsLoading" class="loading">{{ t("common.loading") }}</div>
        <div v-else-if="!statsRangeFrom" class="empty-stats">
          <p class="empty-title">{{ t("activity.noData") }}</p>
          <p class="empty-hint text-body-sm">{{ t("activity.noDataHint") }}</p>
        </div>
        <PlayTimeChart v-else :series="dailyPlayChartSeries" />
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Search, UserFilled } from "@element-plus/icons-vue";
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
  formatEncounterLogTimestamp,
} from "../utils/formatEncounteredAt";

const PLAYTIME_CHART_MAX_DAYS = 14;
const ACTIVITY_ENCOUNTERS_CHANGED_DEBOUNCE_MS = 400;
const ENCOUNTER_PAGE_SIZE = 50;

const route = useRoute();
const router = useRouter();
const { t } = useI18n();

function formatEncounterLocal(iso: string): string {
  return formatEncounterLogTimestamp(iso) ?? t("common.dash");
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

const playtimeSectionTitle = computed(() =>
  t("activity.playtimeSection", { days: playtimeChartDays.value }),
);

const encounters = ref<UserEncounterDTO[]>([]);
const encounterTotal = ref(0);
const encounterPage = ref(1);
const encounterLogScrollRef = ref<HTMLElement | null>(null);
const encounterTableHeight = ref<number | undefined>(undefined);
let encounterLogScrollResizeObserver: ResizeObserver | undefined;
const encountersLoading = ref(false);
const displayNameFilter = ref("");
const encounterDateRange = ref<[string, string] | null>(null);

const encounterDateShortcuts = computed(() => {
  const today = localDateISO(new Date());
  const last7From = localDateISO(addLocalDays(new Date(), -6));
  const last30From = localDateISO(addLocalDays(new Date(), -29));
  return [
    {
      text: t("activity.dateShortcutToday"),
      value: () => [
        new Date(today + "T12:00:00"),
        new Date(today + "T12:00:00"),
      ],
    },
    {
      text: t("activity.dateShortcutLast7Days"),
      value: () => [
        new Date(last7From + "T12:00:00"),
        new Date(today + "T12:00:00"),
      ],
    },
    {
      text: t("activity.dateShortcutLast30Days"),
      value: () => [
        new Date(last30From + "T12:00:00"),
        new Date(today + "T12:00:00"),
      ],
    },
  ];
});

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
  if (encounterTotal.value === 0) {
    return t("activity.encounterTableEmpty");
  }
  if (
    displayNameFilter.value.trim() ||
    (encounterDateRange.value && encounterDateRange.value.length === 2)
  ) {
    return t("activity.encounterTableEmptyFiltered");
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

function setActivityPanel(panel: ActivityPanel): void {
  activityPanel.value = panel;
  const nextQuery = { ...route.query };
  if (panel === "playtime") {
    nextQuery.tab = "playtime";
  } else {
    delete nextQuery.tab;
  }
  router.replace({ query: nextQuery });
}

function scrollEncounterLogToTop(): void {
  const el = encounterLogScrollRef.value;
  if (el) {
    el.scrollTop = 0;
  }
}

function syncEncounterTableHeight(): void {
  const el = encounterLogScrollRef.value;
  if (!el) {
    encounterTableHeight.value = undefined;
    return;
  }
  const next = el.clientHeight;
  encounterTableHeight.value = next > 0 ? next : undefined;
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
    void loadEncounters();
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
  encounterLogScrollResizeObserver?.disconnect();
  if (encountersChangedDebounceTimer !== null) {
    clearTimeout(encountersChangedDebounceTimer);
    encountersChangedDebounceTimer = null;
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
  display: flex;
  flex-shrink: 0;
  gap: var(--space-action-group);
  flex-wrap: wrap;
}

.activity-view-tab {
  font: inherit;
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-600);
  color: var(--color-text-secondary);
  background: var(--color-bg-muted);
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  padding: var(--space-inline-tight) var(--space-block);
  cursor: pointer;
}

.activity-view-tab:hover {
  color: var(--color-text-primary);
}

.activity-view-tab:focus-visible {
  outline: 2px solid var(--color-brand);
  outline-offset: 2px;
}

.activity-view-tab--active {
  color: var(--color-text-primary);
  background: var(--color-bg-elevated);
  border-color: var(--color-brand);
}

.activity-view-panels {
  display: flex;
  flex: 1 1 0;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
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
  align-items: center;
  justify-content: center;
}

.section-card--playtime :deep(.el-card__body) > * {
  width: 100%;
}

.section-card--playtime :deep(.el-card__body) .loading,
.section-card--playtime :deep(.el-card__body) .empty-stats {
  padding: var(--space-block);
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
  flex-wrap: wrap;
  flex-shrink: 0;
}

.encounter-display-name-filter {
  max-width: 220px;
  flex: 0 1 220px;
}

.encounter-date-range {
  max-width: 280px;
  flex: 0 1 280px;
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
  height: 0;
  min-height: 0;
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
  display: inline-flex;
  align-items: center;
  gap: var(--space-inline-tight);
  max-width: 100%;
  min-width: 0;
}

.encounter-friend-mark-slot {
  flex: 0 0 var(--icon-size-compact);
  width: var(--icon-size-compact);
  height: var(--icon-size-compact);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.encounter-friend-mark {
  color: var(--color-text-secondary);
}

.encounter-log-pagination {
  flex-shrink: 0;
  margin-top: var(--space-action-group);
  justify-content: flex-end;
}
</style>
