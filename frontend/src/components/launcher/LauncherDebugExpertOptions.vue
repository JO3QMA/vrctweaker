<template>
  <div class="launch-args-advanced">
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.enableDebugGui"
        data-testid="enable-debug-gui-checkbox"
      >
        {{ t("launcher.debugGui") }}
      </el-checkbox>
    </div>
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.enableSDKLogLevels"
        data-testid="enable-sdk-log-levels-checkbox"
      >
        {{ t("launcher.sdkLog") }}
      </el-checkbox>
    </div>
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.enableUdonDebugLogging"
        data-testid="enable-udon-debug-logging-checkbox"
      >
        {{ t("launcher.udonDebug") }}
      </el-checkbox>
    </div>
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.watchWorlds"
        data-testid="watch-worlds-checkbox"
      >
        {{ t("launcher.watchWorlds") }}
      </el-checkbox>
    </div>
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.watchAvatars"
        data-testid="watch-avatars-checkbox"
      >
        {{ t("launcher.watchAvatars") }}
      </el-checkbox>
    </div>
    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.enforceWorldServerChecks"
        data-testid="enforce-world-server-checks-checkbox"
      >
        {{ t("launcher.enforceWorldServer") }}
      </el-checkbox>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.midi"
        data-testid="midi-enabled-checkbox"
        @change="emit('midiEnabledChange')"
      >
        {{ t("launcher.midi") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.midi" class="sub-options">
      <el-form-item prop="midi" class="nested-form-item">
        <el-input
          v-model="launcherFormModel.midi"
          :placeholder="t('launcher.midiPh')"
          data-testid="midi-input"
          size="small"
          style="max-width: 240px"
        />
      </el-form-item>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.ignoreTrackers"
        data-testid="ignore-trackers-enabled-checkbox"
        @change="emit('ignoreTrackersEnabledChange')"
      >
        {{ t("launcher.ignoreTrackers") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.ignoreTrackers" class="sub-options">
      <el-form-item prop="ignoreTrackers" class="nested-form-item">
        <el-input
          v-model="launcherFormModel.ignoreTrackers"
          placeholder="serial1,serial2"
          data-testid="ignore-trackers-input"
          size="small"
          style="max-width: 240px"
        />
      </el-form-item>
    </div>

    <el-form-item :label="t('launcher.videoDecoding')" class="nested-form-item">
      <el-radio-group
        v-model="launchArgs.videoDecoding"
        :aria-label="t('launcher.videoDecoding')"
        size="small"
      >
        <el-radio-button value="" data-testid="video-decoding-default">{{
          t("launcher.videoDecDefault")
        }}</el-radio-button>
        <el-radio-button
          value="software"
          data-testid="video-decoding-software"
          >{{ t("launcher.videoDecSoftware") }}</el-radio-button
        >
        <el-radio-button
          value="hardware"
          data-testid="video-decoding-hardware"
          >{{ t("launcher.videoDecHardware") }}</el-radio-button
        >
      </el-radio-group>
    </el-form-item>

    <div class="arg-row">
      <el-checkbox
        v-model="launchArgs.disableAMDStutterWorkaround"
        data-testid="disable-amd-stutter-workaround-checkbox"
      >
        {{ t("launcher.disableAmdStutter") }}
      </el-checkbox>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.osc"
        data-testid="osc-enabled-checkbox"
        @change="emit('oscEnabledChange')"
      >
        {{ t("launcher.osc") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.osc" class="sub-options">
      <el-form-item prop="osc" class="nested-form-item">
        <el-input
          v-model="launcherFormModel.osc"
          :placeholder="t('launcher.oscPh')"
          data-testid="osc-input"
          size="small"
          style="max-width: 240px"
        />
      </el-form-item>
    </div>

    <div class="arg-row">
      <el-checkbox
        v-model="valueOptionsEnabled.affinity"
        data-testid="affinity-enabled-checkbox"
        @change="emit('affinityEnabledChange')"
      >
        {{ t("launcher.affinity") }}
      </el-checkbox>
    </div>
    <div v-if="valueOptionsEnabled.affinity" class="sub-options">
      <LauncherAffinityEditor :key="profileKey" v-model="launchArgs.affinity" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import type { LaunchArgsParsedDTO } from "../../wails/app";
import type { ValueOptionsEnabled } from "../../utils/launcherProfileEdits";
import LauncherAffinityEditor from "./LauncherAffinityEditor.vue";

/**
 * 「デバッグ・上級」ブロック（デバッグ・監視フラグ、MIDI、無視トラッカー、動画デコーディング、OSC、アフィニティ）。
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

/** 選択中プロファイルを表すキー。切り替えたときにアフィニティエディタを作り直すために使う。 */
defineProps<{
  profileKey: string;
}>();

const emit = defineEmits<{
  midiEnabledChange: [];
  ignoreTrackersEnabledChange: [];
  oscEnabledChange: [];
  affinityEnabledChange: [];
}>();

const { t } = useI18n();
</script>

<style scoped src="./launcherOptionRows.css"></style>
