<template>
  <div class="launch-args-advanced">
    <LauncherResolutionOption
      v-model:value-options-enabled="valueOptionsEnabled"
      v-model:launcher-form-model="launcherFormModel"
      v-model:resolution-preset="resolutionPreset"
      @enabled-change="emit('resolutionEnabledChange')"
      @preset-change="emit('resolutionPresetChange')"
      @width-change="emit('screenWidthChange', $event)"
      @height-change="emit('screenHeightChange', $event)"
    />

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.monitor"
        data-testid="monitor-enabled-checkbox"
        @change="emit('monitorEnabledChange')"
      >
        {{ t("launcher.monitorHint") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.monitor" class="sub-options">
      <el-form-item prop="monitor" class="nested-form-item">
        <el-input-number
          v-model="launcherFormModel.monitor"
          :min="1"
          :precision="0"
          :step="1"
          data-testid="monitor-input"
          size="small"
          :placeholder="t('launcher.monitorPh')"
          style="width: 120px"
        />
      </el-form-item>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.fps"
        data-testid="fps-enabled-checkbox"
        @change="emit('fpsEnabledChange')"
      >
        {{ t("launcher.fpsHint") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.fps" class="sub-options">
      <el-form-item prop="fps" class="nested-form-item">
        <el-input-number
          v-model="launcherFormModel.fps"
          :min="1"
          :precision="0"
          :step="1"
          data-testid="fps-input"
          size="small"
          placeholder="90"
          style="width: 120px"
        />
      </el-form-item>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.skipRegistry"
        data-testid="skip-registry-checkbox"
      >
        {{ t("launcher.skipRegistry") }}
      </el-checkbox>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.processPriority"
        data-testid="process-priority-enabled-checkbox"
        @change="emit('processPriorityEnabledChange')"
      >
        {{ t("launcher.processPriority") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.processPriority" class="sub-options">
      <el-input-number
        v-model="launchArgs.processPriority"
        :min="-2"
        :max="2"
        data-testid="process-priority-input"
        size="small"
        placeholder="-2～2"
        style="width: 120px"
      />
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.mainThreadPriority"
        data-testid="main-thread-priority-enabled-checkbox"
        @change="emit('mainThreadPriorityEnabledChange')"
      >
        {{ t("launcher.mainThreadPriority") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.mainThreadPriority" class="sub-options">
      <el-input-number
        v-model="launchArgs.mainThreadPriority"
        :min="-2"
        :max="2"
        data-testid="main-thread-priority-input"
        size="small"
        placeholder="-2～2"
        style="width: 120px"
      />
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.profile"
        data-testid="profile-enabled-checkbox"
        @change="emit('profileEnabledChange')"
      >
        {{ t("launcher.profileHint") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.profile" class="sub-options">
      <el-input-number
        v-model="launchArgs.profile"
        :min="0"
        data-testid="profile-input"
        size="small"
        :placeholder="t('launcher.profilePh')"
        style="width: 120px"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import type { LaunchArgsParsedDTO } from "../../wails/app";
import type { ValueOptionsEnabled } from "../../utils/launcherProfileEdits";
import type { ResolutionPreset } from "../../utils/launcherResolutionPresets";
import LauncherResolutionOption from "./LauncherResolutionOption.vue";

/**
 * 「表示・性能」ブロック（解像度・モニター・FPS・レジストリ登録スキップ・優先度・VRChat profile slot）。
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
const launcherFormModel = defineModel<LauncherFormModel>("launcherFormModel", {
  required: true,
});
const resolutionPreset = defineModel<ResolutionPreset>("resolutionPreset", {
  required: true,
});

const emit = defineEmits<{
  resolutionEnabledChange: [];
  resolutionPresetChange: [];
  screenWidthChange: [value: number | undefined];
  screenHeightChange: [value: number | undefined];
  monitorEnabledChange: [];
  fpsEnabledChange: [];
  processPriorityEnabledChange: [];
  mainThreadPriorityEnabledChange: [];
  profileEnabledChange: [];
}>();

const { t } = useI18n();
</script>

<style scoped src="./launcherOptionRows.css"></style>
