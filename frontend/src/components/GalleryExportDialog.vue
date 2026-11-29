<template>
  <el-dialog
    v-model="dialogVisible"
    class="gallery-export-dialog"
    :title="t('gallery.exportDialogTitle')"
    width="min(1080px, 96vw)"
    destroy-on-close
    :close-on-click-modal="false"
    data-testid="gallery-export-dialog"
    @closed="onClosed"
  >
    <div v-if="loadError" class="gallery-export-load-error">
      <VtAlert variant="danger" :title="loadError" />
    </div>
    <div v-else class="gallery-export-body">
      <div
        class="gallery-export-preview-pane"
        data-testid="gallery-export-preview-col"
      >
        <div class="gallery-export-preview-stage">
          <div
            ref="previewFocusRef"
            class="gallery-export-preview-frame"
            :style="previewFrameStyle"
            tabindex="0"
            role="application"
            :aria-label="t('gallery.exportPreviewAlt')"
            data-testid="gallery-export-preview"
            @keydown="onPreviewKeydown"
          >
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
              class="gallery-export-crop-mask"
              aria-hidden="true"
            />
            <div
              v-if="showCropOverlay"
              class="gallery-export-crop-box"
              :style="cropOverlayStyle"
              data-testid="gallery-export-crop-box"
              @pointerdown.prevent="onCropPointerDown"
            >
              <div class="gallery-export-crop-handles" aria-hidden="true">
                <span /><span /><span /><span />
              </div>
              <span
                v-if="estimate"
                class="gallery-export-crop-dim"
                data-testid="gallery-export-crop-dim"
              >
                {{ estimate.width }}×{{ estimate.height }}
              </span>
            </div>
          </div>
        </div>
        <p class="gallery-export-preview-hint text-caption">
          {{ t("gallery.exportPreviewMoveHint") }}
        </p>
      </div>

      <GalleryExportSettingsPanel
        :form="form"
        :source-w="sourceW"
        :source-h="sourceH"
        :estimating="estimating"
        :estimate="estimate"
        @update:preset="setPreset"
        @update:crop-ratio="onCropRatioChange"
        @update:max-long-edge="onMaxLongEdgeChange"
        @update:format="onFormatChange"
        @update:output-dir="onOutputDirChange"
        @browse-output-dir="browseOutputDir"
      />
    </div>
    <template #footer>
      <div class="gallery-export-footer">
        <VtButton
          variant="secondary"
          data-testid="gallery-export-cancel"
          :disabled="exporting"
          @click="dialogVisible = false"
        >
          {{ t("gallery.exportCancel") }}
          <span class="gallery-export-key-hint">（Esc）</span>
        </VtButton>
        <VtButton
          variant="primary"
          data-testid="gallery-export-submit"
          :loading="exporting"
          :disabled="!!loadError || estimating"
          @click="runExport"
        >
          {{ t("gallery.exportSubmit") }}
          <span class="gallery-export-key-hint">（Enter）</span>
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
const previewFrameW = ref(0);
const previewFrameH = ref(0);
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
  if (sourceW.value <= 0 || previewFrameW.value <= 0) return 1;
  return previewFrameW.value / sourceW.value;
});

const previewFrameStyle = computed(() => {
  if (!showCropOverlay.value || sourceW.value <= 0) return {};
  const c = form.crop;
  return {
    "--crop-x": `${(c.x / sourceW.value) * 100}%`,
    "--crop-y": `${(c.y / sourceH.value) * 100}%`,
    "--crop-w": `${(c.width / sourceW.value) * 100}%`,
    "--crop-h": `${(c.height / sourceH.value) * 100}%`,
  };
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

function showExportSuccessToast(outputPath: string) {
  const label = t("gallery.exportOpenFolder");
  ElMessage({
    type: "success",
    customClass: "gallery-export-el-message",
    message: h("span", { class: "gallery-export-toast" }, [
      h(
        "span",
        { class: "gallery-export-toast-msg" },
        t("gallery.exportSuccess"),
      ),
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
  const frame = previewFocusRef.value;
  if (!frame) return;
  previewFrameW.value = img.clientWidth;
  previewFrameH.value = img.clientHeight;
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
  } else if (preset === "original") {
    form.cropRatio = "original";
    form.crop = cropForRatio(
      sourceW.value,
      sourceH.value,
      "original",
      form.crop,
    );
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
.gallery-export-body {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(320px, 380px);
  min-height: 0;
  overflow: hidden;
}

.gallery-export-preview-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: #141c28;
  border-right: 1px solid var(--color-border);
}

.gallery-export-preview-stage {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  min-height: 280px;
}

.gallery-export-preview-frame {
  position: relative;
  width: min(100%, calc(52vh * 16 / 9));
  max-width: 100%;
  aspect-ratio: 16 / 9;
  background: #0b1018;
  overflow: hidden;
  outline: none;
}

.gallery-export-preview-frame:focus-visible {
  box-shadow: 0 0 0 2px var(--color-brand);
}

.gallery-export-preview-img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
  user-select: none;
  pointer-events: none;
}

.gallery-export-crop-mask {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: rgba(0, 0, 0, 0.52);
  clip-path: polygon(
    evenodd,
    0% 0%,
    100% 0%,
    100% 100%,
    0% 100%,
    0% 0%,
    var(--crop-x) var(--crop-y),
    calc(var(--crop-x) + var(--crop-w)) var(--crop-y),
    calc(var(--crop-x) + var(--crop-w)) calc(var(--crop-y) + var(--crop-h)),
    var(--crop-x) calc(var(--crop-y) + var(--crop-h)),
    var(--crop-x) var(--crop-y)
  );
}

.gallery-export-crop-box {
  position: absolute;
  box-sizing: border-box;
  border: 2px solid rgba(255, 255, 255, 0.95);
  box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.35);
  cursor: move;
}

.gallery-export-crop-handles {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.gallery-export-crop-handles span {
  position: absolute;
  width: 10px;
  height: 10px;
  border: 2px solid #fff;
  background: rgba(20, 28, 40, 0.9);
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.45);
}

.gallery-export-crop-handles span:nth-child(1) {
  top: -6px;
  left: -6px;
}

.gallery-export-crop-handles span:nth-child(2) {
  top: -6px;
  right: -6px;
}

.gallery-export-crop-handles span:nth-child(3) {
  bottom: -6px;
  left: -6px;
}

.gallery-export-crop-handles span:nth-child(4) {
  bottom: -6px;
  right: -6px;
}

.gallery-export-crop-dim {
  position: absolute;
  left: 8px;
  bottom: 8px;
  background: rgba(15, 20, 28, 0.78);
  color: var(--color-text-primary);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-600);
  padding: 2px 8px;
  border-radius: 4px;
  pointer-events: none;
}

.gallery-export-preview-hint {
  flex-shrink: 0;
  padding: 0 20px 14px;
  color: var(--color-text-secondary);
  text-align: center;
  margin: 0;
}

.gallery-export-footer {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-action-group);
}

.gallery-export-key-hint {
  margin-left: 4px;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-400);
  opacity: 0.72;
}

@media (max-width: 768px) {
  .gallery-export-body {
    grid-template-columns: 1fr;
    overflow: visible;
    max-height: none;
  }

  .gallery-export-preview-pane {
    border-right: none;
    border-bottom: 1px solid var(--color-border);
    flex-shrink: 0;
  }

  .gallery-export-preview-stage {
    padding: 12px;
    min-height: auto;
  }

  .gallery-export-preview-frame {
    width: 100%;
    max-height: 40vh;
    aspect-ratio: unset;
    height: auto;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .gallery-export-preview-img {
    max-height: 40vh;
    max-width: 100%;
    width: auto;
    height: auto;
    object-fit: contain;
  }

  .gallery-export-settings {
    padding-top: var(--space-block);
  }
}
</style>

<style>
.gallery-export-dialog .el-dialog__body {
  padding: 0;
}

.gallery-export-dialog .el-dialog__footer {
  border-top: 1px solid var(--color-border);
  padding: 12px var(--space-section);
}

.gallery-export-toast {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.gallery-export-el-message .el-message__icon {
  display: none;
}

.gallery-export-el-message .el-message__content {
  padding-right: 0;
}

.gallery-export-toast-msg {
  font-weight: var(--font-weight-500);
}

.gallery-export-toast-link {
  background: none;
  border: none;
  color: var(--color-link);
  cursor: pointer;
  font: inherit;
  font-weight: var(--font-weight-600);
  padding: 0;
  text-decoration: none;
}

.gallery-export-toast-link:hover {
  color: var(--color-link-hover);
}

@media (max-width: 768px) {
  .gallery-export-dialog
    .gallery-export-footer
    .el-button:not(.el-button--primary) {
    --el-button-bg-color: transparent;
    --el-button-border-color: var(--color-border);
    --el-button-text-color: var(--color-text-primary);
    --el-button-hover-bg-color: var(--color-bg-muted);
    --el-button-hover-border-color: var(--color-border);
    --el-button-hover-text-color: var(--color-text-primary);
  }
}
</style>
