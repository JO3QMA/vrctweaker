<template>
  <div class="launcher-view route-scroll-root">
    <h1 class="page-title">{{ t("routes.launcher") }}</h1>
    <div class="launcher-layout" :class="{ 'sidebar-collapsed': !sidebarOpen }">
      <LauncherProfileSidebar
        :profiles="profiles"
        :selected-id="selected?.id ?? null"
        :dirty-profile-id="dirtyProfileId"
        :open="sidebarOpen"
        @toggle="toggleSidebar"
        @select="requestSelect"
        @add-new="requestAddNew"
      />

      <div v-if="selected" class="profile-editor">
        <LauncherEditorToolbar
          :is-dirty="isDirty"
          @launch="launch"
          @save="save"
          @duplicate="requestDuplicate"
          @delete="confirmDelete"
        />

        <el-form
          ref="launcherFormRef"
          :model="launcherFormModel"
          :rules="launcherFormRules"
          label-position="top"
          size="default"
          class="vt-validated-form"
        >
          <el-form-item :label="t('launcher.profileName')" prop="name">
            <el-input v-model="launcherFormModel.name" />
          </el-form-item>

          <el-form-item>
            <el-checkbox v-model="selected.isDefault">
              {{ t("launcher.setAsDefault") }}
            </el-checkbox>
          </el-form-item>

          <el-form-item :label="t('launcher.launchArgs')">
            <div class="launch-args-gui">
              <LauncherPrimaryLaunchOptions
                v-model:launch-args="launchArgs"
                v-model:launcher-form-model="launcherFormModel"
              />

              <el-collapse
                v-model="advancedCollapseActive"
                class="args-collapse vt-collapse-panel"
              >
                <el-collapse-item
                  :title="t('launcher.allOptions')"
                  name="advanced"
                >
                  <div class="advanced-section">
                    <h3 class="advanced-section-title">
                      {{ t("launcher.advancedDisplayPerformance") }}
                    </h3>
                    <LauncherDisplayPerformanceOptions
                      v-model:launch-args="launchArgs"
                      v-model:value-options-enabled="valueOptionsEnabled"
                      v-model:launcher-form-model="launcherFormModel"
                      v-model:resolution-preset="resolutionPreset"
                      @resolution-enabled-change="onResolutionEnabledChange"
                      @resolution-preset-change="applyResolutionPreset"
                      @screen-width-change="onScreenWidthChange"
                      @screen-height-change="onScreenHeightChange"
                      @monitor-enabled-change="onMonitorEnabledChange"
                      @fps-enabled-change="onFpsEnabledChange"
                      @process-priority-enabled-change="
                        onProcessPriorityEnabledChange
                      "
                      @main-thread-priority-enabled-change="
                        onMainThreadPriorityEnabledChange
                      "
                      @profile-enabled-change="onProfileEnabledChange"
                    />
                    <h3
                      class="advanced-section-title"
                      data-testid="advanced-debug-section"
                    >
                      {{ t("launcher.advancedDebugExpert") }}
                    </h3>
                    <LauncherDebugExpertOptions
                      v-model:launch-args="launchArgs"
                      v-model:value-options-enabled="valueOptionsEnabled"
                      v-model:launcher-form-model="launcherFormModel"
                      :profile-key="selected?.id ?? 'none'"
                      @midi-enabled-change="onMidiEnabledChange"
                      @ignore-trackers-enabled-change="
                        onIgnoreTrackersEnabledChange
                      "
                      @osc-enabled-change="onOscEnabledChange"
                      @affinity-enabled-change="onAffinityEnabledChange"
                    />
                    <h3
                      class="advanced-section-title"
                      data-testid="advanced-ik-section"
                    >
                      {{ t("launcher.advancedIk20") }}
                    </h3>
                    <LauncherIk20Options
                      v-model:launch-args="launchArgs"
                      v-model:value-options-enabled="valueOptionsEnabled"
                      @custom-arm-ratio-enabled-change="
                        onCustomArmRatioEnabledChange
                      "
                      @calibration-range-enabled-change="
                        onCalibrationRangeEnabledChange
                      "
                    />
                    <h3
                      class="advanced-section-title"
                      data-testid="advanced-join-world-section"
                    >
                      {{ t("launcher.joinWorldSection") }}
                    </h3>
                    <LauncherJoinWorldSection
                      v-model:launch-args="launchArgs"
                      v-model:launcher-form-model="launcherFormModel"
                      :form-ref="launcherFormRef"
                    />
                  </div>
                </el-collapse-item>
              </el-collapse>
            </div>
          </el-form-item>
        </el-form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { FormInstance } from "element-plus";
import LauncherDebugExpertOptions from "../components/launcher/LauncherDebugExpertOptions.vue";
import LauncherDisplayPerformanceOptions from "../components/launcher/LauncherDisplayPerformanceOptions.vue";
import LauncherEditorToolbar from "../components/launcher/LauncherEditorToolbar.vue";
import LauncherIk20Options from "../components/launcher/LauncherIk20Options.vue";
import LauncherJoinWorldSection from "../components/launcher/LauncherJoinWorldSection.vue";
import LauncherPrimaryLaunchOptions from "../components/launcher/LauncherPrimaryLaunchOptions.vue";
import LauncherProfileSidebar from "../components/launcher/LauncherProfileSidebar.vue";
import { useLauncherProfiles } from "../composables/useLauncherProfiles";
import { useValidatedFormA11y } from "../composables/useValidatedFormA11y";
import {
  readSidebarOpenPreference,
  writeSidebarOpenPreference,
} from "../utils/launcherProfileEdits";

const { t } = useI18n();

const launcherFormRef = ref<FormInstance>();
useValidatedFormA11y(launcherFormRef);

const sidebarOpen = ref(readSidebarOpenPreference());

function toggleSidebar() {
  sidebarOpen.value = !sidebarOpen.value;
  writeSidebarOpenPreference(sidebarOpen.value);
}

const {
  profiles,
  selected,
  isDirty,
  launchArgs,
  valueOptionsEnabled,
  resolutionPreset,
  form: { model: launcherFormModel, rules: launcherFormRules },
  advancedCollapseActive,
  requestSelect,
  requestAddNew,
  requestDuplicate,
  confirmDelete,
  save,
  launch,
  onResolutionEnabledChange,
  applyResolutionPreset,
  onScreenWidthChange,
  onScreenHeightChange,
  onMonitorEnabledChange,
  onFpsEnabledChange,
  onProcessPriorityEnabledChange,
  onMainThreadPriorityEnabledChange,
  onProfileEnabledChange,
  onMidiEnabledChange,
  onIgnoreTrackersEnabledChange,
  onOscEnabledChange,
  onAffinityEnabledChange,
  onCustomArmRatioEnabledChange,
  onCalibrationRangeEnabledChange,
} = useLauncherProfiles({ formRef: launcherFormRef });

/** Unsaved launch profile edits を持つプロファイルの ID（サイドバーの未保存ドット用）。 */
const dirtyProfileId = computed(() =>
  isDirty.value && selected.value ? selected.value.id : null,
);
</script>

<style scoped>
.launcher-layout {
  display: flex;
  gap: var(--space-block);
  align-items: flex-start;
}

.launcher-layout.sidebar-collapsed .profiles-sidebar {
  width: auto;
  min-width: 0;
}

.profile-editor {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
}

.launch-args-gui {
  display: flex;
  flex-direction: column;
  gap: var(--space-action-group);
  width: 100%;
}

/* オプション部品（Launcher*Options）内の行レイアウトは components/launcher/launcherOptionRows.css */

.args-collapse {
  margin: var(--space-action-group) 0;
}

.advanced-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.advanced-section-title {
  margin: 0;
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-600);
  color: var(--color-text-secondary);
}
</style>
