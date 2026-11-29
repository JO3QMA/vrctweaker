<template>
  <el-dialog
    v-model="dialogVisible"
    class="gallery-export-dialog"
    :title="t('gallery.exportDialogTitle')"
    width="920px"
    destroy-on-close
    :close-on-click-modal="false"
    data-testid="gallery-export-dialog"
    @closed="onClosed"
  >
    <div v-if="loadError" class="gallery-export-load-error">
      <VtAlert variant="danger" :title="loadError" />
    </div>
    <div v-else class="gallery-export-layout">
      <div
        class="gallery-export-preview-col"
        data-testid="gallery-export-preview-col"
      >
        <div
          ref="previewFocusRef"
          class="gallery-export-preview"
          tabindex="0"
          role="application"
          :aria-label="t('gallery.exportPreviewAlt')"
          data-testid="gallery-export-preview"
          @keydown="onPreviewKeydown"
        >
          <div class="gallery-export-preview-inner" :style="previewInnerStyle">
            <img
              v-if="previewSrc"
              :src="previewSrc"
              alt=""
              class="gallery-export-preview-img"
              draggable="false"
              @load="onPreviewImgLoad"
            />
            <div
              v-if="showCropOverlay"
              class="gallery-export-crop-box"
              :style="cropOverlayStyle"
              data-testid="gallery-export-crop-box"
              @pointerdown.prevent="onCropPointerDown"
            />
          </div>
        </div>
        <p v-if="timelineHint" class="gallery-export-hint text-caption">
          {{ t("gallery.exportTimelineAspectHint") }}
        </p>
        <p class="gallery-export-crop-hint text-caption">
          {{ t("gallery.exportCropHelp") }}
        </p>
      </div>

      <GalleryExportSettingsPanel
        :form="form"
        :estimating="estimating"
        :estimate="estimate"
        :exporting="exporting"
        @update:preset="setPreset"
        @update:crop-ratio="onCropRatioChange"
        @update:max-long-edge="onMaxLongEdgeChange"
        @update:format="onFormatChange"
        @update:jpeg-quality="onJpegQualityChange"
        @update:output-dir="onOutputDirChange"
        @browse-output-dir="browseOutputDir"
      />
    </div>
    <template #footer>
      <div class="dialog-actions">
        <VtButton
          variant="secondary"
          data-testid="gallery-export-cancel"
          :disabled="exporting"
          @click="dialogVisible = false"
        >
          {{ t("gallery.exportCancel") }}
        </VtButton>
        <VtButton
          variant="primary"
          data-testid="gallery-export-submit"
          :loading="exporting"
          :disabled="!!loadError || estimating"
          @click="runExport"
        >
          {{ t("gallery.exportSubmit") }}
        </VtButton>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage } from "element-plus";
import VtAlert from "./VtAlert.vue";
import VtButton from "./VtButton.vue";
import GalleryExportSettingsPanel from "./GalleryExportSettingsPanel.vue";
import {
  App,
  type ScreenshotDTO,
  type ScreenshotExportResultDTO,
} from "../wails/app";
import { showToast } from "../utils/showToast";
import {
  cropForRatio,
  cropStepForKey,
  nudgeCrop,
} from "../views/galleryExportCrop";
import {
  defaultGalleryExportForm,
  isXTimelineFriendlyAspect,
  toExportOptions,
  type GalleryExportFormState,
  type GalleryExportPreset,
} from "../views/galleryExportTypes";
import { Z_INDEX_TOAST } from "../constants/elementPlusStack";

const ESTIMATE_DEBOUNCE_MS = 320;

const props = defineProps<{
  modelValue: boolean;
  screenshot: ScreenshotDTO | null;
}>();

const emit = defineEmits<{
  "update:modelValue": [boolean];
}>();

const { t } = useI18n();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit("update:modelValue", v),
});

const sourceW = ref(0);
const sourceH = ref(0);
const previewSrc = ref("");
const previewDisplayW = ref(0);
const previewDisplayH = ref(0);
const loadError = ref<string | null>(null);
const exporting = ref(false);
const estimating = ref(false);
const estimate = ref<ScreenshotExportResultDTO | null>(null);
const form = reactive<GalleryExportFormState>(defaultGalleryExportForm(1, 1));

const previewFocusRef = ref<HTMLElement | null>(null);
let estimateTimer: ReturnType<typeof setTimeout> | null = null;
let estimateGen = 0;
let dragState: {
  startX: number;
  startY: number;
  cropX: number;
  cropY: number;
} | null = null;
let enterKeyHandler: ((e: KeyboardEvent) => void) | null = null;

const showCropOverlay = computed(
  () => form.cropRatio !== "original" && sourceW.value > 0,
);

const previewScale = computed(() => {
  if (sourceW.value <= 0 || previewDisplayW.value <= 0) return 1;
  return previewDisplayW.value / sourceW.value;
});

const cropOverlayStyle = computed(() => {
  const s = previewScale.value;
  const c = form.crop;
  return {
    left: `${c.x * s}px`,
    top: `${c.y * s}px`,
    width: `${c.width * s}px`,
    height: `${c.height * s}px`,
  };
});

const previewInnerStyle = computed(() => {
  if (previewDisplayW.value <= 0) return {};
  return {
    width: `${previewDisplayW.value}px`,
    height: `${previewDisplayH.value}px`,
  };
});

const timelineHint = computed(() => {
  const c = form.crop;
  if (!isXTimelineFriendlyAspect(c.width, c.height)) return false;
  return form.preset === "x" || form.cropRatio === "original";
});

function showExportSuccessToast(outputPath: string) {
  const label = t("gallery.exportOpenFolder");
  ElMessage.success({
    message: h("span", { class: "gallery-export-toast" }, [
      h("span", null, t("gallery.exportSuccess")),
      " ",
      h(
        "button",
        {
          type: "button",
          class: "gallery-export-toast-link",
          "data-testid": "gallery-export-toast-open-folder",
          onClick: () => {
            void App.revealExportedFile(outputPath);
          },
        },
        label,
      ),
    ]),
    zIndex: Z_INDEX_TOAST,
    duration: 8000,
    showClose: true,
  });
}

function onPreviewImgLoad(e: Event) {
  const img = e.target as HTMLImageElement;
  previewDisplayW.value = img.clientWidth;
  previewDisplayH.value = img.clientHeight;
}

async function loadDialogData() {
  loadError.value = null;
  estimate.value = null;
  const shot = props.screenshot;
  if (!shot) {
    loadError.value = t("gallery.exportFailed");
    return;
  }
  try {
    const dims = await App.getScreenshotImageDimensions(shot.id);
    sourceW.value = dims.width;
    sourceH.value = dims.height;
    Object.assign(form, defaultGalleryExportForm(dims.width, dims.height));
    previewSrc.value = await App.screenshotThumbnailDataURL(shot.id);
    scheduleEstimate();
    await Promise.resolve();
    previewFocusRef.value?.focus();
  } catch {
    loadError.value = t("gallery.exportFailed");
  }
}

function setPreset(preset: GalleryExportPreset) {
  form.preset = preset;
  if (preset === "x") {
    form.format = "jpeg";
    form.jpegQuality = 0;
    form.maxLongEdge = 0;
  }
  scheduleEstimate();
}

function markCustomPreset() {
  if (form.preset !== "custom") {
    form.preset = "custom";
  }
}

function onCropRatioChange(ratio: GalleryExportFormState["cropRatio"]) {
  markCustomPreset();
  form.cropRatio = ratio;
  form.crop = cropForRatio(sourceW.value, sourceH.value, ratio, form.crop);
  scheduleEstimate();
}

function onMaxLongEdgeChange(v: number) {
  markCustomPreset();
  form.maxLongEdge = v;
  scheduleEstimate();
}

function onFormatChange(fmt: "jpeg" | "png") {
  markCustomPreset();
  form.format = fmt;
  scheduleEstimate();
}

function onJpegQualityChange(q: number) {
  markCustomPreset();
  form.jpegQuality = q;
  scheduleEstimate();
}

function onOutputDirChange(dir: string) {
  form.outputDir = dir;
  scheduleEstimate();
}

async function browseOutputDir() {
  const shot = props.screenshot;
  if (!shot) return;
  const parent = parentDir(shot.filePath);
  const dir = await App.openDirectoryDialog(
    t("gallery.exportOutputDir"),
    form.outputDir || parent,
  );
  if (dir) {
    form.outputDir = dir;
    scheduleEstimate();
  }
}

function parentDir(p: string): string {
  if (!p) return "";
  const sep = p.includes("\\") ? "\\" : "/";
  const idx = p.lastIndexOf(sep);
  return idx >= 0 ? p.slice(0, idx) : "";
}

function scheduleEstimate() {
  if (estimateTimer) clearTimeout(estimateTimer);
  estimateTimer = setTimeout(
    () => void refreshEstimate(),
    ESTIMATE_DEBOUNCE_MS,
  );
}

async function refreshEstimate() {
  const shot = props.screenshot;
  if (!shot || loadError.value) return;
  const gen = ++estimateGen;
  estimating.value = true;
  try {
    const opts = toExportOptions(form);
    if (form.cropRatio === "original") {
      opts.crop = undefined;
    }
    const res = await App.estimateScreenshotExport(shot.id, opts);
    if (gen !== estimateGen) return;
    estimate.value = res;
  } catch {
    if (gen !== estimateGen) return;
    estimate.value = null;
  } finally {
    if (gen === estimateGen) estimating.value = false;
  }
}

async function runExport() {
  const shot = props.screenshot;
  if (!shot || exporting.value) return;
  exporting.value = true;
  try {
    const opts = toExportOptions(form);
    if (form.cropRatio === "original") {
      opts.crop = undefined;
    }
    const res = await App.exportScreenshotForSharing(shot.id, opts);
    dialogVisible.value = false;
    const outPath = res.outputPath ?? "";
    if (outPath) {
      showExportSuccessToast(outPath);
    } else {
      showToast.success(t("gallery.exportSuccess"));
    }
  } catch {
    showToast.error(t("gallery.exportFailed"));
  } finally {
    exporting.value = false;
  }
}

function onPreviewKeydown(e: KeyboardEvent) {
  if (form.cropRatio === "original") return;
  if (
    e.key !== "ArrowLeft" &&
    e.key !== "ArrowRight" &&
    e.key !== "ArrowUp" &&
    e.key !== "ArrowDown"
  ) {
    return;
  }
  e.preventDefault();
  const step = cropStepForKey(e.shiftKey);
  let dx = 0;
  let dy = 0;
  if (e.key === "ArrowLeft") dx = -step;
  if (e.key === "ArrowRight") dx = step;
  if (e.key === "ArrowUp") dy = -step;
  if (e.key === "ArrowDown") dy = step;
  form.crop = nudgeCrop(form.crop, dx, dy, sourceW.value, sourceH.value);
  scheduleEstimate();
}

function onCropPointerDown(e: PointerEvent) {
  if (form.cropRatio === "original") return;
  const target = e.currentTarget as HTMLElement;
  target.setPointerCapture(e.pointerId);
  dragState = {
    startX: e.clientX,
    startY: e.clientY,
    cropX: form.crop.x,
    cropY: form.crop.y,
  };
  const onMove = (ev: PointerEvent) => {
    if (!dragState) return;
    const s = previewScale.value || 1;
    const dx = Math.round((ev.clientX - dragState.startX) / s);
    const dy = Math.round((ev.clientY - dragState.startY) / s);
    form.crop = nudgeCrop(
      { ...form.crop, x: dragState.cropX + dx, y: dragState.cropY + dy },
      0,
      0,
      sourceW.value,
      sourceH.value,
    );
    scheduleEstimate();
  };
  const onUp = () => {
    dragState = null;
    window.removeEventListener("pointermove", onMove);
    window.removeEventListener("pointerup", onUp);
    window.removeEventListener("pointercancel", onUp);
  };
  window.addEventListener("pointermove", onMove);
  window.addEventListener("pointerup", onUp);
  window.addEventListener("pointercancel", onUp);
}

function onClosed() {
  if (estimateTimer) clearTimeout(estimateTimer);
  estimateTimer = null;
  estimateGen++;
}

function attachEnterKeyHandler() {
  detachEnterKeyHandler();
  enterKeyHandler = (e: KeyboardEvent) => {
    if (!dialogVisible.value || e.key !== "Enter" || e.defaultPrevented) return;
    const tag = (e.target as HTMLElement | null)?.tagName?.toLowerCase();
    if (tag === "input" || tag === "textarea") return;
    e.preventDefault();
    void runExport();
  };
  document.addEventListener("keydown", enterKeyHandler);
}

function detachEnterKeyHandler() {
  if (enterKeyHandler) {
    document.removeEventListener("keydown", enterKeyHandler);
    enterKeyHandler = null;
  }
}

watch(
  () => [props.modelValue, props.screenshot?.id] as const,
  ([open]) => {
    if (open) {
      void loadDialogData();
      attachEnterKeyHandler();
    } else {
      detachEnterKeyHandler();
    }
  },
);

onBeforeUnmount(() => {
  detachEnterKeyHandler();
  if (estimateTimer) clearTimeout(estimateTimer);
});
</script>

<style scoped>
.gallery-export-layout {
  display: grid;
  grid-template-columns: 1fr min(320px, 38%);
  gap: var(--space-section);
  align-items: start;
}

@media (max-width: 768px) {
  .gallery-export-layout {
    grid-template-columns: 1fr;
  }
}

.gallery-export-preview {
  outline: none;
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  background: var(--color-bg-muted);
  padding: var(--space-block);
  max-height: min(60vh, 520px);
  overflow: auto;
}

.gallery-export-preview:focus-visible {
  box-shadow: 0 0 0 2px var(--color-brand);
}

.gallery-export-preview-inner {
  position: relative;
  margin: 0 auto;
}

.gallery-export-preview-img {
  display: block;
  width: 100%;
  height: auto;
  max-height: min(56vh, 480px);
  object-fit: contain;
}

.gallery-export-crop-box {
  position: absolute;
  box-sizing: border-box;
  border: 2px solid var(--color-brand);
  box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.45);
  cursor: move;
}

.gallery-export-hint,
.gallery-export-crop-hint {
  margin-top: var(--space-inline-tight);
  color: var(--color-text-secondary);
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-action-group);
}
</style>

<style>
.gallery-export-toast-link {
  background: none;
  border: none;
  color: var(--color-link);
  cursor: pointer;
  font: inherit;
  padding: 0;
  text-decoration: underline;
}

.gallery-export-toast-link:hover {
  color: var(--color-link-hover);
}
</style>
