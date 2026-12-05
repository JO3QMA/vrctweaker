<template>
  <div class="launch-args-advanced">
    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.customArmRatio"
        data-testid="custom-arm-ratio-enabled-checkbox"
        @change="emit('customArmRatioEnabledChange')"
      >
        {{ t("launcher.customArmRatio") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.customArmRatio" class="sub-options">
      <el-input-number
        v-model="launchArgs.customArmRatio"
        :min="0.0001"
        :step="0.0001"
        :precision="4"
        data-testid="custom-arm-ratio-input"
        size="small"
        controls-position="right"
      />
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.disableShoulderTracking"
        data-testid="disable-shoulder-tracking-checkbox"
      >
        {{ t("launcher.disableShoulderTracking") }}
      </el-checkbox>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.enableIkDebugLogging"
        data-testid="enable-ik-debug-logging-checkbox"
      >
        {{ t("launcher.enableIkDebugLogging") }}
      </el-checkbox>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.calibrationRange"
        data-testid="calibration-range-enabled-checkbox"
        @change="emit('calibrationRangeEnabledChange')"
      >
        {{ t("launcher.calibrationRange") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.calibrationRange" class="sub-options">
      <el-input-number
        v-model="launchArgs.calibrationRange"
        :min="0.0001"
        :step="0.1"
        :precision="2"
        data-testid="calibration-range-input"
        size="small"
        controls-position="right"
      />
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.freezeTrackingOnDisconnect"
        data-testid="freeze-tracking-on-disconnect-checkbox"
      >
        {{ t("launcher.freezeTrackingOnDisconnect") }}
      </el-checkbox>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { LaunchArgsParsedDTO } from "../../wails/app";
import type { ValueOptionsEnabled } from "../../utils/launcherProfileEdits";

/**
 * 「IK 2.0」ブロック（IK 2.0 launch options の 5 本）。
 * 親が保持する編集状態のスライスを受け取り、フィールドをその場で更新する。
 * 有効チェックの変更は、初期値の設定などを親で行えるよう変更イベントとして通知する。
 */
const launchArgs = defineModel<LaunchArgsParsedDTO>("launchArgs", {
  required: true,
});
const valueOptionsEnabled = defineModel<ValueOptionsEnabled>(
  "valueOptionsEnabled",
  { required: true },
);

const emit = defineEmits<{
  customArmRatioEnabledChange: [];
  calibrationRangeEnabledChange: [];
}>();

const { t } = useI18n();
</script>

<style scoped src="./launcherOptionRows.css"></style>
