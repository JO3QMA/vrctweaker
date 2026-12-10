<template>
  <div
    class="world-detail-view main-scroll-region"
    data-testid="world-detail-view"
  >
    <div class="world-detail-top">
      <VtButton
        variant="tertiary"
        class="world-detail-back"
        data-testid="world-detail-back"
        @click="goBack"
      >
        {{ t("worldDetail.back") }}
      </VtButton>
      <h1 class="page-title">{{ t("worldDetail.title") }}</h1>
    </div>

    <div v-if="loading" class="msg">{{ t("worldDetail.loading") }}</div>

    <VtAlert
      v-else-if="loadError"
      variant="warning"
      :title="loadError"
      data-testid="world-detail-load-error"
    />

    <template v-else-if="detail">
      <VtAlert
        v-if="metadataAlertKey"
        variant="warning"
        class="world-detail-metadata-alert"
        data-testid="world-detail-metadata-alert"
      >
        <span>{{ t(`worldDetail.metadata.${metadataAlertKey}`) }}</span>
        <button
          v-if="metadataShowsRetry"
          type="button"
          class="world-metadata-retry"
          data-testid="world-detail-metadata-retry"
          @click="reload"
        >
          {{ t("worldDetail.metadataRetry") }}
        </button>
      </VtAlert>

      <el-card class="section-card world-detail-hero" shadow="never">
        <div class="world-hero-inner">
          <img
            v-if="showThumbnail"
            class="world-thumbnail"
            data-testid="world-detail-thumbnail"
            :src="detail.thumbnailUrl"
            alt=""
            width="160"
            height="90"
            @error="onThumbnailError"
          />
          <div
            v-else
            class="world-thumbnail world-thumbnail--placeholder"
            data-testid="world-detail-thumbnail-placeholder"
            aria-hidden="true"
          >
            <VtIcon size="large" class="world-thumbnail-icon">
              <Picture />
            </VtIcon>
          </div>
          <div class="world-hero-text">
            <h2 class="text-h2 world-display-name">{{ detail.displayName }}</h2>
            <p class="text-body-sm world-id-line">{{ detail.worldId }}</p>
            <div
              v-if="displayTags.length"
              class="world-tags"
              data-testid="world-detail-tags"
            >
              <VtTag
                v-for="chip in displayTags"
                :key="chip.id"
                variant="info"
                size="small"
                class="world-tag-chip"
                data-testid="world-detail-tag-chip"
                :data-tag-id="chip.id"
              >
                {{ chip.label }}
              </VtTag>
            </div>
            <p
              v-if="detail.lastVisitedAt"
              class="text-body-sm world-last-visited"
            >
              {{
                t("worldDetail.lastVisited", {
                  when: formatVisitStart(detail.lastVisitedAt),
                })
              }}
            </p>
          </div>
        </div>
        <p
          v-if="detail.description"
          class="world-description text-body multiline"
          data-testid="world-detail-description"
        >
          {{ detail.description }}
        </p>
        <p v-else class="text-body-sm world-description-empty">
          {{ t("worldDetail.noDescription") }}
        </p>
      </el-card>

      <CollapsibleSectionCard
        :title="t('worldDetail.visitSection')"
        class="section-card--visits"
      >
        <div class="visit-toolbar">
          <VtButton
            variant="secondary"
            data-testid="world-detail-encounters"
            @click="openEncounters"
          >
            {{ t("worldDetail.openEncounters") }}
          </VtButton>
          <el-tooltip
            :content="t('worldDetail.refreshTooltip')"
            placement="top"
            effect="light"
            popper-class="visit-refresh-tooltip"
          >
            <span
              class="visit-refresh-tooltip-anchor"
              data-testid="world-detail-refresh-tooltip"
            >
              <VtButton
                variant="tertiary"
                size="small"
                class="visit-refresh-btn"
                :loading="loading"
                :aria-label="t('worldDetail.refreshAria')"
                data-testid="world-detail-refresh"
                @click="reload"
              >
                <VtIcon size="default"><Refresh /></VtIcon>
              </VtButton>
            </span>
          </el-tooltip>
        </div>
        <div
          ref="visitScroll"
          class="visit-table-scroll"
          data-testid="world-detail-visit-scroll"
        >
          <el-table
            :data="detail.visits"
            style="width: 100%"
            size="small"
            :border="false"
            stripe
            :aria-label="t('worldDetail.visitSection')"
          >
            <template #empty>
              <div class="empty">
                <p class="empty-title">{{ visitEmptyText }}</p>
              </div>
            </template>
            <el-table-column
              :label="t('worldDetail.colStarted')"
              :width="WORLD_VISIT_TABLE_START_COL_WIDTH"
            >
              <template #default="{ row }">
                <span class="timeline-time">{{
                  formatVisitStart(row.startedAt)
                }}</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('worldDetail.colEnded')"
              :width="WORLD_VISIT_TABLE_END_COL_WIDTH"
            >
              <template #default="{ row }">
                <span class="timeline-time">{{
                  row.endedAt
                    ? formatVisitEnd(row.endedAt, row.startedAt)
                    : t("common.stillPresent")
                }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="t('worldDetail.colDuration')" width="96">
              <template #default="{ row }">
                {{ formatDuration(row.durationSec) }}
              </template>
            </el-table-column>
            <el-table-column
              :label="t('worldDetail.colInstance')"
              :min-width="WORLD_VISIT_TABLE_INSTANCE_MIN_WIDTH"
            >
              <template #default="{ row }">
                <SafeExternalUrlLink
                  v-if="instanceCell(row.instanceId)"
                  :url="instanceCell(row.instanceId)!.href"
                  :label="instanceCell(row.instanceId)!.text"
                  :test-id="`world-visit-instance-${row.playSessionId}`"
                />
                <span v-else>{{ row.instanceId || t("common.dash") }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </CollapsibleSectionCard>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import CollapsibleSectionCard from "../components/CollapsibleSectionCard.vue";
import SafeExternalUrlLink from "../components/SafeExternalUrlLink.vue";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import VtTag from "../components/VtTag.vue";
import VtIcon from "../components/VtIcon.vue";
import { Picture, Refresh } from "@element-plus/icons-vue";
import { App, type WorldDetailDTO } from "../wails/app";
import { buildWorldTagChips } from "../utils/worldTags";
import { navigateBackWithFallback } from "../utils/navigateBackWithFallback";
import { openEncounterHistoryWindow } from "../utils/openEncounterHistoryWindow";
import {
  formatWorldVisitDateTime,
  formatWorldVisitEndDateTime,
  WORLD_VISIT_TABLE_END_COL_WIDTH,
  WORLD_VISIT_TABLE_INSTANCE_MIN_WIDTH,
  WORLD_VISIT_TABLE_START_COL_WIDTH,
} from "../utils/formatWorldVisitTableTime";
import {
  formatVrcInstanceCell,
  type VrcInstanceCell,
} from "../utils/vrcInstanceDisplay";

const route = useRoute();
const router = useRouter();
const { t, locale } = useI18n();

let loadGeneration = 0;

const loading = ref(true);
const loadError = ref<string | null>(null);
const detail = ref<WorldDetailDTO | null>(null);
const thumbnailFailed = ref(false);

const worldId = computed(() => {
  const raw = route.params.worldId;
  if (typeof raw === "string") return raw.trim();
  if (Array.isArray(raw) && typeof raw[0] === "string") {
    return raw[0].trim();
  }
  return "";
});

const metadataAlertKey = computed(() => {
  const status = detail.value?.metadataStatus ?? "";
  if (
    status === "not_authenticated" ||
    status === "session_expired" ||
    status === "unavailable"
  ) {
    return status;
  }
  return "";
});

const metadataShowsRetry = computed(
  () => metadataAlertKey.value === "unavailable",
);

const visitEmptyText = computed(() => t("worldDetail.visitsEmpty"));

const displayTags = computed(() =>
  buildWorldTagChips(detail.value?.tags ?? [], t),
);

const showThumbnail = computed(
  () => Boolean(detail.value?.thumbnailUrl?.trim()) && !thumbnailFailed.value,
);

function formatVisitStart(iso: string): string {
  return formatWorldVisitDateTime(iso) ?? t("common.dash");
}

function formatVisitEnd(endIso: string, startIso: string): string {
  return formatWorldVisitEndDateTime(endIso, startIso) ?? t("common.dash");
}

function formatDuration(sec?: number | null): string {
  if (sec == null || Number.isNaN(sec) || sec < 0) {
    return t("common.dash");
  }
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  if (h > 0) {
    return t("worldDetail.durationHoursMinutes", {
      hours: String(h),
      minutes: String(m),
    });
  }
  return t("worldDetail.durationMinutes", { minutes: String(m) });
}

const instanceCellCache = new Map<string, VrcInstanceCell | null>();
let instanceCellCacheLocale = locale.value;

function clearInstanceCellCache(): void {
  instanceCellCache.clear();
  instanceCellCacheLocale = locale.value;
}

function instanceCell(instanceId: string): VrcInstanceCell | null {
  const key = instanceId.trim();
  if (!key) return null;
  if (instanceCellCacheLocale !== locale.value) {
    clearInstanceCellCache();
  }
  const cacheKey = `${locale.value}:${key}`;
  if (!instanceCellCache.has(cacheKey)) {
    instanceCellCache.set(cacheKey, formatVrcInstanceCell(key, t));
  }
  return instanceCellCache.get(cacheKey) ?? null;
}

watch(locale, () => {
  clearInstanceCellCache();
});

function onThumbnailError(): void {
  thumbnailFailed.value = true;
}

function goBack(): void {
  navigateBackWithFallback(router, { name: "activity" });
}

async function load(): Promise<void> {
  const generation = ++loadGeneration;
  clearInstanceCellCache();
  thumbnailFailed.value = false;
  loading.value = true;
  loadError.value = null;
  detail.value = null;
  const id = worldId.value;
  if (!id) {
    loadError.value = t("worldDetail.idMissing");
    loading.value = false;
    return;
  }
  try {
    const row = await App.getWorldDetail(id);
    if (generation !== loadGeneration || id !== worldId.value) {
      return;
    }
    if (!row?.worldId) {
      loadError.value = t("worldDetail.loadFailed");
      return;
    }
    detail.value = {
      ...row,
      tags: row.tags ?? [],
      visits: row.visits ?? [],
    };
  } catch {
    if (generation !== loadGeneration || id !== worldId.value) {
      return;
    }
    loadError.value = t("worldDetail.loadFailed");
  } finally {
    if (generation === loadGeneration) {
      loading.value = false;
    }
  }
}

function reload(): void {
  void load();
}

function openEncounters(): void {
  const id = worldId.value;
  if (!id) return;
  openEncounterHistoryWindow(router, "world", id);
}

watch(worldId, () => {
  void load();
});

void load();
</script>

<style scoped>
.world-detail-view {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
  gap: var(--space-form-field);
}

.world-detail-top {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--space-inline-tight);
}

.world-detail-back {
  padding-left: 0;
}

.msg {
  padding: var(--space-block);
  color: var(--color-text-secondary);
}

.world-detail-hero {
  flex-shrink: 0;
}

.world-hero-inner {
  display: flex;
  gap: var(--space-block);
  align-items: flex-start;
}

.world-thumbnail {
  width: 160px;
  height: 90px;
  object-fit: cover;
  border-radius: var(--space-inline-tight);
  flex-shrink: 0;
  background: var(--color-bg-muted);
}

.world-thumbnail--placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--color-border);
}

.world-thumbnail-icon {
  color: var(--color-text-secondary);
}

.world-tags :deep(.world-tag-chip.el-tag) {
  flex: 0 0 auto;
  width: auto;
  max-width: 100%;
  height: auto;
  min-height: 24px;
  padding: 2px 10px;
  font-size: var(--font-size-12);
  line-height: var(--line-height-normal);
  --el-tag-bg-color: var(--color-bg-muted);
  --el-tag-border-color: var(--color-border);
  --el-tag-text-color: var(--color-text-primary);
}

.world-hero-text {
  min-width: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: var(--space-inline-tight);
}

.world-display-name {
  margin: 0;
  word-break: break-word;
}

.world-id-line {
  margin: 0;
  word-break: break-all;
  color: color-mix(
    in srgb,
    var(--color-text-primary) 32%,
    var(--color-text-secondary)
  );
}

.world-detail-metadata-alert :deep(.el-alert__content) {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.25em;
}

.world-metadata-retry {
  margin: 0;
  padding: 0;
  border: none;
  background: none;
  font: inherit;
  color: var(--color-brand);
  text-decoration: underline;
  cursor: pointer;
}

.world-metadata-retry:hover {
  text-decoration: none;
}

.visit-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-action-group);
  margin-bottom: var(--space-form-field);
}

.visit-refresh-tooltip-anchor {
  flex-shrink: 0;
  display: inline-flex;
}

.visit-refresh-btn {
  min-width: 28px;
  min-height: 28px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: color-mix(
    in srgb,
    var(--color-text-primary) 30%,
    var(--color-text-secondary)
  );
}

.visit-refresh-btn:hover:not(:disabled) {
  background: var(--color-bg-muted);
  color: color-mix(
    in srgb,
    var(--color-text-primary) 42%,
    var(--color-text-secondary)
  );
}

.visit-refresh-btn:focus-visible {
  outline: 2px solid var(--color-brand);
  outline-offset: 2px;
}

.world-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-inline-tight);
}

.world-last-visited {
  margin: 0;
  color: var(--color-text-secondary);
}

.world-description {
  margin: var(--space-block) 0 0;
  white-space: pre-wrap;
}

.world-description-empty {
  margin: var(--space-block) 0 0;
  color: var(--color-text-secondary);
}

.visit-table-scroll {
  overflow: auto;
  min-height: 0;
  max-height: min(50vh, 480px);
}

.empty-title {
  margin: 0;
  color: var(--color-text-secondary);
}

.timeline-time {
  font-variant-numeric: tabular-nums;
}
</style>
