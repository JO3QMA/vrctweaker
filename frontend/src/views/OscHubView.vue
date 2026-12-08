<template>
  <div class="osc-hub-view route-scroll-root">
    <h1 class="page-title">{{ t("oscHub.title") }}</h1>
    <p class="text-body-sm osc-hub-intro">
      {{ t("oscHub.intro") }}
      <a
        class="osc-hub-doc-link"
        href="https://docs.vrchat.com/docs/osc-overview"
        target="_blank"
        rel="noopener noreferrer"
        @click.prevent="openDocs"
        >{{ t("oscHub.docLink") }}</a
      >
    </p>

    <VtAlert
      v-if="loadError"
      variant="danger"
      :title="loadError"
      data-testid="osc-hub-load-error"
      class="osc-hub-alert"
    />

    <el-card shadow="never" class="section-card" data-testid="osc-hub-panel">
      <template #header>{{ t("oscHub.statusHeader") }}</template>

      <div class="osc-hub-status-row" data-testid="osc-hub-status-row">
        <VtTag
          class="osc-hub-status-badge"
          :variant="statusBadgeVariant"
          data-testid="osc-hub-status-badge"
        >
          {{ statusBadgeLabel }}
        </VtTag>
        <span class="text-body-sm osc-hub-status-address">
          {{ t("oscHub.listening") }}:
          <code data-testid="osc-hub-listen-address">{{
            status.listenAddress || listenPreview
          }}</code>
        </span>
      </div>

      <dl class="osc-hub-metrics text-body-sm">
        <div>
          <dt>{{ t("oscHub.metricsReceived") }}</dt>
          <dd data-testid="osc-hub-packets-received">
            {{ status.packetsReceived ?? 0 }}
          </dd>
        </div>
        <div>
          <dt>{{ t("oscHub.metricsForwarded") }}</dt>
          <dd data-testid="osc-hub-packets-forwarded">
            {{ status.packetsForwarded ?? 0 }}
          </dd>
        </div>
      </dl>

      <VtAlert
        v-if="displayRuntimeError"
        variant="danger"
        :title="displayRuntimeError"
        data-testid="osc-hub-runtime-error"
        class="osc-hub-alert"
      />

      <div class="osc-hub-control-row">
        <VtButton
          variant="primary"
          :loading="starting"
          :disabled="status.running || saving"
          data-testid="osc-hub-start-btn"
          @click="startHub"
        >
          {{ t("oscHub.start") }}
        </VtButton>
        <VtButton
          variant="secondary"
          :loading="stopping"
          :disabled="!status.running || saving"
          data-testid="osc-hub-stop-btn"
          @click="stopHub"
        >
          {{ t("oscHub.stop") }}
        </VtButton>
      </div>
    </el-card>

    <el-card shadow="never" class="section-card">
      <template #header>{{ t("oscHub.settingsHeader") }}</template>

      <el-form
        ref="formRef"
        :model="draft"
        :rules="formRules"
        label-position="top"
        size="default"
        class="vt-validated-form"
        @submit.prevent
      >
        <div class="setting-row setting-row--center">
          <div class="setting-row__text">
            <span class="setting-row__label">{{ t("oscHub.autoStart") }}</span>
          </div>
          <div class="setting-row__control">
            <el-switch
              v-model="draft.autoStart"
              data-testid="osc-hub-autostart-switch"
            />
          </div>
        </div>

        <div class="osc-hub-listen-fields">
          <el-form-item :label="t('oscHub.listenHost')" prop="listenHost">
            <el-input
              v-model="draft.listenHost"
              data-testid="osc-hub-listen-host"
              :disabled="status.running"
            />
          </el-form-item>
          <el-form-item :label="t('oscHub.listenPort')" prop="listenPort">
            <el-input-number
              v-model="draft.listenPort"
              :min="1"
              :max="65535"
              :step="1"
              :precision="0"
              data-testid="osc-hub-listen-port"
              :disabled="status.running"
            />
          </el-form-item>
        </div>

        <div class="osc-hub-targets-header">
          <h2 class="text-h4">{{ t("oscHub.targetsHeader") }}</h2>
          <VtButton
            variant="secondary"
            size="small"
            data-testid="osc-hub-add-target"
            :disabled="status.running"
            @click="addTarget"
          >
            {{ t("oscHub.addTarget") }}
          </VtButton>
        </div>
        <p class="text-body-sm osc-hub-targets-help">
          {{ t("oscHub.targetsHelp") }}
        </p>

        <VtAlert
          v-if="targets.length === 0"
          variant="info"
          :title="t('oscHub.noTargets')"
          data-testid="osc-hub-no-targets"
        />

        <div
          v-for="(target, index) in targets"
          :key="target.id"
          class="osc-hub-target-card"
          :data-testid="`osc-hub-target-row-${index}`"
        >
          <div class="osc-hub-target-fields">
            <el-form-item
              :label="t('oscHub.targetName')"
              :prop="`targets.${index}.name`"
              :rules="targetNameRules"
            >
              <el-input
                v-model="target.name"
                :data-testid="`osc-hub-target-name-${index}`"
                :disabled="status.running"
              />
            </el-form-item>
            <el-form-item
              :label="t('oscHub.targetHost')"
              :prop="`targets.${index}.host`"
              :rules="targetHostRules"
            >
              <el-input
                v-model="target.host"
                :data-testid="`osc-hub-target-host-${index}`"
                :disabled="status.running"
              />
            </el-form-item>
            <el-form-item
              :label="t('oscHub.targetPort')"
              :prop="`targets.${index}.port`"
              :rules="targetPortRules"
            >
              <el-input-number
                v-model="target.port"
                :min="1"
                :max="65535"
                :step="1"
                :precision="0"
                :data-testid="`osc-hub-target-port-${index}`"
                :disabled="status.running"
              />
            </el-form-item>
          </div>
          <div class="osc-hub-target-actions">
            <el-switch
              v-model="target.enabled"
              :aria-label="t('oscHub.targetEnabled')"
              :data-testid="`osc-hub-target-enabled-${index}`"
              :disabled="status.running"
            />
            <VtButton
              variant="tertiary"
              :data-testid="`osc-hub-target-remove-${index}`"
              :disabled="status.running"
              @click="removeTarget(index)"
            >
              {{ t("common.delete") }}
            </VtButton>
            <VtTag
              v-if="targetRuntimeError(target.id)"
              variant="danger"
              size="small"
            >
              {{ t("oscHub.targetError") }}
            </VtTag>
          </div>
        </div>

        <div class="osc-hub-save-row">
          <VtButton
            variant="primary"
            :loading="saving"
            data-testid="osc-hub-save-btn"
            @click="saveSettings"
          >
            {{ t("common.save") }}
          </VtButton>
        </div>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import type { FormInstance, FormRules } from "element-plus";
import { useI18n } from "vue-i18n";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import VtTag from "../components/VtTag.vue";
import {
  App,
  type OscHubSettingsDTO,
  type OscHubStatusDTO,
  type OscHubTargetDTO,
} from "../wails/app";
import { getRuntime } from "../wails/runtime";
import { showToast } from "../utils/showToast";
import { oscHubErrorI18nKey } from "./oscHubErrors";
import { integerRangeRule, requiredTrimmedRule } from "../utils/elFormRules";
import { validateElForm } from "../utils/elFormValidate";

const { t, te } = useI18n();

const formRef = ref<FormInstance>();
const loadError = ref("");
const runtimeError = ref("");
const saving = ref(false);
const starting = ref(false);
const stopping = ref(false);
const status = ref<OscHubStatusDTO>({
  running: false,
  listenHost: "127.0.0.1",
  listenPort: 9001,
  listenAddress: "127.0.0.1:9001",
  packetsReceived: 0,
  packetsForwarded: 0,
  targets: [],
});

const draft = reactive<OscHubSettingsDTO>({
  listenHost: "127.0.0.1",
  listenPort: 9001,
  autoStart: false,
  targets: [],
});

const targets = computed(() => draft.targets ?? []);

const listenPreview = computed(
  () => `${draft.listenHost || "127.0.0.1"}:${draft.listenPort || 9001}`,
);

const displayRuntimeError = computed(() => {
  if (runtimeError.value) return runtimeError.value;
  const backend = status.value.lastError?.trim();
  if (!backend) return "";
  return formatUserError(backend);
});

const statusBadgeVariant = computed(() => {
  if (status.value.running) return "success";
  if (displayRuntimeError.value) return "danger";
  return "neutral";
});

const statusBadgeLabel = computed(() => {
  if (status.value.running) return t("oscHub.statusRunning");
  if (displayRuntimeError.value) return t("oscHub.statusError");
  return t("oscHub.statusIdle");
});

const formRules = computed<FormRules>(() => ({
  listenHost: [requiredTrimmedRule(t)],
  listenPort: [integerRangeRule(1, 65535, t)],
}));

const targetNameRules = [requiredTrimmedRule(t)];
const targetHostRules = [requiredTrimmedRule(t)];
const targetPortRules = [integerRangeRule(1, 65535, t)];

let loadGen = 0;
let eventsOff: (() => void) | undefined;

function formatUserError(raw: unknown): string {
  const key = oscHubErrorI18nKey(raw);
  return te(key) ? t(key) : t("oscHub.errors.generic");
}

function targetRuntimeError(id: string): boolean {
  const row = status.value.targets?.find((x) => x.id === id);
  return Boolean(row?.lastError);
}

function newTargetId(): string {
  if (typeof crypto !== "undefined" && crypto.randomUUID) {
    return crypto.randomUUID();
  }
  return `target-${Date.now()}`;
}

function addTarget() {
  if (!draft.targets) draft.targets = [];
  draft.targets.push({
    id: newTargetId(),
    name: "",
    host: "127.0.0.1",
    port: 9002,
    enabled: true,
  } satisfies OscHubTargetDTO);
}

function removeTarget(index: number) {
  draft.targets?.splice(index, 1);
}

async function refreshStatus() {
  const gen = ++loadGen;
  try {
    status.value = await App.getOscHubStatus();
    if (gen !== loadGen) return;
    if (!status.value.running) {
      runtimeError.value = "";
    }
  } catch (e) {
    if (gen !== loadGen) return;
    runtimeError.value = formatUserError(e);
  }
}

async function loadSettings() {
  const gen = ++loadGen;
  loadError.value = "";
  try {
    const s = await App.getOscHubSettings();
    if (gen !== loadGen) return;
    draft.listenHost = s.listenHost || "127.0.0.1";
    draft.listenPort = s.listenPort || 9001;
    draft.autoStart = Boolean(s.autoStart);
    draft.targets = (s.targets ?? []).map((row) => ({
      id: row.id,
      name: row.name,
      host: row.host,
      port: row.port,
      enabled: row.enabled,
    }));
    await refreshStatus();
  } catch (e) {
    if (gen !== loadGen) return;
    loadError.value = formatUserError(e);
  }
}

async function saveSettings() {
  if (!formRef.value) return;
  const ok = await validateElForm(formRef.value);
  if (!ok) return;
  saving.value = true;
  const gen = ++loadGen;
  try {
    await App.setOscHubSettings({
      listenHost: draft.listenHost,
      listenPort: draft.listenPort,
      autoStart: draft.autoStart,
      targets: draft.targets ?? [],
    });
    if (gen !== loadGen) return;
    showToast.success(t("oscHub.saveSuccess"));
    await refreshStatus();
  } catch (e) {
    if (gen !== loadGen) return;
    showToast.error(formatUserError(e));
  } finally {
    saving.value = false;
  }
}

async function startHub() {
  starting.value = true;
  runtimeError.value = "";
  const gen = ++loadGen;
  try {
    await App.startOscHub();
    if (gen !== loadGen) return;
    await refreshStatus();
    showToast.success(t("oscHub.startSuccess"));
  } catch (e) {
    if (gen !== loadGen) return;
    runtimeError.value = formatUserError(e);
  } finally {
    starting.value = false;
  }
}

async function stopHub() {
  stopping.value = true;
  const gen = ++loadGen;
  try {
    await App.stopOscHub();
    if (gen !== loadGen) return;
    await refreshStatus();
    runtimeError.value = "";
    showToast.success(t("oscHub.stopSuccess"));
  } catch (e) {
    if (gen !== loadGen) return;
    runtimeError.value = formatUserError(e);
  } finally {
    stopping.value = false;
  }
}

function openDocs() {
  void App.openExternalURL("https://docs.vrchat.com/docs/osc-overview");
}

onMounted(async () => {
  await loadSettings();
  const rt = getRuntime();
  eventsOff = rt?.EventsOn?.("osc-hub:status-changed", (data?: unknown) => {
    if (data && typeof data === "object") {
      status.value = data as OscHubStatusDTO;
    } else {
      void refreshStatus();
    }
  });
});

onBeforeUnmount(() => {
  eventsOff?.();
});
</script>

<style scoped>
.osc-hub-view {
  container-type: inline-size;
  container-name: osc-hub-frame;
}

.osc-hub-intro {
  margin-bottom: var(--space-section);
  color: var(--color-text-secondary);
}

.osc-hub-doc-link {
  color: var(--color-link);
}

.osc-hub-alert {
  margin-bottom: var(--space-block);
  min-width: 0;
}

.osc-hub-alert :deep(.el-alert__title) {
  overflow-wrap: anywhere;
  word-break: normal;
  line-height: var(--line-height-normal);
}

.osc-hub-status-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
  margin-bottom: var(--space-block);
}

.osc-hub-status-badge {
  flex-shrink: 0;
}

.osc-hub-status-address {
  flex: 1 1 auto;
  min-width: 0;
  overflow-wrap: anywhere;
}

.osc-hub-status-address code {
  font-family: var(--font-family-ui);
}

.osc-hub-metrics {
  display: flex;
  gap: var(--space-section);
  margin: 0 0 var(--space-block);
}

.osc-hub-metrics dt {
  color: var(--color-text-muted);
}

.osc-hub-metrics dd {
  margin: 0;
  font-weight: var(--font-weight-600);
}

.osc-hub-control-row,
.osc-hub-save-row {
  display: flex;
  gap: var(--space-action-group);
  margin-top: var(--space-block);
}

.osc-hub-listen-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
  gap: var(--space-form-field);
  margin-bottom: var(--space-section);
}

.osc-hub-targets-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-action-group);
  margin-bottom: var(--space-inline-tight);
}

.osc-hub-targets-help {
  color: var(--color-text-secondary);
  margin-bottom: var(--space-block);
}

.osc-hub-target-card {
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  padding: var(--space-block);
  margin-bottom: var(--space-block);
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.osc-hub-target-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
  gap: var(--space-form-field);
}

.osc-hub-target-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
}

@container osc-hub-frame (max-width: 480px) {
  .setting-row:not(.setting-row--fixed) {
    flex-direction: column;
    align-items: stretch;
  }

  .setting-row:not(.setting-row--fixed) .setting-row__control {
    flex: 1 1 auto;
    width: 100%;
    min-width: 0;
    justify-content: flex-start;
  }

  .osc-hub-targets-header {
    flex-direction: column;
    align-items: stretch;
  }

  .osc-hub-target-fields {
    grid-template-columns: 1fr;
  }

  .osc-hub-listen-fields {
    grid-template-columns: 1fr;
  }
}
</style>
