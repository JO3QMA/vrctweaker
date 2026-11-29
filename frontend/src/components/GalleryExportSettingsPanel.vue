<template>
  <div class="gallery-export-settings" data-testid="gallery-export-settings">
    <div class="gallery-export-preset-row">
      <span class="text-body-sm gallery-export-label">{{
        t("gallery.exportPreset")
      }}</span>
      <div
        class="toggle-group"
        role="radiogroup"
        :aria-label="t('gallery.exportPreset')"
      >
        <label
          class="toggle-option"
          :class="{ active: form.preset === 'x' }"
          data-testid="gallery-export-preset-x"
        >
          <input
            type="radio"
            name="export-preset"
            value="x"
            :checked="form.preset === 'x'"
            @change="emit('update:preset', 'x')"
          />
          <span>{{ t("gallery.exportPresetX") }}</span>
        </label>
      </div>
    </div>

    <div class="gallery-export-estimate" data-testid="gallery-export-estimate">
      <p class="text-body-sm">
        <span class="gallery-export-label">{{
          t("gallery.exportTargetSize")
        }}</span>
        <span v-if="estimating">{{ t("common.loading") }}</span>
        <span v-else-if="estimate">{{ formatBytes(estimate.byteSize) }}</span>
        <span v-else>{{ t("common.dash") }}</span>
      </p>
      <p v-if="estimate" class="text-caption gallery-export-estimate-dims">
        {{ estimate.width }}×{{ estimate.height }}
        <VtTag
          v-if="form.preset === 'x'"
          :variant="withinLimit ? 'success' : 'warning'"
          size="small"
          data-testid="gallery-export-limit-tag"
        >
          {{
            withinLimit
              ? t("gallery.exportWithinLimit")
              : t("gallery.exportOverLimit")
          }}
        </VtTag>
      </p>
    </div>

    <el-collapse class="gallery-export-details vt-collapse-panel">
      <el-collapse-item :title="t('gallery.exportDetailed')" name="detail">
        <div class="gallery-export-detail-fields">
          <label class="gallery-export-field text-body-sm">
            <span class="gallery-export-label">{{
              t("gallery.exportCropRatio")
            }}</span>
            <el-select
              :model-value="form.cropRatio"
              data-testid="gallery-export-crop-ratio"
              size="default"
              @update:model-value="
                (v: string) =>
                  emit('update:cropRatio', v as GalleryExportCropRatio)
              "
            >
              <el-option
                :label="t('gallery.exportCropOriginal')"
                value="original"
              />
              <el-option label="16:9" value="16:9" />
              <el-option label="4:3" value="4:3" />
              <el-option label="1:1" value="1:1" />
              <el-option label="9:16" value="9:16" />
              <el-option :label="t('gallery.exportCropFree')" value="free" />
            </el-select>
          </label>

          <label class="gallery-export-field text-body-sm">
            <span class="gallery-export-label">{{
              t("gallery.exportMaxLongEdge")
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

          <label class="gallery-export-field text-body-sm">
            <span class="gallery-export-label">{{
              t("gallery.exportFormat")
            }}</span>
            <el-radio-group
              :model-value="form.format"
              size="small"
              data-testid="gallery-export-format"
              @update:model-value="onFormatChange"
            >
              <el-radio-button value="jpeg">JPEG</el-radio-button>
              <el-radio-button value="png">PNG</el-radio-button>
            </el-radio-group>
          </label>

          <label
            v-if="form.format === 'jpeg' && form.preset === 'custom'"
            class="gallery-export-field text-body-sm"
          >
            <span class="gallery-export-label">{{
              t("gallery.exportQuality")
            }}</span>
            <el-slider
              :model-value="form.jpegQuality || 85"
              :min="60"
              :max="100"
              :step="1"
              data-testid="gallery-export-quality"
              @update:model-value="onQualityChange"
            />
          </label>
          <p
            v-else-if="form.format === 'jpeg'"
            class="text-caption gallery-export-quality-auto"
          >
            {{ t("gallery.exportQualityAuto") }}
          </p>

          <label class="gallery-export-field text-body-sm">
            <span class="gallery-export-label">{{
              t("gallery.exportOutputDir")
            }}</span>
            <div class="path-input-group">
              <el-input
                :model-value="form.outputDir"
                :placeholder="t('gallery.exportOutputDirDefault')"
                data-testid="gallery-export-output-dir"
                @update:model-value="(v: string) => emit('update:outputDir', v)"
              />
              <VtButton
                variant="secondary"
                data-testid="gallery-export-output-browse"
                @click="emit('browseOutputDir')"
              >
                {{ t("common.browse") }}
              </VtButton>
            </div>
          </label>
        </div>
      </el-collapse-item>
    </el-collapse>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import VtButton from "./VtButton.vue";
import VtTag from "./VtTag.vue";
import {
  LONG_EDGE_PRESETS,
  X_EXPORT_TARGET_BYTES,
  type GalleryExportCropRatio,
  type GalleryExportFormState,
  type GalleryExportPreset,
} from "../views/galleryExportTypes";
import type { ScreenshotExportResultDTO } from "../wails/app";

const props = defineProps<{
  form: GalleryExportFormState;
  estimating: boolean;
  estimate: ScreenshotExportResultDTO | null;
  exporting: boolean;
}>();

const emit = defineEmits<{
  "update:preset": [GalleryExportPreset];
  "update:cropRatio": [GalleryExportCropRatio];
  "update:maxLongEdge": [number];
  "update:format": ["jpeg" | "png"];
  "update:jpegQuality": [number];
  "update:outputDir": [string];
  browseOutputDir: [];
}>();

const { t } = useI18n();

const longEdgePresets = LONG_EDGE_PRESETS;

const withinLimit = computed(() => {
  if (!props.estimate) return false;
  return props.estimate.byteSize <= X_EXPORT_TARGET_BYTES;
});

function formatBytes(n: number): string {
  if (n < 1_000_000) {
    return `${Math.round(n / 1024)}KB`;
  }
  return `${(n / 1_000_000).toFixed(2)}MB`;
}

function longEdgeLabel(p: (typeof LONG_EDGE_PRESETS)[number]): string {
  if (p.value === 0) {
    return t("gallery.exportMaxLongEdgeOriginal");
  }
  return `${p.value}px`;
}

function onLongEdge(v: number) {
  emit("update:preset", "custom");
  emit("update:maxLongEdge", v);
}

function onFormatChange(v: string | number | boolean | undefined) {
  if (v === "jpeg" || v === "png") {
    emit("update:format", v);
  }
}

function onQualityChange(v: number | number[]) {
  const q = Array.isArray(v) ? v[0] : v;
  if (typeof q === "number") {
    emit("update:jpegQuality", q);
  }
}
</script>

<style scoped>
.gallery-export-settings {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.gallery-export-label {
  display: block;
  margin-bottom: var(--space-inline-tight);
  color: var(--color-text-secondary);
}

.gallery-export-field {
  display: block;
  margin-bottom: var(--space-form-field);
}

.gallery-export-estimate-dims {
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
  margin-top: var(--space-inline-tight);
}

.gallery-export-detail-fields {
  display: flex;
  flex-direction: column;
}

.gallery-export-preset-row {
  margin-bottom: var(--space-inline-tight);
}
</style>
