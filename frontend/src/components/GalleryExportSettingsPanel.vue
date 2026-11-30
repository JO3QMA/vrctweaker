<template>
  <div class="gallery-export-settings" data-testid="gallery-export-settings">
    <div class="gallery-export-field">
      <span class="gallery-export-field-label">{{
        t("gallery.exportPreset")
      }}</span>
      <div
        class="gallery-export-chips"
        role="radiogroup"
        :aria-label="t('gallery.exportPreset')"
      >
        <button
          v-for="p in presetOptions"
          :key="p.id"
          type="button"
          class="gallery-export-chip"
          :class="{ 'gallery-export-chip--selected': form.preset === p.id }"
          role="radio"
          :aria-checked="form.preset === p.id"
          :data-testid="`gallery-export-preset-${p.id}`"
          @click="emit('update:preset', p.id)"
        >
          {{ p.label }}
        </button>
      </div>
    </div>

    <div class="gallery-export-field">
      <span class="gallery-export-field-label">{{
        t("gallery.exportCropRatio")
      }}</span>
      <div
        class="gallery-export-ratio-grid"
        role="radiogroup"
        :aria-label="t('gallery.exportCropRatio')"
      >
        <button
          v-for="item in ratioOptions"
          :key="item.value"
          type="button"
          class="gallery-export-ratio-seg"
          :class="{
            'gallery-export-ratio-seg--selected': form.cropRatio === item.value,
          }"
          role="radio"
          :aria-checked="form.cropRatio === item.value"
          :data-testid="`gallery-export-ratio-${item.value}`"
          @click="emit('update:cropRatio', item.value)"
        >
          <span>{{ item.label }}</span>
          <span
            v-if="ratioShowsTimelineCheck(item.value, sourceW, sourceH)"
            class="gallery-export-ok-mark"
            aria-hidden="true"
            >✓</span
          >
        </button>
      </div>
      <p class="gallery-export-hint-line text-caption">
        {{ t("gallery.exportTimelineHint") }}
      </p>
      <p
        v-if="form.cropRatio === '9:16'"
        class="gallery-export-warn-line text-caption"
        data-testid="gallery-export-ratio916-warn"
      >
        {{ t("gallery.exportRatio916Warn") }}
      </p>
    </div>

    <div class="gallery-export-row-2">
      <label class="gallery-export-field">
        <span class="gallery-export-field-label">{{
          t("gallery.exportLongEdgeSize")
        }}</span>
        <el-select
          :model-value="form.maxLongEdge"
          data-testid="gallery-export-long-edge"
          size="default"
          @update:model-value="onLongEdge"
        >
          <el-option
            v-for="p in longEdgePresets"
            :key="p.key"
            :label="longEdgeLabel(p)"
            :value="p.value"
          />
        </el-select>
      </label>
      <label class="gallery-export-field">
        <span class="gallery-export-field-label">{{
          t("gallery.exportFormat")
        }}</span>
        <el-select
          :model-value="form.format"
          data-testid="gallery-export-format"
          size="default"
          @update:model-value="onFormatChange"
        >
          <el-option label="JPEG" value="jpeg" />
          <el-option label="PNG" value="png" />
        </el-select>
      </label>
    </div>

    <div v-if="form.format === 'jpeg'" class="gallery-export-field">
      <span class="gallery-export-field-label">{{
        t("gallery.exportQualityLabel")
      }}</span>
      <div
        class="gallery-export-readout text-body-sm"
        :class="{ 'gallery-export-readout--dim': estimating && qualityValue }"
        data-testid="gallery-export-quality-readout"
      >
        {{
          t("gallery.exportQualityAutoValue", {
            quality: qualityValue ?? "—",
          })
        }}
      </div>
    </div>

    <div
      class="gallery-export-field gallery-export-result-field"
      :class="{ 'gallery-export-result-field--x': form.preset === 'x' }"
    >
      <div class="gallery-export-field-label-row">
        <span class="gallery-export-field-label">{{
          t("gallery.exportResult")
        }}</span>
        <span
          v-if="estimating"
          class="gallery-export-calculating-badge text-caption"
          data-testid="gallery-export-estimating-badge"
        >
          {{ t("gallery.exportCalculating") }}
        </span>
      </div>
      <div class="gallery-export-over-banner-slot">
        <VtAlert
          v-if="showOverBanner"
          variant="warning"
          class="gallery-export-over-banner"
          data-testid="gallery-export-over-banner"
          :title="overBannerTitle"
        />
      </div>
      <div
        class="gallery-export-result"
        :class="{ 'gallery-export-result--estimating': estimating }"
        data-testid="gallery-export-estimate"
      >
        <p
          class="gallery-export-result-px text-body-sm"
          data-testid="gallery-export-result-dims"
        >
          {{ sourceW }}×{{ sourceH }} → {{ resultWidth }}×{{ resultHeight }}
        </p>
        <p
          v-if="estimate"
          class="gallery-export-result-size text-body-sm"
          :class="{
            'gallery-export-result-size--ok': withinLimit,
            'gallery-export-result-size--warn': !withinLimit,
          }"
          data-testid="gallery-export-limit-tag"
        >
          {{
            withinLimit
              ? t("gallery.exportSizeWithin", {
                  size: formatApproxMegabytes(estimate.byteSize),
                })
              : t("gallery.exportSizeOver", {
                  size: formatApproxMegabytes(estimate.byteSize),
                })
          }}
        </p>
        <p
          v-else
          class="gallery-export-result-size text-body-sm gallery-export-result-size--placeholder"
          aria-hidden="true"
        >
          &nbsp;
        </p>
      </div>
    </div>

    <p class="gallery-export-note text-caption">
      {{ t("gallery.exportNoOverwrite") }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import VtAlert from "./VtAlert.vue";
import {
  LONG_EDGE_PRESETS,
  type GalleryExportCropRatio,
  type GalleryExportFormState,
  type GalleryExportPreset,
} from "../views/galleryExportTypes";
import {
  formatApproxMegabytes,
  ratioShowsTimelineCheck,
} from "../views/galleryExportAspect";
import {
  autoReductionBannerI18nKey,
  autoReductionBannerKind,
  autoReductionBannerParams,
} from "../views/galleryExportBanner";
import {
  exportNeedsAutoReduction,
  exportWithinXLimit,
} from "../views/galleryExportEstimate";
import { projectedExportDimensions } from "../views/galleryExportCropResize";
import type { ScreenshotExportResultDTO } from "../wails/app";

const props = defineProps<{
  form: GalleryExportFormState;
  sourceW: number;
  sourceH: number;
  estimating: boolean;
  estimate: ScreenshotExportResultDTO | null;
}>();

const emit = defineEmits<{
  "update:preset": [GalleryExportPreset];
  "update:cropRatio": [GalleryExportCropRatio];
  "update:maxLongEdge": [number];
  "update:format": ["jpeg" | "png"];
}>();

const { t } = useI18n();

const longEdgePresets = LONG_EDGE_PRESETS;

const presetOptions = computed(() => [
  { id: "x" as const, label: t("gallery.exportPresetX") },
  { id: "original" as const, label: t("gallery.exportPresetOriginal") },
  { id: "custom" as const, label: t("gallery.exportPresetCustom") },
]);

const ratioOptions = computed(() => [
  { value: "original" as const, label: t("gallery.exportCropOriginal") },
  { value: "free" as const, label: t("gallery.exportCropFree") },
  { value: "16:9" as const, label: "16:9" },
  { value: "4:3" as const, label: "4:3" },
  { value: "1:1" as const, label: "1:1" },
  { value: "9:16" as const, label: "9:16" },
]);

const withinLimit = computed(() => exportWithinXLimit(props.estimate));

const showOverBanner = computed(
  () =>
    props.form.preset === "x" &&
    props.estimate != null &&
    exportNeedsAutoReduction(props.estimate) &&
    !props.estimating,
);

const overBannerTitle = computed(() => {
  const est = props.estimate;
  if (!est) return t("gallery.exportOverBanner");
  const kind = autoReductionBannerKind(est);
  const key = autoReductionBannerI18nKey(kind);
  const params = autoReductionBannerParams(est);
  return params ? t(key, params) : t(key);
});

const projected = computed(() =>
  projectedExportDimensions(
    props.form.crop,
    props.form.maxLongEdge,
    props.form.cropRatio,
    props.sourceW,
    props.sourceH,
  ),
);

const resultWidth = computed(() => {
  if (props.estimating && props.estimate) return props.estimate.width;
  return projected.value.width;
});

const resultHeight = computed(() => {
  if (props.estimating && props.estimate) return props.estimate.height;
  return projected.value.height;
});

const qualityValue = computed(() => {
  if (props.form.preset === "x" && props.estimate?.jpegQuality) {
    return props.estimate.jpegQuality;
  }
  if (props.form.jpegQuality > 0) {
    return props.form.jpegQuality;
  }
  return null;
});

function longEdgeLabel(p: (typeof LONG_EDGE_PRESETS)[number]): string {
  if (p.value === 0) {
    return t("gallery.exportMaxLongEdgeOriginal");
  }
  return String(p.value);
}

function onLongEdge(v: number) {
  emit("update:preset", "custom");
  emit("update:maxLongEdge", v);
}

function onFormatChange(v: string) {
  if (v === "jpeg" || v === "png") {
    emit("update:preset", "custom");
    emit("update:format", v);
  }
}
</script>

<style scoped>
.gallery-export-settings {
  display: flex;
  flex-direction: column;
  gap: var(--space-block);
  padding: var(--space-section);
  overflow: auto;
  min-height: 0;
}

.gallery-export-field-label-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: var(--space-inline-tight);
}

.gallery-export-field-label-row .gallery-export-field-label {
  margin-bottom: 0;
}

.gallery-export-calculating-badge {
  color: var(--color-text-secondary);
}

.gallery-export-over-banner-slot {
  min-height: 0;
}

.gallery-export-result-field--x .gallery-export-over-banner-slot {
  min-height: 52px;
}

.gallery-export-result {
  min-height: 2.75rem;
}

.gallery-export-result--estimating .gallery-export-result-px,
.gallery-export-result--estimating .gallery-export-result-size {
  opacity: 0.5;
}

.gallery-export-result-size--placeholder {
  visibility: hidden;
}

.gallery-export-readout--dim {
  opacity: 0.5;
}

.gallery-export-field-label {
  display: block;
  margin-bottom: var(--space-inline-tight);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-600);
  color: var(--color-text-secondary);
}

.gallery-export-chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-action-group);
}

.gallery-export-chip {
  height: 28px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid var(--color-border);
  background: var(--color-bg-muted);
  color: var(--color-text-primary);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-500);
  cursor: pointer;
}

.gallery-export-chip--selected {
  background: var(--color-brand);
  border-color: var(--color-brand);
  color: var(--color-text-primary);
  font-weight: var(--font-weight-600);
}

.gallery-export-ratio-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  overflow: hidden;
}

.gallery-export-ratio-seg {
  min-width: 0;
  height: 30px;
  padding: 0 6px;
  border: none;
  border-right: 1px solid var(--color-border);
  border-bottom: 1px solid var(--color-border);
  background: var(--color-bg-muted);
  color: var(--color-text-primary);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-500);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 3px;
  cursor: pointer;
}

.gallery-export-ratio-seg:nth-child(3n) {
  border-right: none;
}

.gallery-export-ratio-seg:nth-child(n + 4) {
  border-bottom: none;
}

.gallery-export-ratio-seg--selected {
  background: var(--color-brand);
  font-weight: var(--font-weight-600);
}

.gallery-export-ok-mark {
  color: var(--color-success);
  font-size: 11px;
  font-weight: var(--font-weight-600);
}

.gallery-export-ratio-seg--selected .gallery-export-ok-mark {
  color: inherit;
}

.gallery-export-hint-line {
  margin: var(--space-inline-tight) 0 0;
  color: var(--color-text-secondary);
}

.gallery-export-warn-line {
  margin: var(--space-inline-tight) 0 0;
  color: var(--color-warning);
}

.gallery-export-row-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--space-form-field);
}

.gallery-export-readout {
  border: 1px solid var(--color-border);
  background: var(--color-bg-muted);
  border-radius: var(--radius);
  padding: 6px 10px;
  color: var(--color-text-primary);
}

.gallery-export-over-banner {
  margin-bottom: var(--space-action-group);
}

.gallery-export-result {
  border: 1px solid var(--color-border);
  background: var(--color-bg-muted);
  border-radius: var(--radius);
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.gallery-export-result-px,
.gallery-export-result-size {
  margin: 0;
  line-height: var(--line-height-tight);
}

.gallery-export-result-size--ok {
  color: var(--color-success);
  font-weight: var(--font-weight-600);
}

.gallery-export-result-size--warn {
  color: var(--color-warning);
  font-weight: var(--font-weight-600);
}

.gallery-export-note {
  margin: 0;
  color: var(--color-text-secondary);
}

@media (max-width: 768px) {
  .gallery-export-ratio-grid {
    grid-template-columns: repeat(6, minmax(0, 1fr));
  }

  .gallery-export-ratio-seg {
    border-bottom: none;
  }

  .gallery-export-ratio-seg:nth-child(3n) {
    border-right: 1px solid var(--color-border);
  }

  .gallery-export-ratio-seg:last-child {
    border-right: none;
  }
}
</style>
