<template>
  <div class="config-view route-scroll-root">
    <h1 class="page-title">{{ t("config.title") }}</h1>
    <p class="text-body-sm config-intro">
      {{ t("config.intro") }}
    </p>

    <el-card
      v-if="!configExists && !editing"
      shadow="never"
      class="section-card"
    >
      <div class="config-not-found">
        <p class="text-body-sm config-not-found-text">
          {{ t("config.notFound") }}
        </p>
        <VtButton
          variant="primary"
          class="config-create-btn"
          data-testid="create-config-btn"
          @click="createConfig"
        >
          {{ t("config.create") }}
        </VtButton>
      </div>
    </el-card>

    <div v-if="editing" class="config-editor">
      <VtAlert
        v-if="saveError"
        variant="danger"
        :title="saveError"
        class="config-alert"
      />
      <VtAlert
        v-if="saveSuccess"
        variant="success"
        :title="t('config.saved')"
        class="config-alert"
      />

      <!-- Camera Resolution -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.cameraHeader") }}</template>
        <p class="text-body-sm config-help">
          {{ t("config.cameraHelp") }}
        </p>
        <el-form
          ref="cameraResolutionFormRef"
          :model="config"
          :rules="cameraResolutionFormRules"
          label-position="top"
          size="default"
          class="vt-validated-form vt-config-resolution-form"
        >
          <div class="resolution-section">
            <el-radio-group
              v-model="cameraPreset"
              :aria-label="t('config.cameraPresetAria')"
              size="small"
              class="resolution-presets"
              @change="applyCameraPreset"
            >
              <el-radio-button value="HD" data-testid="camera-preset-hd"
                >HD</el-radio-button
              >
              <el-radio-button value="FHD" data-testid="camera-preset-fhd"
                >FHD</el-radio-button
              >
              <el-radio-button value="WQHD" data-testid="camera-preset-wqhd"
                >WQHD</el-radio-button
              >
              <el-radio-button value="4K" data-testid="camera-preset-4k"
                >4K</el-radio-button
              >
              <el-radio-button value="8K" data-testid="camera-preset-8k"
                >8K</el-radio-button
              >
              <el-radio-button
                value="custom"
                data-testid="camera-preset-custom"
                >{{ t("launcher.manual") }}</el-radio-button
              >
            </el-radio-group>
            <div class="resolution-fields">
              <div class="resolution-input-row">
                <el-form-item
                  prop="cameraResWidth"
                  class="config-resolution-form-item vt-form-item-with-range-hint"
                >
                  <el-input-number
                    v-model="config.cameraResWidth"
                    :min="VRCHAT_CAMERA_RES.WIDTH_MIN"
                    :max="VRCHAT_CAMERA_RES.WIDTH_MAX"
                    :precision="0"
                    :step="1"
                    :validate-event="false"
                    :disabled="cameraPreset !== 'custom'"
                    data-testid="camera-width-input"
                    size="small"
                    :placeholder="t('launcher.widthPh')"
                    class="resolution-number-input"
                    @change="onCameraResWidthChange"
                  />
                  <p
                    v-if="cameraPreset === 'custom'"
                    :id="CONFIG_CAMERA_WIDTH_RANGE_HINT_ID"
                    class="form-field-range-hint"
                    data-testid="camera-width-range-hint"
                  >
                    {{ cameraWidthRangeHint }}
                  </p>
                </el-form-item>
                <span class="resolution-sep">×</span>
                <el-form-item
                  prop="cameraResHeight"
                  class="config-resolution-form-item vt-form-item-with-range-hint"
                >
                  <el-input-number
                    v-model="config.cameraResHeight"
                    :min="VRCHAT_CAMERA_RES.HEIGHT_MIN"
                    :max="VRCHAT_CAMERA_RES.HEIGHT_MAX"
                    :precision="0"
                    :step="1"
                    :validate-event="false"
                    :disabled="cameraPreset !== 'custom'"
                    data-testid="camera-height-input"
                    size="small"
                    :placeholder="t('launcher.heightPh')"
                    class="resolution-number-input"
                    @change="onCameraResHeightChange"
                  />
                  <p
                    v-if="cameraPreset === 'custom'"
                    :id="CONFIG_CAMERA_HEIGHT_RANGE_HINT_ID"
                    class="form-field-range-hint"
                    data-testid="camera-height-range-hint"
                  >
                    {{ cameraHeightRangeHint }}
                  </p>
                </el-form-item>
              </div>
            </div>
          </div>
        </el-form>
      </el-card>

      <!-- Screenshot Resolution -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.screenshotHeader") }}</template>
        <p class="text-body-sm config-help">
          {{ t("config.screenshotHelp") }}
        </p>
        <el-form
          ref="screenshotResolutionFormRef"
          :model="config"
          :rules="screenshotResolutionFormRules"
          label-position="top"
          size="default"
          class="vt-validated-form vt-config-resolution-form"
        >
          <div class="resolution-section">
            <el-radio-group
              v-model="screenshotPreset"
              :aria-label="t('config.screenshotPresetAria')"
              size="small"
              class="resolution-presets"
              @change="applyScreenshotPreset"
            >
              <el-radio-button value="HD" data-testid="screenshot-preset-hd"
                >HD</el-radio-button
              >
              <el-radio-button value="FHD" data-testid="screenshot-preset-fhd"
                >FHD</el-radio-button
              >
              <el-radio-button value="WQHD" data-testid="screenshot-preset-wqhd"
                >WQHD</el-radio-button
              >
              <el-radio-button value="4K" data-testid="screenshot-preset-4k"
                >4K</el-radio-button
              >
              <el-radio-button
                value="custom"
                data-testid="screenshot-preset-custom"
                >{{ t("launcher.manual") }}</el-radio-button
              >
            </el-radio-group>
            <div class="resolution-fields">
              <div class="resolution-input-row">
                <el-form-item
                  prop="screenshotResWidth"
                  class="config-resolution-form-item vt-form-item-with-range-hint"
                >
                  <el-input-number
                    v-model="config.screenshotResWidth"
                    :min="VRCHAT_SCREENSHOT_RES.WIDTH_MIN"
                    :max="VRCHAT_SCREENSHOT_RES.WIDTH_MAX"
                    :precision="0"
                    :step="1"
                    :validate-event="false"
                    :disabled="screenshotPreset !== 'custom'"
                    data-testid="screenshot-width-input"
                    size="small"
                    :placeholder="t('launcher.widthPh')"
                    class="resolution-number-input"
                    @change="onScreenshotResWidthChange"
                  />
                  <p
                    v-if="screenshotPreset === 'custom'"
                    :id="CONFIG_SCREENSHOT_WIDTH_RANGE_HINT_ID"
                    class="form-field-range-hint"
                    data-testid="screenshot-width-range-hint"
                  >
                    {{ screenshotWidthRangeHint }}
                  </p>
                </el-form-item>
                <span class="resolution-sep">×</span>
                <el-form-item
                  prop="screenshotResHeight"
                  class="config-resolution-form-item vt-form-item-with-range-hint"
                >
                  <el-input-number
                    v-model="config.screenshotResHeight"
                    :min="VRCHAT_SCREENSHOT_RES.HEIGHT_MIN"
                    :max="VRCHAT_SCREENSHOT_RES.HEIGHT_MAX"
                    :precision="0"
                    :step="1"
                    :validate-event="false"
                    :disabled="screenshotPreset !== 'custom'"
                    data-testid="screenshot-height-input"
                    size="small"
                    :placeholder="t('launcher.heightPh')"
                    class="resolution-number-input"
                    @change="onScreenshotResHeightChange"
                  />
                  <p
                    v-if="screenshotPreset === 'custom'"
                    :id="CONFIG_SCREENSHOT_HEIGHT_RANGE_HINT_ID"
                    class="form-field-range-hint"
                    data-testid="screenshot-height-range-hint"
                  >
                    {{ screenshotHeightRangeHint }}
                  </p>
                </el-form-item>
              </div>
            </div>
          </div>
        </el-form>
      </el-card>

      <!-- Picture Output -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.photoHeader") }}</template>
        <el-form
          ref="photoFormRef"
          :model="config"
          :rules="photoFormRules"
          label-position="top"
          size="default"
          class="vt-validated-form"
        >
          <el-form-item
            :label="t('config.outputFolder')"
            prop="pictureOutputFolder"
          >
            <div class="path-input-group">
              <el-input
                id="picture-output-folder"
                v-model="config.pictureOutputFolder"
                :placeholder="t('config.outputFolderPh')"
                data-testid="picture-output-folder-input"
              />
              <VtButton
                variant="secondary"
                data-testid="picture-output-folder-browse"
                @click="browsePictureOutputFolder"
              >
                {{ t("common.browse") }}
              </VtButton>
            </div>
          </el-form-item>
          <DirectoryDiskUsagePanel kind="picture" />
          <el-form-item>
            <el-checkbox
              v-model="pictureOutputSplitByDate"
              data-testid="picture-split-by-date-checkbox"
            >
              {{ t("config.splitByDate") }}
            </el-checkbox>
          </el-form-item>
        </el-form>
      </el-card>

      <!-- Steadycam FOV -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.steadycamHeader") }}</template>
        <p class="text-body-sm config-help">
          {{ t("config.steadycamHelp") }}
        </p>
        <div class="fov-row">
          <el-slider
            :model-value="steadycamFovSliderValue"
            :min="STEADYCAM_FOV_MIN"
            :max="STEADYCAM_FOV_MAX"
            class="fov-slider"
            data-testid="steadycam-fov-slider"
            @input="onSteadycamFovSliderInput"
          />
          <el-input-number
            id="steadycam-fov"
            :min="STEADYCAM_FOV_MIN"
            :max="STEADYCAM_FOV_MAX"
            :model-value="config.fpvSteadycamFov || undefined"
            :placeholder="String(STEADYCAM_FOV_PLACEHOLDER)"
            data-testid="steadycam-fov-input"
            size="small"
            class="fov-number-input"
            @change="onSteadycamFovChange"
          />
        </div>
      </el-card>

      <!-- Cache -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.cacheHeader") }}</template>
        <p class="text-body-sm config-help">
          {{ t("config.cacheHelp") }}
        </p>
        <el-form
          ref="cacheFormRef"
          :model="config"
          :rules="cacheFormRules"
          label-position="top"
          size="default"
          class="vt-validated-form"
        >
          <el-form-item :label="t('config.cacheDir')" prop="cacheDirectory">
            <div class="path-input-group">
              <el-input
                id="cache-directory"
                v-model="config.cacheDirectory"
                :placeholder="t('config.cacheDirPh')"
                data-testid="cache-directory-input"
              />
              <VtButton
                variant="secondary"
                data-testid="cache-directory-browse"
                @click="browseCacheDirectory"
              >
                {{ t("common.browse") }}
              </VtButton>
            </div>
          </el-form-item>
          <DirectoryDiskUsagePanel kind="cache" />
          <el-form-item :label="t('config.cacheSizeGb')" prop="cacheSize">
            <el-input-number
              id="cache-size"
              v-model="config.cacheSize"
              :min="30"
              :step="1"
              placeholder="30"
              data-testid="cache-size-input"
            />
          </el-form-item>
          <el-form-item
            :label="t('config.cacheExpiryDays')"
            prop="cacheExpiryDelay"
          >
            <el-input-number
              id="cache-expiry"
              v-model="config.cacheExpiryDelay"
              :min="30"
              :step="1"
              placeholder="30"
              data-testid="cache-expiry-input"
            />
          </el-form-item>
        </el-form>
        <VtAlert
          v-if="assetCacheClearError"
          variant="danger"
          :title="assetCacheClearError"
          class="config-cache-alert"
          data-testid="asset-cache-clear-error"
        />
        <VtButton
          variant="danger"
          plain
          :loading="assetCacheClearLoading"
          data-testid="asset-cache-clear-btn"
          @click="doClearAssetCache"
        >
          {{
            assetCacheClearLoading
              ? t("config.assetCacheClearRunning")
              : t("config.assetCacheClear")
          }}
        </VtButton>
        <ConfigUnityTempJunctionSection ref="unityTempSectionRef" />
      </el-card>

      <!-- Rich Presence -->
      <el-card shadow="never" class="section-card">
        <template #header>{{ t("config.otherHeader") }}</template>
        <el-checkbox
          v-model="disableRichPresence"
          data-testid="disable-rich-presence-checkbox"
        >
          {{ t("config.richPresenceOff") }}
        </el-checkbox>
      </el-card>

      <ConfigParticleLimiterSection
        ref="particleSectionRef"
        v-model:expanded="particleSectionExpanded"
      />

      <!-- Actions -->
      <div class="config-actions">
        <VtButton
          variant="primary"
          data-testid="save-config-btn"
          @click="saveConfig"
        >
          {{ t("config.save") }}
        </VtButton>
        <VtButton
          variant="danger"
          plain
          data-testid="delete-config-btn"
          @click="deleteConfig"
        >
          {{ t("config.deleteConfig") }}
        </VtButton>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from "vue";
import { useRoute } from "vue-router";
import { useI18n } from "vue-i18n";
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import DirectoryDiskUsagePanel from "../components/DirectoryDiskUsagePanel.vue";
import ConfigParticleLimiterSection from "../components/config/ConfigParticleLimiterSection.vue";
import ConfigUnityTempJunctionSection from "../components/config/ConfigUnityTempJunctionSection.vue";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import {
  VT_BUTTON_DANGER_CONFIRM_CLASS,
  VT_BUTTON_SECONDARY_CANCEL_CLASS,
} from "../components/vtButtonClasses";
import { showToast } from "../utils/showToast";
import {
  integerMinRule,
  integerRangeRule,
  optionalPathLineRule,
} from "../utils/elFormRules";
import {
  revalidateElFormField,
  validateElForms,
} from "../utils/elFormValidate";
import { useValidatedFormsA11y } from "../composables/useValidatedFormA11y";
import { normalizeResolutionDimension } from "../utils/resolutionInput";
import { formatNumericRangeHint } from "../utils/formNumericRangeHint";
import {
  VRCHAT_CAMERA_RES,
  VRCHAT_SCREENSHOT_RES,
} from "../utils/vrchatResolutionLimits";
import { App } from "../wails/app";
import type { VRChatConfigDTO } from "../wails/app";
import {
  defaultParticleSaveDto,
  emptyParticleLimiterSettings,
} from "../constants/particleLimiterDefaults";
import { AssetCacheErr } from "../utils/assetCacheErrors";

const { t } = useI18n();
const route = useRoute();

const particleSectionRef = ref<InstanceType<
  typeof ConfigParticleLimiterSection
> | null>(null);
const unityTempSectionRef = ref<InstanceType<
  typeof ConfigUnityTempJunctionSection
> | null>(null);
const particleSectionExpanded = ref(false);

const CONFIG_CAMERA_WIDTH_RANGE_HINT_ID = "config-camera-width-range-hint";
const CONFIG_CAMERA_HEIGHT_RANGE_HINT_ID = "config-camera-height-range-hint";
const CONFIG_SCREENSHOT_WIDTH_RANGE_HINT_ID =
  "config-screenshot-width-range-hint";
const CONFIG_SCREENSHOT_HEIGHT_RANGE_HINT_ID =
  "config-screenshot-height-range-hint";

const cameraWidthRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_CAMERA_RES.WIDTH_MIN,
    VRCHAT_CAMERA_RES.WIDTH_MAX,
  ),
);
const cameraHeightRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_CAMERA_RES.HEIGHT_MIN,
    VRCHAT_CAMERA_RES.HEIGHT_MAX,
  ),
);
const screenshotWidthRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_SCREENSHOT_RES.WIDTH_MIN,
    VRCHAT_SCREENSHOT_RES.WIDTH_MAX,
  ),
);
const screenshotHeightRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_SCREENSHOT_RES.HEIGHT_MIN,
    VRCHAT_SCREENSHOT_RES.HEIGHT_MAX,
  ),
);

type ResolutionPreset = "HD" | "FHD" | "WQHD" | "4K" | "8K" | "custom";

interface PresetResolution {
  width: number;
  height: number;
}

const CAMERA_PRESETS: Record<string, PresetResolution> = {
  HD: { width: 1280, height: 720 },
  FHD: { width: 1920, height: 1080 },
  WQHD: { width: 2560, height: 1440 },
  "4K": { width: 3840, height: 2160 },
  "8K": { width: 7680, height: 4320 },
};

const SCREENSHOT_PRESETS: Record<string, PresetResolution> = {
  HD: { width: 1280, height: 720 },
  FHD: { width: 1920, height: 1080 },
  WQHD: { width: 2560, height: 1440 },
  "4K": { width: 3840, height: 2160 },
};

const configExists = ref(false);
const editing = ref(false);
const saveError = ref("");
const saveSuccess = ref(false);
const assetCacheClearError = ref("");
const assetCacheClearLoading = ref(false);
let clearGeneration = 0;

const CACHE_MIN = 30;
const photoFormRef = ref<FormInstance>();
const cacheFormRef = ref<FormInstance>();
const cameraResolutionFormRef = ref<FormInstance>();
const screenshotResolutionFormRef = ref<FormInstance>();
const particleFormRef = computed(() => particleSectionRef.value?.getFormRef());
useValidatedFormsA11y([
  cameraResolutionFormRef,
  screenshotResolutionFormRef,
  photoFormRef,
  cacheFormRef,
  particleFormRef,
]);
const photoFormRules = computed<FormRules>(() => ({
  pictureOutputFolder: [optionalPathLineRule(t)],
}));
const cacheFormRules = computed<FormRules>(() => ({
  cacheDirectory: [optionalPathLineRule(t)],
  cacheSize: [integerMinRule(CACHE_MIN, t)],
  cacheExpiryDelay: [integerMinRule(CACHE_MIN, t)],
}));
const cameraResolutionFormRules = computed<FormRules>(() => {
  if (cameraPreset.value !== "custom") return {};
  return {
    cameraResWidth: [
      integerRangeRule(
        VRCHAT_CAMERA_RES.WIDTH_MIN,
        VRCHAT_CAMERA_RES.WIDTH_MAX,
        t,
      ),
    ],
    cameraResHeight: [
      integerRangeRule(
        VRCHAT_CAMERA_RES.HEIGHT_MIN,
        VRCHAT_CAMERA_RES.HEIGHT_MAX,
        t,
      ),
    ],
  };
});
const screenshotResolutionFormRules = computed<FormRules>(() => {
  if (screenshotPreset.value !== "custom") return {};
  return {
    screenshotResWidth: [
      integerRangeRule(
        VRCHAT_SCREENSHOT_RES.WIDTH_MIN,
        VRCHAT_SCREENSHOT_RES.WIDTH_MAX,
        t,
      ),
    ],
    screenshotResHeight: [
      integerRangeRule(
        VRCHAT_SCREENSHOT_RES.HEIGHT_MIN,
        VRCHAT_SCREENSHOT_RES.HEIGHT_MAX,
        t,
      ),
    ],
  };
});
const STEADYCAM_FOV_MIN = 30;
const STEADYCAM_FOV_MAX = 100;
const STEADYCAM_FOV_PLACEHOLDER = 50;

function blankVRChatConfig(): VRChatConfigDTO {
  return {
    cameraResWidth: 0,
    cameraResHeight: 0,
    screenshotResWidth: 0,
    screenshotResHeight: 0,
    pictureOutputFolder: "",
    pictureOutputSplitByDate: undefined,
    fpvSteadycamFov: 0,
    cacheDirectory: "",
    cacheSize: CACHE_MIN,
    cacheExpiryDelay: CACHE_MIN,
    disableRichPresence: undefined,
    particleLimiter: emptyParticleLimiterSettings(),
    particleSave: defaultParticleSaveDto(),
  };
}

const config = ref<VRChatConfigDTO>(blankVRChatConfig());

const cameraPreset = ref<ResolutionPreset>("custom");
const screenshotPreset = ref<ResolutionPreset>("custom");
const pictureOutputSplitByDate = ref(true);
const disableRichPresence = ref(false);

function detectPreset(
  width: number,
  height: number,
  presets: Record<string, PresetResolution>,
): ResolutionPreset {
  for (const [key, val] of Object.entries(presets)) {
    if (val.width === width && val.height === height) {
      return key as ResolutionPreset;
    }
  }
  return "custom";
}

function syncFromConfig(cfg: VRChatConfigDTO) {
  const fpvFov = cfg.fpvSteadycamFov;
  const fpvFovNorm =
    fpvFov >= STEADYCAM_FOV_MIN && fpvFov <= STEADYCAM_FOV_MAX ? fpvFov : 0;

  config.value = {
    ...cfg,
    fpvSteadycamFov: fpvFovNorm,
    cacheSize: cfg.cacheSize < CACHE_MIN ? CACHE_MIN : cfg.cacheSize,
    cacheExpiryDelay:
      cfg.cacheExpiryDelay < CACHE_MIN ? CACHE_MIN : cfg.cacheExpiryDelay,
  };
  cameraPreset.value = detectPreset(
    cfg.cameraResWidth,
    cfg.cameraResHeight,
    CAMERA_PRESETS,
  );
  screenshotPreset.value = detectPreset(
    cfg.screenshotResWidth,
    cfg.screenshotResHeight,
    SCREENSHOT_PRESETS,
  );
  pictureOutputSplitByDate.value = cfg.pictureOutputSplitByDate ?? true;
  disableRichPresence.value = cfg.disableRichPresence ?? false;
  particleSectionRef.value?.syncFromSettings(
    cfg.particleLimiter ?? {
      configExists: true,
      limiterEnabled: { value: false, isSet: false, default: false },
      fields: [],
    },
  );
}

function onCameraResWidthChange(value: number | undefined) {
  config.value.cameraResWidth = normalizeResolutionDimension(value);
  revalidateElFormField(cameraResolutionFormRef.value, "cameraResWidth");
}

function onCameraResHeightChange(value: number | undefined) {
  config.value.cameraResHeight = normalizeResolutionDimension(value);
  revalidateElFormField(cameraResolutionFormRef.value, "cameraResHeight");
}

function onScreenshotResWidthChange(value: number | undefined) {
  config.value.screenshotResWidth = normalizeResolutionDimension(value);
  revalidateElFormField(
    screenshotResolutionFormRef.value,
    "screenshotResWidth",
  );
}

function onScreenshotResHeightChange(value: number | undefined) {
  config.value.screenshotResHeight = normalizeResolutionDimension(value);
  revalidateElFormField(
    screenshotResolutionFormRef.value,
    "screenshotResHeight",
  );
}

function applyCameraPreset() {
  const preset = CAMERA_PRESETS[cameraPreset.value];
  if (preset) {
    config.value.cameraResWidth = preset.width;
    config.value.cameraResHeight = preset.height;
  }
  void nextTick(() => {
    cameraResolutionFormRef.value?.clearValidate([
      "cameraResWidth",
      "cameraResHeight",
    ]);
  });
}

function applyScreenshotPreset() {
  const preset = SCREENSHOT_PRESETS[screenshotPreset.value];
  if (preset) {
    config.value.screenshotResWidth = preset.width;
    config.value.screenshotResHeight = preset.height;
  }
  void nextTick(() => {
    screenshotResolutionFormRef.value?.clearValidate([
      "screenshotResWidth",
      "screenshotResHeight",
    ]);
  });
}

function clampCacheNumeric(n: number | undefined, min: number): number {
  if (typeof n !== "number" || !Number.isFinite(n)) {
    return min;
  }
  return Math.max(min, n);
}

const steadycamFovSliderValue = computed(() => {
  const v = config.value.fpvSteadycamFov;
  if (v === 0) return STEADYCAM_FOV_PLACEHOLDER;
  return Math.max(STEADYCAM_FOV_MIN, Math.min(STEADYCAM_FOV_MAX, v));
});

function onSteadycamFovSliderInput(val: number | number[]) {
  const n = Array.isArray(val) ? val[0] : val;
  if (typeof n !== "number") return;
  config.value.fpvSteadycamFov = Math.round(n);
}

function onSteadycamFovChange(val: number | undefined) {
  if (val === undefined || val === null) {
    config.value.fpvSteadycamFov = 0;
    return;
  }
  config.value.fpvSteadycamFov = Math.round(val);
}

onMounted(async () => {
  if (route.hash === "#config-particle-limiter") {
    particleSectionExpanded.value = true;
  }
  configExists.value = await App.vrchatConfigExists();
  if (configExists.value) {
    try {
      const cfg = await App.getVRChatConfig();
      editing.value = true;
      await nextTick();
      syncFromConfig(cfg);
    } catch {
      configExists.value = false;
    }
  }
});

async function createConfig() {
  saveError.value = "";
  try {
    await App.saveVRChatConfig({
      ...config.value,
      pictureOutputSplitByDate: pictureOutputSplitByDate.value,
      disableRichPresence: disableRichPresence.value,
      particleSave: defaultParticleSaveDto(),
    });
    configExists.value = true;
    editing.value = true;
    const cfg = await App.getVRChatConfig();
    syncFromConfig(cfg);
  } catch (e) {
    saveError.value = e instanceof Error ? e.message : t("config.errCreate");
  }
}

async function saveConfig() {
  saveError.value = "";
  saveSuccess.value = false;
  const forms = [
    cameraResolutionFormRef.value,
    screenshotResolutionFormRef.value,
    photoFormRef.value,
    cacheFormRef.value,
    particleSectionRef.value?.getFormRef(),
  ];
  if (!(await validateElForms(forms))) {
    return;
  }
  const cacheSize = clampCacheNumeric(config.value.cacheSize, CACHE_MIN);
  const cacheExpiryDelay = clampCacheNumeric(
    config.value.cacheExpiryDelay,
    CACHE_MIN,
  );
  const dto: VRChatConfigDTO = {
    ...config.value,
    cacheSize,
    cacheExpiryDelay,
    pictureOutputSplitByDate: pictureOutputSplitByDate.value,
    disableRichPresence: disableRichPresence.value,
    particleSave:
      particleSectionRef.value?.buildSaveDto() ?? defaultParticleSaveDto(),
  };
  try {
    await App.saveVRChatConfig(dto);
    const refreshed = await App.getVRChatConfig();
    syncFromConfig(refreshed);
    await unityTempSectionRef.value?.refreshStatus();
    saveSuccess.value = true;
    setTimeout(() => {
      saveSuccess.value = false;
    }, 3000);
  } catch (e) {
    saveError.value = e instanceof Error ? e.message : t("config.errSave");
  }
}

async function browsePictureOutputFolder() {
  const dir = await App.openDirectoryDialog(
    t("config.browsePhotoFolder"),
    config.value.pictureOutputFolder || "",
  );
  if (dir) {
    config.value.pictureOutputFolder = dir;
  }
}

async function browseCacheDirectory() {
  const dir = await App.openDirectoryDialog(
    t("config.browseCacheDir"),
    config.value.cacheDirectory || "",
  );
  if (dir) {
    config.value.cacheDirectory = dir;
  }
}

async function deleteConfig() {
  try {
    await ElMessageBox.confirm(t("config.deleteConfirm"), t("common.confirm"), {
      confirmButtonText: t("common.delete"),
      cancelButtonText: t("common.cancel"),
      type: "warning",
      confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
      cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
    });
  } catch {
    return;
  }
  saveError.value = "";
  saveSuccess.value = false;
  try {
    await App.deleteVRChatConfig();
    configExists.value = false;
    editing.value = false;
    config.value = blankVRChatConfig();
  } catch (e) {
    saveError.value = e instanceof Error ? e.message : t("config.errDelete");
  }
}

function classifyAssetCacheClearError(e: unknown): string {
  // Match Go MsgAssetCache* / AssetCacheErr (exact). Unknown → generic; never show raw paths.
  const msg =
    e instanceof Error
      ? e.message
      : typeof e === "string"
        ? e
        : e && typeof e === "object" && "message" in e
          ? String((e as { message: unknown }).message)
          : "";
  switch (msg) {
    case AssetCacheErr.VRCHAT_RUNNING:
      return t("config.assetCacheClearErrRunning");
    case AssetCacheErr.VOLUME_ROOT:
      return t("config.assetCacheClearErrVolumeRoot");
    case AssetCacheErr.EQUALS_PICTURE_FOLDER:
      return t("config.assetCacheClearErrPictureFolder");
    case AssetCacheErr.EQUALS_VRCHAT_DATA_DIR:
      return t("config.assetCacheClearErrDataDir");
    case AssetCacheErr.PATH_MISSING:
      return t("config.assetCacheClearErrMissing");
    case AssetCacheErr.NOT_DIRECTORY:
      return t("config.assetCacheClearErrNotDir");
    case AssetCacheErr.EMPTY_PATH:
    case AssetCacheErr.REMOVE_FAILED:
    case AssetCacheErr.FAILED:
      return t("config.assetCacheClearErrGeneric");
    default:
      return t("config.assetCacheClearErrGeneric");
  }
}

async function doClearAssetCache() {
  assetCacheClearError.value = "";
  let resolvedPath: string;
  try {
    resolvedPath = await App.resolveVRChatAssetCachePath();
  } catch (e) {
    assetCacheClearError.value = classifyAssetCacheClearError(e);
    return;
  }
  try {
    await ElMessageBox.confirm(
      t("config.assetCacheClearConfirm", { path: resolvedPath }),
      t("common.confirm"),
      {
        confirmButtonText: t("common.execute"),
        cancelButtonText: t("common.cancel"),
        type: "warning",
        confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
        cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
      },
    );
  } catch {
    return;
  }
  const gen = ++clearGeneration;
  assetCacheClearLoading.value = true;
  try {
    const n = await App.clearVRChatAssetCache();
    if (gen !== clearGeneration) return;
    showToast.success(t("config.assetCacheClearDone", { n: String(n ?? 0) }));
  } catch (e) {
    if (gen !== clearGeneration) return;
    assetCacheClearError.value = classifyAssetCacheClearError(e);
  } finally {
    if (gen === clearGeneration) {
      assetCacheClearLoading.value = false;
    }
  }
}

onBeforeUnmount(() => {
  clearGeneration += 1;
});
</script>

<style scoped>
.config-intro {
  display: block;
  margin: 0 0 var(--space-section);
  color: var(--color-text-secondary);
}

.config-not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--space-section);
}

.config-not-found-text {
  margin: 0;
  color: var(--color-text-secondary);
}

.config-create-btn {
  margin-top: var(--space-block);
}

.config-alert {
  margin-bottom: var(--space-block);
}

.config-help {
  margin: 0 0 var(--space-form-field);
  color: var(--color-text-secondary);
}

.resolution-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.resolution-presets {
  flex-wrap: wrap;
  gap: var(--space-inline-tight);
}

.config-resolution-form-item :deep(.el-form-item__content) {
  line-height: normal;
}

.vt-config-resolution-form > .resolution-section {
  margin-bottom: 0;
}

.resolution-number-input {
  width: 120px;
}

.resolution-sep {
  color: var(--color-text-secondary);
}

.path-input-group {
  display: flex;
  gap: var(--space-action-group);
  width: 100%;
  max-width: 480px;
}

.path-input-group :deep(.el-input) {
  flex: 1;
  min-width: 0;
}

.fov-row {
  display: flex;
  align-items: center;
  gap: var(--space-block);
}

.fov-slider {
  flex: 1;
  max-width: 240px;
}

.fov-number-input {
  width: 100px;
}

.config-cache-alert {
  margin: var(--space-form-field) 0;
}

.config-actions {
  display: flex;
  gap: var(--space-form-field);
  margin-top: var(--space-action-group);
}
</style>
