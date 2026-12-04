<template>
  <div
    class="directory-disk-usage-panel"
    :data-testid="`disk-usage-panel-${kind}`"
  >
    <div v-if="!loading" class="disk-usage-toolbar">
      <el-text
        v-if="resolvedPathDisplay"
        class="text-body-sm disk-usage-path"
        tag="p"
        :data-testid="`disk-usage-resolved-path-${kind}`"
      >
        {{ resolvedPathLabel }}
      </el-text>
      <el-tooltip
        :content="t('config.diskUsage.refreshTooltip')"
        placement="top"
        effect="light"
        popper-class="disk-usage-refresh-tooltip"
      >
        <span
          class="disk-usage-refresh-tooltip-anchor"
          :data-testid="`disk-usage-refresh-tooltip-${kind}`"
        >
          <VtButton
            variant="tertiary"
            size="small"
            class="disk-usage-refresh-btn"
            :loading="refreshing"
            :aria-label="t('config.diskUsage.refreshAria')"
            :data-testid="`disk-usage-refresh-${kind}`"
            @click="refresh"
          >
            <VtIcon size="compact"><Refresh /></VtIcon>
          </VtButton>
        </span>
      </el-tooltip>
    </div>

    <div
      v-if="loading"
      class="disk-usage-loading"
      data-testid="disk-usage-loading"
    >
      <el-skeleton animated :rows="kind === 'cache' ? 2 : 1" />
    </div>

    <template v-else>
      <VtAlert
        v-if="errorText"
        variant="danger"
        :title="errorText"
        class="disk-usage-alert"
        :data-testid="`disk-usage-error-${kind}`"
      />

      <template v-if="data">
        <div
          v-if="
            canShowDirectoryStats && kind === 'cache' && cacheLimitTotal > 0
          "
          class="disk-usage-bar-block"
          data-testid="disk-usage-cache-limit"
        >
          <div class="disk-usage-bar-head">
            <span class="text-body-sm disk-usage-bar-title">{{
              t("config.diskUsage.cacheLimitTitle")
            }}</span>
            <span
              class="text-body-sm disk-usage-pct"
              :data-testid="`cache-limit-pct-${kind}`"
              >{{ formatPercentLabel(cacheLimitPct) }}</span
            >
          </div>
          <el-progress
            :percentage="cacheLimitPct"
            :stroke-width="8"
            :text-inside="false"
            :status="cacheLimitStatus"
            :color="cacheLimitColor"
            class="disk-usage-progress"
          />
          <p class="text-body-sm disk-usage-caption">
            {{
              t("config.diskUsage.cacheLimitCaption", {
                used: formatGbAmount(data.directoryBytes),
                limit: formatGbAmount(cacheLimitTotal),
              })
            }}
          </p>
        </div>

        <div
          v-else-if="canShowDirectoryStats && kind === 'picture'"
          class="disk-usage-picture-size text-body-sm"
          data-testid="disk-usage-picture-size"
        >
          {{
            t("config.diskUsage.directoryInUse", {
              size: formatGbAmount(data.directoryBytes),
            })
          }}
        </div>

        <div
          v-if="canShowDriveStats"
          class="disk-usage-bar-block"
          data-testid="disk-usage-drive"
        >
          <div class="disk-usage-bar-head">
            <span class="text-body-sm disk-usage-bar-title">{{
              t("config.diskUsage.driveTitle")
            }}</span>
            <span
              class="text-body-sm disk-usage-pct"
              :data-testid="`drive-pct-${kind}`"
              >{{ formatPercentLabel(drivePct) }}</span
            >
          </div>
          <el-progress
            :percentage="drivePct"
            :stroke-width="8"
            :text-inside="false"
            :status="driveStatus"
            :color="driveColor"
            class="disk-usage-progress"
          />
          <p class="text-body-sm disk-usage-caption">
            {{
              t("config.diskUsage.driveFreeTotal", {
                free: formatGbAmount(data.volumeFreeBytes),
                total: formatGbAmount(data.volumeTotalBytes),
              })
            }}
          </p>
        </div>
      </template>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { Refresh } from "@element-plus/icons-vue";
import VtButton from "./VtButton.vue";
import VtAlert from "./VtAlert.vue";
import VtIcon from "./VtIcon.vue";
import { App, type DirectoryDiskUsageDTO } from "../wails/app";
import {
  formatDiskUsageError,
  formatDiskUsageThrownError,
} from "../utils/diskUsageErrors";
import { formatGbAmount } from "../utils/diskUsageFormat";
import {
  driveUsedBytes,
  elProgressStatus,
  formatPercentLabel,
  progressBarColor,
  toneForCacheLimitPercent,
  toneForDrivePercent,
  usagePercent,
} from "../utils/diskUsageProgress";

const props = defineProps<{
  kind: "cache" | "picture";
}>();

const { t } = useI18n();

const loading = ref(true);
const refreshing = ref(false);
const errorText = ref("");
const data = ref<DirectoryDiskUsageDTO | null>(null);

const resolvedPathDisplay = computed(() =>
  Boolean(data.value?.resolvedPath?.trim()),
);

const resolvedPathLabel = computed(() =>
  t("config.diskUsage.resolvedPath", {
    path: data.value?.resolvedPath ?? "",
  }),
);

const cacheLimitTotal = computed(() => data.value?.limitBytes ?? 0);

const cacheLimitPct = computed(() => {
  if (!data.value?.limitBytes) return 0;
  return usagePercent(data.value.directoryBytes, data.value.limitBytes);
});

const cacheLimitTone = computed(() =>
  toneForCacheLimitPercent(cacheLimitPct.value),
);

const cacheLimitStatus = computed(() => elProgressStatus(cacheLimitTone.value));
const cacheLimitColor = computed(() => progressBarColor(cacheLimitTone.value));

const driveUsed = computed(() => {
  if (!data.value) return 0;
  return driveUsedBytes(
    data.value.volumeTotalBytes,
    data.value.volumeFreeBytes,
  );
});

const drivePct = computed(() => {
  if (!data.value) return 0;
  return usagePercent(driveUsed.value, data.value.volumeTotalBytes);
});

const driveTone = computed(() => toneForDrivePercent(drivePct.value));
const driveStatus = computed(() => elProgressStatus(driveTone.value));
const driveColor = computed(() => progressBarColor(driveTone.value));

const canShowDirectoryStats = computed(() => {
  if (!data.value) return false;
  if (!data.value.error) return true;
  return data.value.directoryBytes > 0;
});

const canShowDriveStats = computed(
  () => (data.value?.volumeTotalBytes ?? 0) > 0,
);

let loadGeneration = 0;

async function load(isRefresh: boolean) {
  const generation = ++loadGeneration;
  if (isRefresh) {
    refreshing.value = true;
  } else {
    loading.value = true;
    data.value = null;
    errorText.value = "";
  }
  try {
    const dto = await App.getVRChatConfigDiskUsage(props.kind);
    if (generation !== loadGeneration) return;
    data.value = dto;
    if (dto.error) {
      errorText.value = formatDiskUsageError(
        dto.error,
        props.kind,
        dto.resolvedPath ?? "",
        t,
      );
    } else {
      errorText.value = "";
    }
  } catch (err) {
    if (generation !== loadGeneration) return;
    data.value = null;
    errorText.value = formatDiskUsageThrownError(err, props.kind, t);
  } finally {
    if (generation === loadGeneration) {
      loading.value = false;
      refreshing.value = false;
    }
  }
}

function refresh() {
  if (loading.value || refreshing.value) return;
  void load(true);
}

onMounted(() => {
  void load(false);
});

watch(
  () => props.kind,
  () => {
    void load(false);
  },
);
</script>

<style scoped>
.directory-disk-usage-panel {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
  margin-top: var(--space-form-field);
  margin-bottom: var(--space-block);
}

.disk-usage-toolbar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-action-group);
}

.disk-usage-path {
  color: var(--color-text-secondary);
  margin: 0;
  flex: 1;
  min-width: 0;
  word-break: break-all;
}

.disk-usage-refresh-tooltip-anchor {
  flex-shrink: 0;
  display: inline-flex;
}

.disk-usage-refresh-btn {
  min-width: 28px;
  min-height: 28px;
  padding: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.disk-usage-bar-block {
  display: flex;
  flex-direction: column;
  gap: var(--space-inline-tight);
}

.disk-usage-bar-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--space-action-group);
}

.disk-usage-bar-title {
  color: var(--color-text-secondary);
  margin: 0;
}

.disk-usage-pct {
  color: var(--color-text-primary);
  font-weight: var(--font-weight-600);
  margin: 0;
}

.disk-usage-caption {
  color: var(--color-text-secondary);
  margin: 0;
}

.disk-usage-picture-size {
  color: var(--color-text-primary);
  margin: 0;
}

.disk-usage-progress :deep(.el-progress-bar__outer) {
  background-color: var(--color-bg-muted);
}

.disk-usage-progress :deep(.el-progress__text) {
  display: none;
}

.disk-usage-alert {
  margin: 0;
}
</style>

<!-- EP `effect=dark` uses --el-text-color-primary as tooltip fill (light on html.dark). -->
<style>
.disk-usage-refresh-tooltip.el-popper.is-light {
  --el-popper-bg-color-light: #2b3a4f;
  background-color: #2b3a4f;
  color: #e5eaf0;
  border-color: var(--color-border);
}

.disk-usage-refresh-tooltip.el-popper.is-light > .el-popper__arrow::before {
  background: #2b3a4f;
  border-color: var(--color-border);
}
</style>
