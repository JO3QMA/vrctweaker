<template>
  <div class="arg-row">
    <el-checkbox v-model="launchArgs.noVr" data-testid="no-vr-checkbox">
      {{ t("launcher.desktopMode") }}
    </el-checkbox>
  </div>

  <el-form-item :label="t('launcher.screenMode')" class="nested-form-item">
    <el-radio-group
      v-model="launchArgs.screenMode"
      :aria-label="t('launcher.screenMode')"
      size="default"
    >
      <el-radio-button
        value="fullscreen"
        data-testid="screen-mode-fullscreen"
        >{{ t("launcher.screenModeFullscreen") }}</el-radio-button
      >
      <el-radio-button value="windowed" data-testid="screen-mode-windowed">{{
        t("launcher.screenModeWindowed")
      }}</el-radio-button>
      <el-radio-button
        value="popupwindow"
        data-testid="screen-mode-popupwindow"
        >{{ t("launcher.screenModePopup") }}</el-radio-button
      >
    </el-radio-group>
  </el-form-item>

  <el-form-item :label="t('launcher.customArgs')" prop="custom">
    <el-input
      v-model="launcherFormModel.custom"
      placeholder="-batchmode"
      data-testid="custom-args-input"
    />
  </el-form-item>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import type { LaunchArgsParsedDTO } from "../../wails/app";

/**
 * Primary launch options（常時表示）。
 * 親が保持する編集状態のスライスを受け取り、フィールドをその場で更新する。
 * 外側の el-form（LauncherView）が検証を担うため、el-form-item の prop はそのまま使う。
 */
const launchArgs = defineModel<LaunchArgsParsedDTO>("launchArgs", {
  required: true,
});
const launcherFormModel = defineModel<LauncherFormModel>("launcherFormModel", {
  required: true,
});

const { t } = useI18n();
</script>

<style scoped src="./launcherOptionRows.css"></style>
