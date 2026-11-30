<template>
  <el-dialog
    v-model="dialogVisible"
    class="gallery-export-dialog"
    :title="t('gallery.exportDialogTitle')"
    width="min(1080px, 96vw)"
    destroy-on-close
    :close-on-click-modal="false"
    :close-on-press-escape="!exporting"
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
            class="gallery-export-preview-frame"
            role="presentation"
            data-testid="gallery-export-preview"
          >
            <div ref="previewStackRef" class="gallery-export-preview-img-stack">
              <div
                v-if="previewDisplaySrc"
                class="gallery-export-preview-img-fit"
                :style="imageFitStyle"
                data-testid="gallery-export-preview-img-fit"
              >
                <img
                  :src="previewDisplaySrc"
                  alt=""
                  class="gallery-export-preview-img"
                  data-testid="gallery-export-preview-img"
                  draggable="false"
                  @load="onPreviewImgLoad"
                />
                <div
                  v-if="showCropOverlay"
                  class="gallery-export-crop-mask"
                  :style="cropMaskStyle"
                  aria-hidden="true"
                />
              </div>
              <div
                v-if="showCropOverlay"
                ref="cropBoxRef"
                class="gallery-export-crop-box"
                :style="cropOverlayStyle"
                tabindex="0"
                role="application"
                :aria-label="t('gallery.exportPreviewAlt')"
                data-testid="gallery-export-crop-box"
                @pointerdown.prevent="onCropBoxPointerDown"
                @keydown="onCropKeydown"
                @keyup="onCropKeyup"
              >
                <button
                  v-for="handle in cornerHandles"
                  :key="handle"
                  type="button"
                  class="gallery-export-crop-handle"
                  :class="`gallery-export-crop-handle--${handle}`"
                  :data-handle="handle"
                  :aria-label="handle"
                  tabindex="-1"
                  @pointerdown.stop.prevent="
                    onHandlePointerDown(handle, $event)
                  "
                />
                <button
                  v-for="handle in edgeHandles"
                  v-show="form.cropRatio === 'free'"
                  :key="`e-${handle}`"
                  type="button"
                  class="gallery-export-crop-handle gallery-export-crop-handle--edge"
                  :class="`gallery-export-crop-handle--${handle}`"
                  :data-handle="handle"
                  :aria-label="handle"
                  tabindex="-1"
                  @pointerdown.stop.prevent="
                    onHandlePointerDown(handle, $event)
                  "
                />
                <span
                  class="gallery-export-crop-dim"
                  data-testid="gallery-export-crop-dim"
                >
                  {{ form.crop.width }}×{{ form.crop.height }}
                </span>
              </div>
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
        :estimate-failed="estimateFailed"
        @update:preset="setPreset"
        @update:crop-ratio="onCropRatioChange"
        @update:max-long-edge="onMaxLongEdgeChange"
        @update:format="onFormatChange"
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
import {
  computed,
  h,
  nextTick,
  onBeforeUnmount,
  reactive,
  ref,
  watch,
} from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage } from "element-plus";
import VtAlert from "./VtAlert.vue";
import VtButton from "./VtButton.vue";
import GalleryExportSettingsPanel from "./GalleryExportSettingsPanel.vue";
import {
  App,
  type ScreenshotDTO,
  type ScreenshotExportCropDTO,
  type ScreenshotExportResultDTO,
} from "../wails/app";
import { showToast } from "../utils/showToast";
import {
  cropForRatio,
  cropKeyboardStep,
  nudgeCrop,
} from "../views/galleryExportCrop";
import {
  moveCrop,
  resizeCropByHandle,
  resizeCropFromBottomRight,
  type CropResizeHandle,
} from "../views/galleryExportCropResize";
import {
  applyCropRatioChange,
  applyFormatChange,
  applyMaxLongEdgeChange,
} from "../views/galleryExportFormMutations";
import {
  defaultGalleryExportForm,
  toExportOptions,
  type GalleryExportFormState,
  type GalleryExportPreset,
} from "../views/galleryExportTypes";
import {
  cropMaskPercentagesInFit,
  cropOverlayPx,
  imageFitBoxStyle,
  letterboxedImageLayout,
} from "../views/galleryExportPreviewLayout";

const ESTIMATE_DEBOUNCE_MS = 200;

const cornerHandles: CropResizeHandle[] = ["nw", "ne", "sw", "se"];
const edgeHandles: CropResizeHandle[] = ["n", "s", "e", "w"];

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
const previewPlaceholderSrc = ref("");
const previewHiResSrc = ref("");
const previewDisplaySrc = computed(
  () => previewHiResSrc.value || previewPlaceholderSrc.value,
);
const previewFrameW = ref(0);
const previewFrameH = ref(0);
const loadError = ref<string | null>(null);
const exporting = ref(false);
const estimating = ref(false);
const estimate = ref<ScreenshotExportResultDTO | null>(null);
const estimateAttempted = ref(false);
const form = reactive<GalleryExportFormState>(defaultGalleryExportForm(1, 1));

const estimateFailed = computed(
  () =>
    estimateAttempted.value &&
    !estimating.value &&
    estimate.value == null &&
    loadError.value == null,
);

const cropBoxRef = ref<HTMLElement | null>(null);
const previewStackRef = ref<HTMLElement | null>(null);
let estimateTimer: ReturnType<typeof setTimeout> | null = null;
let previewResizeObserver: ResizeObserver | null = null;
let estimateGen = 0;
let dialogLoadGen = 0;
let estimateInFlight: Promise<void> | null = null;
let dragState:
  | {
      kind: "move";
      startX: number;
      startY: number;
      cropX: number;
      cropY: number;
    }
  | {
      kind: "resize";
      handle: CropResizeHandle;
      startX: number;
      startY: number;
      crop: ScreenshotExportCropDTO;
    }
  | null = null;
let enterKeyHandler: ((e: KeyboardEvent) => void) | null = null;
let activePointerDragCleanup: (() => void) | null = null;

const showCropOverlay = computed(
  () => form.cropRatio !== "original" && sourceW.value > 0 && sourceH.value > 0,
);

const previewLayout = computed(() =>
  letterboxedImageLayout(
    previewFrameW.value,
    previewFrameH.value,
    sourceW.value,
    sourceH.value,
  ),
);

const previewScale = computed(() => previewLayout.value.scale || 1);

const imageFitStyle = computed(() => imageFitBoxStyle(previewLayout.value));

const cropMaskStyle = computed(() => {
  if (!showCropOverlay.value) return {};
  return cropMaskPercentagesInFit(form.crop, previewLayout.value);
});

const cropOverlayStyle = computed(() => {
  const box = cropOverlayPx(form.crop, previewLayout.value);
  return {
    left: `${box.left}px`,
    top: `${box.top}px`,
    width: `${box.width}px`,
    height: `${box.height}px`,
  };
});

function syncPreviewFrameSize() {
  const el = previewStackRef.value;
  if (!el) return;
  previewFrameW.value = el.clientWidth;
  previewFrameH.value = el.clientHeight;
}

function attachPreviewResizeObserver() {
  detachPreviewResizeObserver();
  const el = previewStackRef.value;
  if (!el) return;
  previewResizeObserver = new ResizeObserver(() => {
    syncPreviewFrameSize();
  });
  previewResizeObserver.observe(el);
}

function detachPreviewResizeObserver() {
  previewResizeObserver?.disconnect();
  previewResizeObserver = null;
}

function showExportSuccessToast(outputPath: string) {
  const label = t("gallery.exportOpenFolder");
  ElMessage.success({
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
            void App.revealExportedFile(outputPath).catch(() => {
              showToast.error(t("gallery.exportOpenFolderFailed"));
            });
          },
        },
        label,
      ),
    ]),
    duration: 8000,
    showClose: true,
  });
}

function onPreviewImgLoad() {
  syncPreviewFrameSize();
  void loadHiResPreview();
}

function dialogLoadStillCurrent(gen: number, shotId: string): boolean {
  return gen === dialogLoadGen && props.screenshot?.id === shotId;
}

async function loadDialogData() {
  const gen = ++dialogLoadGen;
  loadError.value = null;
  estimate.value = null;
  estimateAttempted.value = false;
  estimating.value = false;
  previewPlaceholderSrc.value = "";
  previewHiResSrc.value = "";
  sourceW.value = 0;
  sourceH.value = 0;
  previewFrameW.value = 0;
  previewFrameH.value = 0;
  const shot = props.screenshot;
  if (!shot) {
    if (gen !== dialogLoadGen) return;
    loadError.value = t("gallery.exportFailed");
    return;
  }
  const shotId = shot.id;
  try {
    const dims = await App.getScreenshotImageDimensions(shotId);
    if (!dialogLoadStillCurrent(gen, shotId)) return;
    sourceW.value = dims.width;
    sourceH.value = dims.height;
    Object.assign(form, defaultGalleryExportForm(dims.width, dims.height));
    previewPlaceholderSrc.value = await App.screenshotThumbnailDataURL(shotId);
    if (!dialogLoadStillCurrent(gen, shotId)) return;
    scheduleEstimate();
    await nextTick();
    if (!dialogLoadStillCurrent(gen, shotId)) return;
    syncPreviewFrameSize();
    attachPreviewResizeObserver();
    cropBoxRef.value?.focus();
  } catch {
    if (!dialogLoadStillCurrent(gen, shotId)) return;
    loadError.value = t("gallery.exportFailed");
  }
}

async function loadHiResPreview() {
  const shot = props.screenshot;
  if (!shot || previewHiResSrc.value) return;
  const dpr = window.devicePixelRatio || 1;
  const fw = previewFrameW.value;
  const fh = previewFrameH.value;
  if (fw < 1 || fh < 1) return;
  const maxEdge = Math.max(64, Math.ceil(Math.max(fw, fh) * dpr));
  try {
    const url = await App.screenshotExportPreviewDataURL(shot.id, maxEdge);
    if (props.screenshot?.id === shot.id) {
      previewHiResSrc.value = url;
    }
  } catch {
    /* keep thumbnail placeholder */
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

function onCropRatioChange(ratio: GalleryExportFormState["cropRatio"]) {
  Object.assign(
    form,
    applyCropRatioChange(form, ratio, sourceW.value, sourceH.value),
  );
  scheduleEstimate();
}

function onMaxLongEdgeChange(v: number) {
  Object.assign(form, applyMaxLongEdgeChange(form, v));
  scheduleEstimate();
}

function onFormatChange(fmt: "jpeg" | "png") {
  Object.assign(form, applyFormatChange(form, fmt));
  scheduleEstimate();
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
  const run = async () => {
    estimating.value = true;
    estimateAttempted.value = true;
    try {
      const res = await App.estimateScreenshotExport(
        shot.id,
        toExportOptions(form),
      );
      if (gen !== estimateGen) return;
      estimate.value = res;
    } catch {
      if (gen !== estimateGen) return;
      estimate.value = null;
    } finally {
      if (gen === estimateGen) estimating.value = false;
    }
  };
  const p = run();
  estimateInFlight = p;
  await p;
  if (estimateInFlight === p) estimateInFlight = null;
}

async function awaitEstimateFresh() {
  const hadPendingDebounce = estimateTimer != null;
  if (estimateTimer) {
    clearTimeout(estimateTimer);
    estimateTimer = null;
  }
  if (estimating.value && estimateInFlight) {
    await estimateInFlight;
    return;
  }
  if (hadPendingDebounce) {
    await refreshEstimate();
  }
}

async function runExport() {
  const shot = props.screenshot;
  if (!shot || exporting.value) return;
  exporting.value = true;
  try {
    await awaitEstimateFresh();
    const res = await App.exportScreenshotForSharing(
      shot.id,
      toExportOptions(form),
    );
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

function focusCropBox() {
  cropBoxRef.value?.focus();
}

function onCropKeydown(e: KeyboardEvent) {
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
  const step = cropKeyboardStep(e.altKey);
  let dx = 0;
  let dy = 0;
  if (e.key === "ArrowLeft") dx = -step;
  if (e.key === "ArrowRight") dx = step;
  if (e.key === "ArrowUp") dy = -step;
  if (e.key === "ArrowDown") dy = step;
  if (e.shiftKey) {
    form.crop = resizeCropFromBottomRight(
      form.crop,
      dx,
      dy,
      form.cropRatio,
      sourceW.value,
      sourceH.value,
    );
  } else {
    form.crop = moveCrop(form.crop, dx, dy, sourceW.value, sourceH.value);
  }
}

function onCropKeyup(e: KeyboardEvent) {
  if (
    e.key === "ArrowLeft" ||
    e.key === "ArrowRight" ||
    e.key === "ArrowUp" ||
    e.key === "ArrowDown"
  ) {
    scheduleEstimate();
  }
}

function onCropBoxPointerDown(e: PointerEvent) {
  if (form.cropRatio === "original") return;
  const el = e.target as HTMLElement;
  if (el.dataset.handle) return;
  focusCropBox();
  const target = e.currentTarget as HTMLElement;
  target.setPointerCapture(e.pointerId);
  dragState = {
    kind: "move",
    startX: e.clientX,
    startY: e.clientY,
    cropX: form.crop.x,
    cropY: form.crop.y,
  };
  bindPointerDrag();
}

function onHandlePointerDown(handle: CropResizeHandle, e: PointerEvent) {
  if (form.cropRatio === "original") return;
  focusCropBox();
  const target = e.currentTarget as HTMLElement;
  target.setPointerCapture(e.pointerId);
  dragState = {
    kind: "resize",
    handle,
    startX: e.clientX,
    startY: e.clientY,
    crop: { ...form.crop },
  };
  bindPointerDrag();
}

function bindPointerDrag() {
  activePointerDragCleanup?.();
  const onMove = (ev: PointerEvent) => {
    if (!dragState) return;
    const s = previewScale.value || 1;
    const dx = Math.round((ev.clientX - dragState.startX) / s);
    const dy = Math.round((ev.clientY - dragState.startY) / s);
    if (dragState.kind === "move") {
      form.crop = nudgeCrop(
        { ...form.crop, x: dragState.cropX + dx, y: dragState.cropY + dy },
        0,
        0,
        sourceW.value,
        sourceH.value,
      );
    } else {
      form.crop = resizeCropByHandle(
        dragState.crop,
        dragState.handle,
        dx,
        dy,
        sourceW.value,
        sourceH.value,
        form.cropRatio,
      );
    }
  };
  const cleanup = () => {
    window.removeEventListener("pointermove", onMove);
    window.removeEventListener("pointerup", onUp);
    window.removeEventListener("pointercancel", onUp);
    dragState = null;
    activePointerDragCleanup = null;
  };
  const onUp = () => {
    cleanup();
    scheduleEstimate();
  };
  activePointerDragCleanup = cleanup;
  window.addEventListener("pointermove", onMove);
  window.addEventListener("pointerup", onUp);
  window.addEventListener("pointercancel", onUp);
}

function onClosed() {
  if (estimateTimer) clearTimeout(estimateTimer);
  estimateTimer = null;
  estimateGen++;
  dialogLoadGen++;
  estimating.value = false;
  exporting.value = false;
  estimateInFlight = null;
  estimateAttempted.value = false;
  activePointerDragCleanup?.();
  dragState = null;
  detachPreviewResizeObserver();
}

function attachEnterKeyHandler() {
  detachEnterKeyHandler();
  enterKeyHandler = (e: KeyboardEvent) => {
    if (!dialogVisible.value || e.key !== "Enter" || e.defaultPrevented) return;
    const tag = (e.target as HTMLElement | null)?.tagName?.toLowerCase();
    if (tag === "input" || tag === "textarea") return;
    if (loadError.value || exporting.value || estimating.value) return;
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
  { immediate: true },
);

onBeforeUnmount(() => {
  detachEnterKeyHandler();
  activePointerDragCleanup?.();
  detachPreviewResizeObserver();
  if (estimateTimer) clearTimeout(estimateTimer);
});
</script>

<style scoped>
.gallery-export-body {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(320px, 380px);
  min-height: 0;
  max-height: 100%;
  overflow-y: auto;
  overflow-x: hidden;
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
  display: flex;
  align-items: center;
  justify-content: center;
  width: min(100%, calc(52vh * 16 / 9));
  max-width: 100%;
  aspect-ratio: 16 / 9;
  background: #141c28;
  overflow: visible;
  outline: none;
}

.gallery-export-preview-img-stack {
  position: relative;
  width: calc(100% - 16px);
  height: calc(100% - 16px);
  margin: 8px;
  overflow: visible;
  background: transparent;
}

.gallery-export-preview-img-fit {
  position: absolute;
  overflow: visible;
  background: #141c28;
}

.gallery-export-preview-img {
  width: 100%;
  height: 100%;
  object-fit: fill;
  display: block;
  user-select: none;
  pointer-events: none;
  vertical-align: top;
  background: transparent;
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
  outline: none;
}

.gallery-export-crop-box:focus-visible {
  outline: 2px solid var(--color-brand);
  outline-offset: 2px;
}

.gallery-export-crop-handle {
  position: absolute;
  width: 16px;
  height: 16px;
  margin: 0;
  padding: 0;
  border: 2px solid #fff;
  background: rgba(20, 28, 40, 0.9);
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.45);
  touch-action: none;
}

.gallery-export-crop-handle:focus,
.gallery-export-crop-handle:focus-visible,
.gallery-export-crop-handle:active {
  outline: none;
  border-color: #fff;
  background: rgba(20, 28, 40, 0.9);
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.45);
}

.gallery-export-crop-handle--nw {
  top: -8px;
  left: -8px;
  cursor: nwse-resize;
}

.gallery-export-crop-handle--ne {
  top: -8px;
  right: -8px;
  cursor: nesw-resize;
}

.gallery-export-crop-handle--sw {
  bottom: -8px;
  left: -8px;
  cursor: nesw-resize;
}

.gallery-export-crop-handle--se {
  bottom: -8px;
  right: -8px;
  cursor: nwse-resize;
}

.gallery-export-crop-handle--n {
  top: -8px;
  left: 50%;
  transform: translateX(-50%);
  cursor: ns-resize;
}

.gallery-export-crop-handle--s {
  bottom: -8px;
  left: 50%;
  transform: translateX(-50%);
  cursor: ns-resize;
}

.gallery-export-crop-handle--w {
  left: -8px;
  top: 50%;
  transform: translateY(-50%);
  cursor: ew-resize;
}

.gallery-export-crop-handle--e {
  right: -8px;
  top: 50%;
  transform: translateY(-50%);
  cursor: ew-resize;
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
    max-height: 100%;
    overflow-y: auto;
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

  .gallery-export-preview-img-stack {
    height: auto;
    aspect-ratio: 16 / 9;
    max-height: 40vh;
  }

  .gallery-export-preview-img-fit {
    position: relative;
    max-height: 40vh;
  }

  .gallery-export-preview-img {
    max-height: 40vh;
    max-width: 100%;
    width: 100%;
    height: 100%;
    object-fit: fill;
  }

  .gallery-export-settings {
    padding-top: var(--space-block);
  }
}
</style>

<style>
.gallery-export-dialog.el-dialog {
  --gallery-export-dialog-outer-margin: var(--space-page);
  max-height: calc(100vh - var(--gallery-export-dialog-outer-margin) * 2);
  margin: var(--gallery-export-dialog-outer-margin) auto;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.gallery-export-dialog .el-dialog__header {
  flex-shrink: 0;
}

.gallery-export-dialog .el-dialog__body {
  padding: 0;
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
}

.gallery-export-dialog .el-dialog__footer {
  flex-shrink: 0;
  border-top: 1px solid var(--color-border);
  padding: 12px var(--space-section);
}

.gallery-export-toast {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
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
