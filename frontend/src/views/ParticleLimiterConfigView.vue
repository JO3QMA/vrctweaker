<template>
  <div class="particle-limiter-view route-scroll-root">
    <h1 class="page-title">{{ t("particleLimiter.title") }}</h1>
    <p class="text-body-sm particle-limiter-intro">
      {{ t("particleLimiter.intro") }}
      <code>%LocalAppData%Low\VRChat\VRChat\config.json</code>
    </p>

    <VtAlert
      variant="info"
      :title="t('particleLimiter.restartNotice')"
      class="particle-limiter-alert"
      data-testid="particle-limiter-restart-notice"
    />

    <el-card
      v-if="!configExists && !editing"
      shadow="never"
      class="section-card"
    >
      <div class="particle-limiter-not-found">
        <p class="text-body-sm">{{ t("particleLimiter.notFound") }}</p>
        <VtButton
          variant="primary"
          data-testid="particle-limiter-create-btn"
          @click="createConfig"
        >
          {{ t("particleLimiter.create") }}
        </VtButton>
      </div>
    </el-card>

    <div v-if="editing" class="particle-limiter-editor">
      <VtAlert
        v-if="loadError"
        variant="danger"
        :title="loadError"
        class="particle-limiter-alert"
      />
      <VtAlert
        v-if="saveError"
        variant="danger"
        :title="saveError"
        class="particle-limiter-alert"
      />
      <VtAlert
        v-if="saveSuccess"
        variant="success"
        :title="t('particleLimiter.saved')"
        class="particle-limiter-alert"
      />

      <el-card shadow="never" class="section-card">
        <template #header>{{ t("particleLimiter.limiterHeader") }}</template>
        <p class="text-body-sm particle-limiter-help">
          {{ t("particleLimiter.limiterHelp") }}
        </p>
        <div class="setting-row particle-limiter-limiter-row">
          <div class="particle-limiter-field-label">
            <span class="particle-limiter-label-line">
              <span class="particle-limiter-label-text">{{
                t("particleLimiter.limiterLabel")
              }}</span>
              <VtTag
                :variant="limiterStateTagVariant"
                size="small"
                class="particle-limiter-state-tag"
                data-testid="limiter-state-tag"
              >
                {{ limiterStateTagLabel }}
              </VtTag>
            </span>
          </div>
          <div class="particle-limiter-field-actions">
            <el-switch
              v-model="limiterEnabled.value"
              data-testid="particle-limiter-enabled-switch"
              @change="onLimiterChange"
            />
            <VtButton
              variant="tertiary"
              size="small"
              data-testid="reset-limiter-btn"
              @click="resetLimiter"
            >
              {{ t("particleLimiter.limiterReset") }}
            </VtButton>
          </div>
        </div>
        <p
          class="text-caption particle-limiter-default-hint"
          data-testid="limiter-state-hint"
        >
          {{ limiterStateHint }}
        </p>
      </el-card>

      <el-card shadow="never" class="section-card">
        <template #header>{{ t("particleLimiter.fieldsHeader") }}</template>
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
            class="particle-limiter-field-block"
            :data-testid="`field-${field.jsonKey}`"
          >
            <div class="particle-limiter-field-header">
              <span class="text-body-sm particle-limiter-key">{{
                field.jsonKey
              }}</span>
              <VtTag
                :variant="field.isSet ? 'primary' : 'neutral'"
                size="small"
                class="particle-limiter-state-tag"
              >
                {{
                  field.isSet
                    ? t("particleLimiter.customValue")
                    : t("particleLimiter.usingDefault")
                }}
              </VtTag>
            </div>
            <p class="text-body-sm particle-limiter-desc">
              {{ t(`particleLimiter.keys.${fieldKeyI18n(field.jsonKey)}`) }}
            </p>
            <div
              class="setting-row setting-row--number particle-limiter-value-row"
            >
              <el-form-item
                :prop="field.jsonKey"
                :rules="rulesFor(field)"
                class="particle-limiter-form-item vt-form-item-with-range-hint"
              >
                <el-input-number
                  v-model="formModel[field.jsonKey]"
                  :min="field.min"
                  :max="field.max"
                  :precision="0"
                  :step="1"
                  :validate-event="false"
                  class="particle-limiter-number"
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
                @click="resetField(field.jsonKey)"
              >
                {{ t("particleLimiter.resetKey") }}
              </VtButton>
            </div>
          </div>
        </el-form>
      </el-card>

      <div class="particle-limiter-actions">
        <VtButton
          variant="primary"
          :loading="saving"
          data-testid="particle-limiter-save-btn"
          @click="save"
        >
          {{ t("particleLimiter.save") }}
        </VtButton>
        <VtButton
          variant="secondary"
          data-testid="particle-limiter-reset-all-btn"
          @click="resetAll"
        >
          {{ t("particleLimiter.resetAll") }}
        </VtButton>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessageBox, type FormInstance, type FormRules } from "element-plus";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import VtTag from "../components/VtTag.vue";
import {
  VT_BUTTON_DANGER_CONFIRM_CLASS,
  VT_BUTTON_SECONDARY_CANCEL_CLASS,
} from "../components/vtButtonClasses";
import { integerRangeRule } from "../utils/elFormRules";
import { validateElForms } from "../utils/elFormValidate";
import { useValidatedFormsA11y } from "../composables/useValidatedFormA11y";
import { showToast } from "../utils/showToast";
import { formatError } from "../utils/formatError";
import { App } from "../wails/app";
import type {
  ParticleLimiterIntFieldDTO,
  ParticleLimiterSaveDTO,
  ParticleLimiterSettingsDTO,
} from "../wails/app";

const PARTICLE_LIMITER_RESET_LIMITER = "limiter";

const { t } = useI18n();

const configExists = ref(false);
const editing = ref(false);
const loadError = ref("");
const saveError = ref("");
const saveSuccess = ref(false);
const saving = ref(false);
const formRef = ref<FormInstance>();
useValidatedFormsA11y([formRef]);

const limiterEnabled = ref({
  value: true,
  isSet: false,
  default: true,
});
const fields = ref<ParticleLimiterIntFieldDTO[]>([]);
const formModel = ref<Record<string, number>>({});
let loadGen = 0;

const limiterStateTagLabel = computed(() => {
  if (!limiterEnabled.value.isSet) {
    return t("particleLimiter.limiterNotInFile");
  }
  return limiterEnabled.value.value
    ? t("particleLimiter.limiterEnabledInFile")
    : t("particleLimiter.limiterDisabledInFile");
});

const limiterStateTagVariant = computed(() =>
  limiterEnabled.value.isSet ? "primary" : "neutral",
);

const limiterStateHint = computed(() => {
  if (!limiterEnabled.value.isSet) {
    return t("particleLimiter.limiterHintNotInFile");
  }
  return limiterEnabled.value.value
    ? t("particleLimiter.limiterHintEnabledInFile")
    : t("particleLimiter.limiterHintDisabledInFile");
});

function fieldKeyI18n(jsonKey: string): string {
  return jsonKey.replace(/_/g, "");
}

function rulesFor(
  field: ParticleLimiterIntFieldDTO,
): FormRules[string] | undefined {
  return [integerRangeRule(field.min, field.max, t)];
}

function syncFromServer(dto: ParticleLimiterSettingsDTO) {
  configExists.value = dto.configExists;
  editing.value = dto.configExists;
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

async function load() {
  const gen = ++loadGen;
  loadError.value = "";
  try {
    const dto = await App.getParticleLimiterSettings();
    if (gen !== loadGen) return;
    syncFromServer(dto);
  } catch (e) {
    if (gen !== loadGen) return;
    loadError.value = formatError(e, t("particleLimiter.errLoad"));
    configExists.value = false;
    editing.value = false;
  }
}

async function createConfig() {
  saveError.value = "";
  try {
    await App.createVRChatConfigForParticleLimiter();
    await load();
  } catch (e) {
    saveError.value = formatError(e, t("particleLimiter.errCreate"));
  }
}

function markFieldDirty(jsonKey: string) {
  const f = fields.value.find((x) => x.jsonKey === jsonKey);
  if (f) {
    f.isSet = true;
    f.value = formModel.value[jsonKey] ?? f.value;
  }
}

function onLimiterChange() {
  limiterEnabled.value.isSet = true;
}

async function resetField(jsonKey: string) {
  try {
    await App.resetParticleLimiterKeys([jsonKey]);
    showToast.success(t("particleLimiter.resetDone"));
    await load();
  } catch (e) {
    showToast.error(formatError(e, t("particleLimiter.errReset")));
  }
}

async function resetLimiter() {
  try {
    await App.resetParticleLimiterKeys([PARTICLE_LIMITER_RESET_LIMITER]);
    showToast.success(t("particleLimiter.resetDone"));
    await load();
  } catch (e) {
    showToast.error(formatError(e, t("particleLimiter.errReset")));
  }
}

async function resetAll() {
  try {
    await ElMessageBox.confirm(
      t("particleLimiter.resetAllConfirm"),
      t("particleLimiter.resetAll"),
      {
        confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
        cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
      },
    );
  } catch {
    return;
  }
  try {
    await App.resetAllParticleLimiterSettings();
    showToast.success(t("particleLimiter.resetDone"));
    await load();
  } catch (e) {
    showToast.error(formatError(e, t("particleLimiter.errReset")));
  }
}

function buildSaveDto(): ParticleLimiterSaveDTO {
  const intValues: Record<string, number> = {};
  for (const f of fields.value) {
    intValues[f.jsonKey] = formModel.value[f.jsonKey] ?? f.value;
  }
  return {
    limiterEnabled: limiterEnabled.value.value,
    intValues,
    resetKeys: [],
  };
}

async function save() {
  saveError.value = "";
  saveSuccess.value = false;
  const ok = await validateElForms([formRef.value]);
  if (!ok) return;
  saving.value = true;
  try {
    await App.saveParticleLimiterSettings(buildSaveDto());
    saveSuccess.value = true;
    showToast.success(t("particleLimiter.saved"));
    await load();
  } catch (e) {
    saveError.value = formatError(e, t("particleLimiter.errSave"));
  } finally {
    saving.value = false;
  }
}

onMounted(() => {
  void load();
});

onBeforeUnmount(() => {
  loadGen++;
});
</script>

<style scoped>
.particle-limiter-intro {
  margin-bottom: var(--space-block);
}

.particle-limiter-alert {
  margin-bottom: var(--space-block);
}

.particle-limiter-not-found {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.particle-limiter-help {
  margin-bottom: var(--space-form-field);
  color: var(--color-text-secondary);
}

.particle-limiter-limiter-row {
  align-items: center;
  flex-wrap: wrap;
  row-gap: var(--space-inline-tight);
}

.particle-limiter-field-label {
  flex: 1 1 auto;
  min-width: 0;
}

.particle-limiter-label-line {
  display: inline-flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: var(--space-inline-tight);
  max-width: 100%;
}

.particle-limiter-label-text {
  white-space: nowrap;
  word-break: keep-all;
}

.particle-limiter-field-actions {
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
}

.particle-limiter-default-hint {
  margin-top: var(--space-inline-tight);
  color: var(--color-text-muted);
}

.particle-limiter-field-block {
  padding: var(--space-form-field) 0;
  border-bottom: 1px solid var(--color-border);
}

.particle-limiter-field-block:last-child {
  border-bottom: none;
}

.particle-limiter-field-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-inline-tight);
  margin-bottom: var(--space-inline-tight);
}

/* Solid fills for dark-theme contrast (see LicensesView). */
.particle-limiter-view :deep(.particle-limiter-state-tag.el-tag) {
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

.particle-limiter-view
  :deep(.particle-limiter-state-tag.el-tag .el-tag__content) {
  color: inherit;
  overflow: visible;
}

.particle-limiter-view
  :deep(.particle-limiter-state-tag.vt-tag--neutral.el-tag) {
  --el-tag-bg-color: var(--color-bg-muted);
  --el-tag-border-color: var(--color-border);
  --el-tag-text-color: var(--color-text-primary);
  background-color: var(--color-bg-muted);
  border-color: var(--color-border);
  color: var(--color-text-primary);
}

.particle-limiter-view :deep(.particle-limiter-state-tag.el-tag--primary) {
  --el-tag-bg-color: color-mix(
    in srgb,
    var(--color-brand) 22%,
    var(--color-bg-muted)
  );
  --el-tag-border-color: color-mix(
    in srgb,
    var(--color-brand) 55%,
    var(--color-border)
  );
  --el-tag-text-color: var(--color-text-primary);
  background-color: color-mix(
    in srgb,
    var(--color-brand) 22%,
    var(--color-bg-muted)
  );
  border-color: color-mix(in srgb, var(--color-brand) 55%, var(--color-border));
  color: var(--color-text-primary);
}

.particle-limiter-key {
  font-family: var(--font-family-ui);
  font-weight: var(--font-weight-600);
}

.particle-limiter-desc {
  margin-bottom: var(--space-inline-tight);
  color: var(--color-text-secondary);
}

.particle-limiter-form-item {
  flex: 1;
  margin-bottom: 0;
}

.particle-limiter-value-row.setting-row--number .setting-row__control {
  flex: 0 0 auto;
}

.particle-limiter-number.el-input-number {
  width: var(--particle-limiter-number-width);
  min-width: var(--particle-limiter-number-width);
  max-width: 100%;
  flex: 0 0 var(--particle-limiter-number-width);
}

.particle-limiter-number.el-input-number .el-input__wrapper {
  padding-left: var(--space-8);
  padding-right: var(--space-8);
}

.particle-limiter-view {
  --particle-limiter-number-width: 12.5rem;
}

.particle-limiter-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-action-group);
  margin-top: var(--space-section);
}
</style>
