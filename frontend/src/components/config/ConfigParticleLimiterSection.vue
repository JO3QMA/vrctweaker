<template>
  <CollapsibleSectionCard
    id="config-particle-limiter"
    v-model="expanded"
    data-testid="config-particle-limiter-section"
    :title="t('config.particleHeader')"
    class="config-particle-section"
  >
    <VtAlert
      variant="info"
      :title="t('config.particleRestartNotice')"
      class="config-particle-alert"
      data-testid="config-particle-restart-notice"
    />
    <p class="text-body-sm config-particle-help">
      {{ t("particleLimiter.limiterHelp") }}
    </p>
    <div class="setting-row config-particle-limiter-row">
      <div class="config-particle-field-label">
        <span class="config-particle-label-line">
          <span class="config-particle-label-text">{{
            t("particleLimiter.limiterLabel")
          }}</span>
          <VtTag
            :variant="limiterStateTagVariant"
            size="small"
            class="config-particle-state-tag"
            data-testid="limiter-state-tag"
          >
            {{ limiterStateTagLabel }}
          </VtTag>
        </span>
      </div>
      <div class="config-particle-field-actions">
        <el-switch
          v-model="limiterEnabled.value"
          data-testid="particle-limiter-enabled-switch"
          @change="onLimiterChange"
        />
        <VtButton
          variant="tertiary"
          size="small"
          data-testid="reset-limiter-btn"
          @click="resetLimiterLocal"
        >
          {{ t("particleLimiter.limiterReset") }}
        </VtButton>
      </div>
    </div>
    <p
      class="text-caption config-particle-default-hint"
      data-testid="limiter-state-hint"
    >
      {{ limiterStateHint }}
    </p>

    <p class="text-body-sm config-particle-fields-title">
      {{ t("particleLimiter.fieldsHeader") }}
    </p>
    <el-form
      ref="formRef"
      :model="formModel"
      label-position="top"
      size="default"
      class="vt-validated-form"
      @submit.prevent
    >
      <div
        v-for="field in fields"
        :key="field.jsonKey"
        class="config-particle-field-block"
        :data-testid="`field-${field.jsonKey}`"
      >
        <div class="config-particle-field-header">
          <span class="text-body-sm config-particle-key">{{
            field.jsonKey
          }}</span>
          <VtTag
            :variant="field.isSet ? 'primary' : 'neutral'"
            size="small"
            class="config-particle-state-tag"
          >
            {{
              field.isSet
                ? t("particleLimiter.customValue")
                : t("particleLimiter.usingDefault")
            }}
          </VtTag>
        </div>
        <p class="text-body-sm config-particle-desc">
          {{ t(`particleLimiter.keys.${fieldKeyI18n(field.jsonKey)}`) }}
        </p>
        <div class="setting-row setting-row--number config-particle-value-row">
          <el-form-item
            :prop="field.jsonKey"
            :rules="rulesFor(field)"
            class="config-particle-form-item vt-form-item-with-range-hint"
          >
            <el-input-number
              v-model="formModel[field.jsonKey]"
              :min="field.min"
              :max="field.max"
              :precision="0"
              :step="1"
              :validate-event="false"
              class="config-particle-number"
              :data-testid="`input-${field.jsonKey}`"
              @change="() => markFieldDirty(field.jsonKey)"
            />
            <p class="form-field-range-hint">
              {{
                t("particleLimiter.rangeHint", {
                  min: field.min,
                  max: field.max,
                  default: field.default,
                })
              }}
            </p>
          </el-form-item>
          <VtButton
            variant="tertiary"
            size="small"
            :data-testid="`reset-${field.jsonKey}`"
            @click="resetFieldLocal(field.jsonKey)"
          >
            {{ t("particleLimiter.resetKey") }}
          </VtButton>
        </div>
      </div>
    </el-form>
    <div class="config-particle-actions">
      <VtButton
        variant="secondary"
        data-testid="config-particle-reset-all-btn"
        @click="resetAllLocal"
      >
        {{ t("config.particleResetAll") }}
      </VtButton>
    </div>
  </CollapsibleSectionCard>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import CollapsibleSectionCard from "../CollapsibleSectionCard.vue";
import VtAlert from "../VtAlert.vue";
import VtButton from "../VtButton.vue";
import VtTag from "../VtTag.vue";
import {
  VT_BUTTON_DANGER_CONFIRM_CLASS,
  VT_BUTTON_SECONDARY_CANCEL_CLASS,
} from "../vtButtonClasses";
import { integerRangeRule } from "../../utils/elFormRules";
import type {
  ParticleLimiterIntFieldDTO,
  ParticleLimiterSaveDTO,
  ParticleLimiterSettingsDTO,
} from "../../wails/app";

const PARTICLE_LIMITER_RESET_LIMITER = "limiter";

const { t } = useI18n();

const expanded = defineModel<boolean>("expanded", { default: false });

const limiterEnabled = ref({
  value: true,
  isSet: false,
  default: false,
});
const fields = ref<ParticleLimiterIntFieldDTO[]>([]);
const formModel = ref<Record<string, number>>({});
const resetKeys = ref<Set<string>>(new Set());
const formRef = ref<FormInstance>();

const limiterStateTagLabel = computed(() => {
  if (pendingLimiterReset()) {
    return t("particleLimiter.limiterNotInFile");
  }
  if (!limiterEnabled.value.isSet) {
    return t("particleLimiter.limiterNotInFile");
  }
  return limiterEnabled.value.value
    ? t("particleLimiter.limiterEnabledInFile")
    : t("particleLimiter.limiterDisabledInFile");
});

const limiterStateTagVariant = computed(() =>
  limiterEnabled.value.isSet && !pendingLimiterReset() ? "primary" : "neutral",
);

const limiterStateHint = computed(() => {
  if (pendingLimiterReset() || !limiterEnabled.value.isSet) {
    return t("particleLimiter.limiterHintNotInFile");
  }
  return limiterEnabled.value.value
    ? t("particleLimiter.limiterHintEnabledInFile")
    : t("particleLimiter.limiterHintDisabledInFile");
});

function pendingLimiterReset(): boolean {
  return resetKeys.value.has(PARTICLE_LIMITER_RESET_LIMITER);
}

function fieldKeyI18n(jsonKey: string): string {
  return jsonKey.replace(/_/g, "");
}

function rulesFor(
  field: ParticleLimiterIntFieldDTO,
): FormRules[string] | undefined {
  return [integerRangeRule(field.min, field.max, t)];
}

function syncFromSettings(dto: ParticleLimiterSettingsDTO) {
  resetKeys.value = new Set();
  limiterEnabled.value = {
    value: dto.limiterEnabled.value,
    isSet: dto.limiterEnabled.isSet,
    default: dto.limiterEnabled.default,
  };
  fields.value = dto.fields.map((f) => ({ ...f }));
  const model: Record<string, number> = {};
  for (const f of dto.fields) {
    model[f.jsonKey] = f.value;
  }
  formModel.value = model;
}

function markFieldDirty(jsonKey: string) {
  resetKeys.value.delete(jsonKey);
  const f = fields.value.find((x) => x.jsonKey === jsonKey);
  if (f) {
    f.isSet = true;
    f.value = formModel.value[jsonKey] ?? f.value;
  }
}

function onLimiterChange() {
  resetKeys.value.delete(PARTICLE_LIMITER_RESET_LIMITER);
  limiterEnabled.value.isSet = true;
}

function resetFieldLocal(jsonKey: string) {
  const f = fields.value.find((x) => x.jsonKey === jsonKey);
  if (f) {
    f.isSet = false;
    f.value = f.default;
    formModel.value[jsonKey] = f.default;
  }
  resetKeys.value.add(jsonKey);
}

function resetLimiterLocal() {
  limiterEnabled.value = {
    value: false,
    isSet: false,
    default: false,
  };
  resetKeys.value.add(PARTICLE_LIMITER_RESET_LIMITER);
}

async function resetAllLocal() {
  try {
    await ElMessageBox.confirm(
      t("particleLimiter.resetAllConfirm"),
      t("config.particleResetAll"),
      {
        confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
        cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
      },
    );
  } catch {
    return;
  }
  for (const f of fields.value) {
    f.isSet = false;
    f.value = f.default;
    formModel.value[f.jsonKey] = f.default;
    resetKeys.value.add(f.jsonKey);
  }
  resetLimiterLocal();
}

function buildSaveDto(): ParticleLimiterSaveDTO {
  const intValues: Record<string, number> = {};
  for (const f of fields.value) {
    intValues[f.jsonKey] = formModel.value[f.jsonKey] ?? f.value;
  }
  return {
    limiterEnabled: limiterEnabled.value.value,
    intValues,
    resetKeys: [...resetKeys.value],
  };
}

async function validate(): Promise<boolean> {
  if (!formRef.value) return true;
  try {
    await formRef.value.validate();
    return true;
  } catch {
    return false;
  }
}

function getFormRef(): FormInstance | undefined {
  return formRef.value;
}

defineExpose({
  syncFromSettings,
  buildSaveDto,
  validate,
  getFormRef,
});
</script>

<style scoped>
.config-particle-section {
  --config-particle-number-width: 12.5rem;
}

.config-particle-alert {
  margin-bottom: var(--space-form-field);
}

.config-particle-help {
  margin-bottom: var(--space-form-field);
  color: var(--color-text-secondary);
}

.config-particle-limiter-row {
  align-items: center;
  flex-wrap: wrap;
  row-gap: var(--space-inline-tight);
}

.config-particle-field-label {
  flex: 1 1 auto;
  min-width: 0;
}

.config-particle-label-line {
  display: inline-flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: var(--space-inline-tight);
  max-width: 100%;
}

.config-particle-label-text {
  white-space: nowrap;
  word-break: keep-all;
}

.config-particle-field-actions {
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
}

.config-particle-default-hint {
  margin-top: var(--space-inline-tight);
  color: var(--color-text-muted);
}

.config-particle-fields-title {
  margin: var(--space-section) 0 var(--space-form-field);
  font-weight: var(--font-weight-600);
}

.config-particle-field-block {
  padding: var(--space-form-field) 0;
  border-bottom: 1px solid var(--color-border);
}

.config-particle-field-block:last-child {
  border-bottom: none;
}

.config-particle-field-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-inline-tight);
  margin-bottom: var(--space-inline-tight);
}

.config-particle-section :deep(.config-particle-state-tag.el-tag) {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  white-space: nowrap;
  min-width: min-content;
  max-width: none;
  overflow: visible;
  opacity: 1;
  font-size: var(--font-size-12);
  line-height: var(--line-height-tight);
  padding: 0 var(--space-8);
  height: 22px;
}

.config-particle-section
  :deep(.config-particle-state-tag.el-tag .el-tag__content) {
  color: inherit;
  overflow: visible;
}

.config-particle-section
  :deep(.config-particle-state-tag.vt-tag--neutral.el-tag) {
  --el-tag-bg-color: var(--color-bg-muted);
  --el-tag-border-color: var(--color-border);
  --el-tag-text-color: var(--color-text-primary);
  background-color: var(--color-bg-muted);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.config-particle-section :deep(.config-particle-state-tag.el-tag--primary) {
  --el-tag-text-color: var(--color-text-primary);
  background-color: color-mix(
    in srgb,
    var(--color-brand) 22%,
    var(--color-bg-muted)
  );
  border-color: color-mix(in srgb, var(--color-brand) 55%, var(--color-border));
  color: var(--color-text-primary);
}

.config-particle-key {
  font-family: var(--font-family-ui);
  font-weight: var(--font-weight-600);
}

.config-particle-desc {
  margin-bottom: var(--space-inline-tight);
  color: var(--color-text-secondary);
}

.config-particle-form-item {
  flex: 1;
  margin-bottom: 0;
}

.config-particle-value-row.setting-row--number .setting-row__control {
  flex: 0 0 auto;
}

.config-particle-number.el-input-number {
  width: var(--config-particle-number-width);
  min-width: var(--config-particle-number-width);
  max-width: 100%;
  flex: 0 0 var(--config-particle-number-width);
}

.config-particle-number.el-input-number .el-input__wrapper {
  padding-left: var(--space-8);
  padding-right: var(--space-8);
}

.config-particle-actions {
  margin-top: var(--space-section);
}
</style>
