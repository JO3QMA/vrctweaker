<template>
  <div class="arg-row">
    <el-checkbox
      v-model="valueOptionsEnabled.resolution"
      data-testid="resolution-enabled-checkbox"
      @change="emit('enabledChange')"
    >
      {{ t("launcher.resolutionHint") }}
    </el-checkbox>
  </div>
  <div v-if="valueOptionsEnabled.resolution" class="sub-options">
    <el-form-item :label="t('launcher.preset')" class="nested-form-item">
      <el-radio-group
        v-model="resolutionPreset"
        :aria-label="t('launcher.preset')"
        size="small"
        @change="emit('presetChange')"
      >
        <el-radio-button value="HD" data-testid="resolution-preset-hd"
          >HD</el-radio-button
        >
        <el-radio-button value="FHD" data-testid="resolution-preset-fhd"
          >FHD</el-radio-button
        >
        <el-radio-button value="WQHD" data-testid="resolution-preset-wqhd"
          >WQHD</el-radio-button
        >
        <el-radio-button value="4K" data-testid="resolution-preset-4k"
          >4K</el-radio-button
        >
        <el-radio-button
          value="custom"
          data-testid="resolution-preset-custom"
          >{{ t("launcher.manual") }}</el-radio-button
        >
      </el-radio-group>
    </el-form-item>
    <div class="resolution-fields">
      <div class="resolution-input-row">
        <el-form-item
          prop="screenWidth"
          class="resolution-form-item vt-form-item-with-range-hint"
        >
          <el-input-number
            v-model="launcherFormModel.screenWidth"
            :min="VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MIN"
            :max="VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MAX"
            :precision="0"
            :step="1"
            :validate-event="false"
            :disabled="resolutionPreset !== 'custom'"
            data-testid="screen-width-input"
            size="small"
            :placeholder="t('launcher.widthPh')"
            class="resolution-number-input"
            @change="emit('widthChange', $event)"
          />
          <p
            v-if="resolutionPreset === 'custom'"
            :id="LAUNCHER_SCREEN_WIDTH_RANGE_HINT_ID"
            class="form-field-range-hint"
            data-testid="screen-width-range-hint"
          >
            {{ launcherScreenWidthRangeHint }}
          </p>
        </el-form-item>
        <span class="resolution-sep">×</span>
        <el-form-item
          prop="screenHeight"
          class="resolution-form-item vt-form-item-with-range-hint"
        >
          <el-input-number
            v-model="launcherFormModel.screenHeight"
            :min="VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MIN"
            :max="VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MAX"
            :precision="0"
            :step="1"
            :validate-event="false"
            :disabled="resolutionPreset !== 'custom'"
            data-testid="screen-height-input"
            size="small"
            :placeholder="t('launcher.heightPh')"
            class="resolution-number-input"
            @change="emit('heightChange', $event)"
          />
          <p
            v-if="resolutionPreset === 'custom'"
            :id="LAUNCHER_SCREEN_HEIGHT_RANGE_HINT_ID"
            class="form-field-range-hint"
            data-testid="screen-height-range-hint"
          >
            {{ launcherScreenHeightRangeHint }}
          </p>
        </el-form-item>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import { formatNumericRangeHint } from "../../utils/formNumericRangeHint";
import type { ValueOptionsEnabled } from "../../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../../utils/launcherResolutionPresets";
import { VRCHAT_LAUNCHER_SCREEN_RES } from "../../utils/vrchatResolutionLimits";

/**
 * 解像度オプション（プリセット選択 + 手動設定）。
 * 幅・高さは検証の対象なので保存用の launchArgs ではなくフォームモデルにバインドする。
 * 有効チェック・プリセット・幅・高さの変更は、初期値の設定などを親で行えるよう変更イベントとして通知する。
 */
const valueOptionsEnabled = defineModel<ValueOptionsEnabled>(
  "valueOptionsEnabled",
  { required: true },
);
const launcherFormModel = defineModel<LauncherFormModel>("launcherFormModel", {
  required: true,
});
const resolutionPreset = defineModel<ResolutionPreset>("resolutionPreset", {
  required: true,
});

const emit = defineEmits<{
  enabledChange: [];
  presetChange: [];
  widthChange: [value: number | undefined];
  heightChange: [value: number | undefined];
}>();

const { t } = useI18n();

const LAUNCHER_SCREEN_WIDTH_RANGE_HINT_ID = "launcher-screen-width-range-hint";
const LAUNCHER_SCREEN_HEIGHT_RANGE_HINT_ID =
  "launcher-screen-height-range-hint";

const launcherScreenWidthRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MIN,
    VRCHAT_LAUNCHER_SCREEN_RES.WIDTH_MAX,
  ),
);
const launcherScreenHeightRangeHint = computed(() =>
  formatNumericRangeHint(
    t,
    VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MIN,
    VRCHAT_LAUNCHER_SCREEN_RES.HEIGHT_MAX,
  ),
);
</script>

<style scoped src="./launcherOptionRows.css"></style>
<style scoped>
.resolution-fields {
  /* layout: global style.css */
}

.vt-validated-form .resolution-fields .el-form-item.resolution-form-item {
  margin-bottom: 0;
}

.resolution-form-item .el-form-item__content {
  line-height: normal;
}

.resolution-number-input {
  width: 120px;
  max-width: 100%;
}

.resolution-sep {
  color: var(--color-text-secondary);
}
</style>
