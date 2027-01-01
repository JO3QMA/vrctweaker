<template>
  <el-dialog
    v-model="dialogVisible"
    class="gallery-animation-dialog"
    :title="t('gallery.animationDialogTitle')"
    width="min(920px, 96vw)"
    destroy-on-close
    :close-on-click-modal="false"
    :close-on-press-escape="!saving"
    :before-close="onBeforeClose"
    data-testid="gallery-animation-dialog"
    @closed="onClosed"
  >
    <div class="gallery-animation-body">
      <div
        class="gallery-animation-preview"
        data-testid="gallery-animation-preview"
      >
        <img
          v-if="previewSrc"
          :src="previewSrc"
          alt=""
          class="gallery-animation-preview-img"
          data-testid="gallery-animation-preview-img"
        />
        <div class="gallery-animation-preview-controls">
          <VtButton
            variant="secondary"
            data-testid="gallery-animation-play"
            @click="togglePlay"
          >
            {{
              playing ? t("gallery.animationPause") : t("gallery.animationPlay")
            }}
          </VtButton>
          <span
            class="text-body-sm"
            data-testid="gallery-animation-frame-label"
          >
            {{
              t("gallery.animationFrameOf", {
                current: previewIndex + 1,
                total: frames.length,
              })
            }}
          </span>
        </div>
      </div>

      <div
        class="gallery-animation-strip"
        data-testid="gallery-animation-strip"
      >
        <div
          v-for="(frame, index) in frames"
          :key="frame.id"
          class="gallery-animation-strip-item"
          :class="{ active: index === previewIndex }"
          draggable="true"
          :data-testid="`gallery-animation-frame-${frame.id}`"
          @click="seekToFrame(index)"
          @dragstart="onDragStart(index, $event)"
          @dragend="onDragEnd"
          @dragover.prevent
          @drop.prevent="onDrop(index)"
        >
          <img
            v-if="thumbSrc(frame.id)"
            :src="thumbSrc(frame.id)"
            alt=""
            class="gallery-animation-strip-img"
          />
          <div class="gallery-animation-strip-actions">
            <VtButton
              variant="tertiary"
              size="small"
              :disabled="index === 0"
              :aria-label="t('gallery.animationMoveLeft')"
              :data-testid="`gallery-animation-move-left-${frame.id}`"
              @click.stop="moveFrame(index, -1)"
            >
              ←
            </VtButton>
            <VtButton
              variant="tertiary"
              size="small"
              :disabled="index === frames.length - 1"
              :aria-label="t('gallery.animationMoveRight')"
              :data-testid="`gallery-animation-move-right-${frame.id}`"
              @click.stop="moveFrame(index, 1)"
            >
              →
            </VtButton>
            <VtButton
              variant="tertiary"
              size="small"
              :disabled="frames.length <= GALLERY_ANIMATION_MIN_FRAMES"
              :aria-label="t('gallery.animationRemoveFrame')"
              :data-testid="`gallery-animation-remove-${frame.id}`"
              @click.stop="removeFrame(index)"
            >
              ×
            </VtButton>
          </div>
        </div>
      </div>

      <el-form label-position="top" class="gallery-animation-form">
        <el-form-item :label="t('gallery.animationInterval')">
          <el-select
            v-model="intervalMs"
            data-testid="gallery-animation-interval"
          >
            <el-option
              v-for="opt in intervalOptions"
              :key="opt.value"
              :label="t(opt.labelKey)"
              :value="opt.value"
            />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('gallery.animationLoop')">
          <el-switch v-model="loop" data-testid="gallery-animation-loop" />
        </el-form-item>
        <el-form-item :label="t('gallery.animationSize')">
          <el-select v-model="maxLongEdge" data-testid="gallery-animation-size">
            <el-option :label="t('gallery.animationSize480')" :value="480" />
            <el-option :label="t('gallery.animationSize720')" :value="720" />
            <el-option :label="t('gallery.animationSize1080')" :value="1080" />
          </el-select>
        </el-form-item>
      </el-form>

      <p
        v-if="estimating"
        class="text-body-sm"
        data-testid="gallery-animation-estimating"
      >
        {{ t("gallery.exportCalculating") }}
      </p>
      <p
        v-else-if="estimate"
        class="text-body-sm"
        data-testid="gallery-animation-estimate"
      >
        {{ t("gallery.animationEstimate") }}:
        {{ formatBytes(estimate.byteSize) }}
        /
        {{ t("gallery.animationXGuide") }}
      </p>
      <VtAlert
        v-if="!estimating && estimate?.exceedsXLimit"
        variant="warning"
        :title="t('gallery.animationXOver')"
        :description="t('gallery.animationXHint')"
        data-testid="gallery-animation-over-limit"
      />
      <VtAlert
        v-if="estimateError"
        variant="danger"
        :title="estimateError"
        data-testid="gallery-animation-estimate-error"
      />
    </div>
    <template #footer>
      <VtButton
        variant="secondary"
        data-testid="gallery-animation-cancel"
        :disabled="saving"
        @click="dialogVisible = false"
      >
        {{ t("gallery.exportCancel") }}
      </VtButton>
      <VtButton
        variant="primary"
        data-testid="gallery-animation-save"
        :loading="saving"
        :disabled="frames.length < GALLERY_ANIMATION_MIN_FRAMES || saving"
        @click="onSave"
      >
        {{ saving ? t("gallery.animationSaving") : t("gallery.animationSave") }}
      </VtButton>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import VtAlert from "./VtAlert.vue";
import VtButton from "./VtButton.vue";
import {
  App,
  type GalleryAnimationResultDTO,
  type ScreenshotDTO,
} from "../wails/app";
import { showToast } from "../utils/showToast";
import {
  GALLERY_ANIMATION_MIN_FRAMES,
  sortFramesByTakenAt,
} from "../views/galleryAnimationNearby";

const props = defineProps<{
  modelValue: boolean;
  screenshots: ScreenshotDTO[];
}>();

const emit = defineEmits<{
  "update:modelValue": [value: boolean];
  saved: [result: GalleryAnimationResultDTO];
}>();

const { t } = useI18n();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit("update:modelValue", v),
});

const frames = ref<ScreenshotDTO[]>([]);
const thumbs = ref<Record<string, string>>({});
const previewIndex = ref(0);
const playing = ref(true);
const intervalMs = ref(200);
const loop = ref(true);
const maxLongEdge = ref(720);
const estimate = ref<GalleryAnimationResultDTO | null>(null);
const estimating = ref(false);
const estimateError = ref<string | null>(null);
const saving = ref(false);

const intervalOptions = [
  { value: 100, labelKey: "gallery.animationInterval01" },
  { value: 200, labelKey: "gallery.animationInterval02" },
  { value: 500, labelKey: "gallery.animationInterval05" },
  { value: 1000, labelKey: "gallery.animationInterval10" },
] as const;

let playTimer: ReturnType<typeof setInterval> | null = null;
let estimateTimer: ReturnType<typeof setTimeout> | null = null;
let estimateGeneration = 0;
let thumbGeneration = 0;
let dragFrom = -1;
let unmounted = false;
let suppressOptionWatch = false;
const ESTIMATE_DEBOUNCE_MS = 300;

const previewSrc = computed(() => {
  const frame = frames.value[previewIndex.value];
  return frame ? thumbSrc(frame.id) : "";
});

function thumbSrc(id: string): string {
  return thumbs.value[id] ?? "";
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes}B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)}KB`;
  const mb = bytes / (1024 * 1024);
  return `${mb >= 10 ? Math.round(mb) : mb.toFixed(1)}MB`;
}

function stopPlay(): void {
  if (playTimer !== null) {
    clearInterval(playTimer);
    playTimer = null;
  }
}

function startPlay(): void {
  stopPlay();
  if (
    !props.modelValue ||
    !playing.value ||
    frames.value.length < GALLERY_ANIMATION_MIN_FRAMES
  )
    return;
  playTimer = setInterval(() => {
    if (unmounted) return;
    const next = previewIndex.value + 1;
    if (next >= frames.value.length) {
      if (loop.value) {
        previewIndex.value = 0;
      } else {
        previewIndex.value = frames.value.length - 1;
        playing.value = false;
        stopPlay();
      }
      return;
    }
    previewIndex.value = next;
  }, intervalMs.value);
}

function seekToFrame(index: number): void {
  previewIndex.value = index;
  if (playing.value) startPlay();
}

function togglePlay(): void {
  playing.value = !playing.value;
  if (playing.value) {
    if (!loop.value && previewIndex.value >= frames.value.length - 1) {
      previewIndex.value = 0;
    }
    startPlay();
  } else stopPlay();
}

function moveFrame(index: number, delta: number): void {
  const next = index + delta;
  if (next < 0 || next >= frames.value.length) return;
  const copy = [...frames.value];
  const [item] = copy.splice(index, 1);
  if (!item) return;
  copy.splice(next, 0, item);
  frames.value = copy;
  previewIndex.value = next;
}

function removeFrame(index: number): void {
  if (frames.value.length <= GALLERY_ANIMATION_MIN_FRAMES) return;
  frames.value = frames.value.filter((_, i) => i !== index);
  if (index < previewIndex.value) {
    previewIndex.value -= 1;
  }
  if (previewIndex.value >= frames.value.length) {
    previewIndex.value = Math.max(0, frames.value.length - 1);
  }
}

function onDragStart(index: number, event: DragEvent): void {
  dragFrom = index;
  event.dataTransfer?.setData("text/plain", String(index));
  if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
}

function onDragEnd(): void {
  dragFrom = -1;
}

function onDrop(index: number): void {
  if (dragFrom < 0 || dragFrom === index) {
    dragFrom = -1;
    return;
  }
  const from = dragFrom;
  const copy = [...frames.value];
  const [item] = copy.splice(from, 1);
  dragFrom = -1;
  if (!item) return;
  const insertAt = from < index ? index - 1 : index;
  copy.splice(insertAt, 0, item);
  frames.value = copy;
  previewIndex.value = insertAt;
}

function currentFrameThumbReady(srcMap: Record<string, string>): boolean {
  const frame = frames.value[previewIndex.value];
  return Boolean(frame && srcMap[frame.id]);
}

function maybeStartPlay(srcMap: Record<string, string>): void {
  if (!props.modelValue || !playing.value) return;
  if (!currentFrameThumbReady(srcMap)) return;
  startPlay();
}

async function loadThumbs(): Promise<void> {
  if (!props.modelValue) return;
  const gen = ++thumbGeneration;
  const next: Record<string, string> = { ...thumbs.value };
  maybeStartPlay(next);
  await Promise.all(
    frames.value.map(async (frame) => {
      if (next[frame.id]) return;
      let src: string;
      try {
        src = await App.screenshotExportPreviewDataURL(frame.id, 480);
      } catch {
        try {
          src = await App.screenshotThumbnailDataURL(frame.id);
        } catch {
          src = "";
        }
      }
      if (unmounted || gen !== thumbGeneration || !props.modelValue) return;
      next[frame.id] = src;
      thumbs.value = { ...next };
      maybeStartPlay(next);
    }),
  );
  if (unmounted || gen !== thumbGeneration || !props.modelValue) return;
  thumbs.value = { ...next };
  if (playing.value) startPlay();
}

function clearEstimateTimer(): void {
  if (estimateTimer !== null) {
    clearTimeout(estimateTimer);
    estimateTimer = null;
  }
}

function scheduleEstimate(): void {
  clearEstimateTimer();
  estimateGeneration += 1;
  cancelBackendEstimate();
  estimate.value = null;
  estimateError.value = null;
  estimating.value = true;
  estimateTimer = setTimeout(() => {
    estimateTimer = null;
    void refreshEstimate();
  }, ESTIMATE_DEBOUNCE_MS);
}

async function refreshEstimate(): Promise<void> {
  const gen = ++estimateGeneration;
  estimate.value = null;
  estimateError.value = null;
  if (frames.value.length < GALLERY_ANIMATION_MIN_FRAMES) {
    estimate.value = null;
    estimating.value = false;
    return;
  }
  estimating.value = true;
  try {
    const res = await App.estimateGalleryAnimation(
      frames.value.map((f) => f.id),
      {
        frameIntervalMs: intervalMs.value,
        loop: loop.value,
        maxLongEdge: maxLongEdge.value,
      },
    );
    if (unmounted || gen !== estimateGeneration || !props.modelValue) return;
    estimate.value = res;
  } catch {
    if (unmounted || gen !== estimateGeneration || !props.modelValue) return;
    estimate.value = null;
    estimateError.value = t("gallery.animationEstimateFailed");
  } finally {
    if (!unmounted && gen === estimateGeneration) estimating.value = false;
  }
}

function cancelBackendEstimate(): void {
  void App.cancelGalleryAnimationEstimate();
}

async function onSave(): Promise<void> {
  if (saving.value || frames.value.length < GALLERY_ANIMATION_MIN_FRAMES)
    return;
  saving.value = true;
  estimating.value = false;
  clearEstimateTimer();
  estimateGeneration += 1;
  cancelBackendEstimate();
  try {
    const res = await App.createGalleryAnimation(
      frames.value.map((f) => f.id),
      {
        frameIntervalMs: intervalMs.value,
        loop: loop.value,
        maxLongEdge: maxLongEdge.value,
      },
    );
    if (unmounted || !props.modelValue) return;
    showToast.success(t("gallery.animationSaved"));
    emit("saved", res);
    dialogVisible.value = false;
  } catch {
    if (unmounted) return;
    showToast.error(t("gallery.animationSaveFailed"));
    if (props.modelValue) void refreshEstimate();
  } finally {
    if (!unmounted) saving.value = false;
  }
}

function onBeforeClose(done: () => void): void {
  if (saving.value) return;
  done();
}

function onClosed(): void {
  thumbGeneration += 1;
  thumbs.value = {};
  stopPlay();
  clearEstimateTimer();
  cancelBackendEstimate();
  estimate.value = null;
  estimateError.value = null;
  estimating.value = false;
}

watch(
  () => props.modelValue,
  (open) => {
    if (!open) {
      thumbGeneration += 1;
      thumbs.value = {};
      stopPlay();
      clearEstimateTimer();
      cancelBackendEstimate();
      return;
    }
    suppressOptionWatch = true;
    frames.value = sortFramesByTakenAt(props.screenshots);
    previewIndex.value = 0;
    playing.value = true;
    intervalMs.value = 200;
    loop.value = true;
    maxLongEdge.value = 720;
    estimate.value = null;
    estimateError.value = null;
    void loadThumbs();
    clearEstimateTimer();
    void refreshEstimate();
    void nextTick(() => {
      suppressOptionWatch = false;
    });
  },
  { immediate: true },
);

watch([frames, intervalMs, maxLongEdge], () => {
  if (!props.modelValue || suppressOptionWatch) return;
  scheduleEstimate();
  if (playing.value) startPlay();
});

watch(loop, () => {
  if (!props.modelValue || suppressOptionWatch) return;
  if (playing.value) startPlay();
});

onBeforeUnmount(() => {
  unmounted = true;
  stopPlay();
  clearEstimateTimer();
  cancelBackendEstimate();
});
</script>

<style scoped>
.gallery-animation-body {
  display: flex;
  flex-direction: column;
  gap: var(--space-block);
}

.gallery-animation-preview {
  background: var(--color-bg-muted);
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  min-height: 180px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-inline-tight);
  padding: var(--space-block);
}

.gallery-animation-preview-img {
  max-width: 100%;
  max-height: 280px;
  object-fit: contain;
}

.gallery-animation-preview-controls {
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
}

.gallery-animation-strip {
  display: flex;
  gap: var(--space-action-group);
  overflow-x: auto;
  padding-bottom: var(--space-inline-tight);
}

.gallery-animation-strip-item {
  flex: 0 0 112px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  padding: var(--space-inline-tight);
  background: var(--color-bg-elevated);
  cursor: grab;
}

.gallery-animation-strip-item:active {
  cursor: grabbing;
}

.gallery-animation-strip-item.active {
  border-color: var(--color-brand);
}

.gallery-animation-strip-img {
  width: 100%;
  height: 64px;
  object-fit: contain;
  background: var(--color-bg-muted);
  display: block;
}

.gallery-animation-strip-actions {
  display: flex;
  justify-content: space-between;
  margin-top: var(--space-inline-tight);
}

.gallery-animation-form {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: var(--space-form-field);
}
</style>
