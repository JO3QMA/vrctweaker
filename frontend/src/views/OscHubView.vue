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
          {{ statusBadgeText }}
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
          :variant="status.running ? 'secondary' : 'primary'"
          :loading="starting || stopping"
          :disabled="saving"
          data-testid="osc-hub-toggle-btn"
          @click="toggleHub"
        >
          {{ status.running ? t("oscHub.stop") : t("oscHub.start") }}
        </VtButton>
      </div>
    </el-card>

    <el-card shadow="never" class="section-card">
      <template #header>{{ t("oscHub.settingsHeader") }}</template>

      <p
        v-if="status.running"
        class="text-body-sm osc-hub-settings-locked"
        data-testid="osc-hub-settings-locked-note"
      >
        {{ t("oscHub.settingsLockedWhileRunning") }}
      </p>

      <el-form
        ref="formRef"
        :model="draft"
        :rules="formRules"
        label-position="top"
        size="default"
        class="vt-validated-form"
        @submit.prevent
      >
        <el-form-item
          :label="t('oscHub.autoStart')"
          class="osc-hub-autostart-field"
        >
          <el-switch
            v-model="draft.autoStart"
            data-testid="osc-hub-autostart-switch"
            :disabled="status.running"
          />
        </el-form-item>

        <VtAlert
          v-if="showListenHostLanWarning"
          variant="warning"
          :title="t('oscHub.listenHostLanWarning')"
          data-testid="osc-hub-listen-host-lan-warning"
          class="osc-hub-alert"
        />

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

        <h2 class="text-h4 osc-hub-targets-title">
          {{ t("oscHub.targetsHeader") }}
        </h2>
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
          <VtButton
            variant="danger"
            plain
            circle
            class="osc-hub-target-remove"
            :aria-label="t('oscHub.deleteTargetAria')"
            :data-testid="`osc-hub-target-remove-${index}`"
            :disabled="status.running"
            @click="removeTarget(index)"
          >
            <VtIcon size="default"><Delete /></VtIcon>
          </VtButton>

          <div class="osc-hub-target-fields">
            <el-form-item
              :prop="`targets.${index}.name`"
              :rules="targetNameRules"
              class="osc-hub-target-name-item"
            >
              <template #label>
                <span class="osc-hub-target-name-label">
                  <span>{{ t("oscHub.targetName") }}</span>
                  <el-tooltip
                    v-if="targetErrorMessage(target.id)"
                    placement="top"
                    :content="targetErrorMessage(target.id)"
                  >
                    <VtTag
                      variant="danger"
                      size="small"
                      class="osc-hub-target-error-tag"
                      :data-testid="`osc-hub-target-error-tag-${index}`"
                    >
                      ●{{ t("oscHub.targetError") }}
                    </VtTag>
                  </el-tooltip>
                </span>
              </template>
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
          <div class="osc-hub-target-enabled-row">
            <span class="osc-hub-target-enabled-label text-body-sm">{{
              t("oscHub.targetEnabled")
            }}</span>
            <el-switch
              v-model="target.enabled"
              :aria-label="t('oscHub.targetEnabled')"
              :data-testid="`osc-hub-target-enabled-${index}`"
              :disabled="status.running"
            />
          </div>
        </div>

        <VtButton
          variant="secondary"
          class="osc-hub-add-target-btn"
          data-testid="osc-hub-add-target"
          :disabled="status.running"
          @click="addTarget"
        >
          {{ t("oscHub.addTarget") }}
        </VtButton>

        <div class="osc-hub-save-row">
          <VtButton
            variant="primary"
            :loading="saving"
            data-testid="osc-hub-save-btn"
            :disabled="status.running"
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
import { Delete } from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import VtIcon from "../components/VtIcon.vue";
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
import { oscHubHostIsLoopback, oscHubHostIsValid } from "../utils/oscHubHost";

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

const showListenHostLanWarning = computed(() => {
  if (status.value.running) {
    return false;
  }
  const host = draft.listenHost ?? "";
  if (!oscHubHostIsValid(host)) {
    return false;
  }
  return !oscHubHostIsLoopback(host);
});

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

const statusBadgeText = computed(() => {
  const label = statusBadgeLabel.value;
  const marker = status.value.running || displayRuntimeError.value ? "●" : "○";
  return `${marker}${label}`;
});

const formRules = computed<FormRules>(() => {
  const hostRule = {
    validator: (
      _rule: unknown,
      value: unknown,
      callback: (err?: Error) => void,
    ) => {
      if (oscHubHostIsValid(String(value ?? ""))) {
        callback();
        return;
      }
      callback(new Error(t("oscHub.errors.invalidHost")));
    },
    trigger: "blur",
  };
  return {
    listenHost: [requiredTrimmedRule(t), hostRule],
    listenPort: [integerRangeRule(1, 65535, t)],
  };
});

const targetNameRules = [requiredTrimmedRule(t)];
const targetHostRules = computed(() => {
  const hostRule = {
    validator: (
      _rule: unknown,
      value: unknown,
      callback: (err?: Error) => void,
    ) => {
      if (oscHubHostIsValid(String(value ?? ""))) {
        callback();
        return;
      }
      callback(new Error(t("oscHub.errors.invalidHost")));
    },
    trigger: "blur",
  };
  return [requiredTrimmedRule(t), hostRule];
});
const targetPortRules = [integerRangeRule(1, 65535, t)];

let loadGen = 0;
let eventsOff: (() => void) | undefined;

function formatUserError(raw: unknown): string {
  const key = oscHubErrorI18nKey(raw);
  return te(key) ? t(key) : t("oscHub.errors.generic");
}

function targetErrorMessage(id: string): string {
  const row = status.value.targets?.find((x) => x.id === id);
  const raw = row?.lastError?.trim();
  if (!raw) return "";
  return formatUserError(raw);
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
  if (!formRef.value || status.value.running) return;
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

async function toggleHub() {
  if (status.value.running) {
    await stopHub();
  } else {
    await startHub();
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

.osc-hub-settings-locked {
  margin: 0 0 var(--space-block);
  color: var(--color-text-secondary);
}

.osc-hub-autostart-field {
  margin-bottom: var(--space-section);
}

.osc-hub-listen-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
  gap: var(--space-form-field);
  margin-bottom: var(--space-section);
}

.osc-hub-targets-title {
  margin: 0 0 var(--space-inline-tight);
}

.osc-hub-targets-help {
  color: var(--color-text-secondary);
  margin-bottom: var(--space-block);
}

.osc-hub-target-card {
  position: relative;
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  padding: var(--space-block);
  margin-bottom: var(--space-block);
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
}

.osc-hub-target-remove {
  position: absolute;
  top: var(--space-12);
  right: var(--space-12);
  z-index: 1;
}

.osc-hub-target-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
  gap: var(--space-form-field);
}

.osc-hub-target-name-label {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
}

.osc-hub-target-error-tag {
  flex-shrink: 0;
}

.osc-hub-target-enabled-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
}

.osc-hub-target-enabled-label {
  color: var(--color-text-primary);
}

.osc-hub-add-target-btn {
  width: 100%;
  margin-bottom: var(--space-block);
  border: 1px dashed #5a6b80;
  color: var(--color-brand);
  background-color: var(--color-bg-muted);
  --el-button-text-color: var(--color-brand);
  --el-button-bg-color: var(--color-bg-muted);
  --el-button-border-color: #5a6b80;
  --el-button-hover-text-color: var(--color-brand);
  --el-button-hover-border-color: var(--color-brand);
  --el-button-active-text-color: var(--color-brand);
  --el-button-active-border-color: var(--color-brand);
  --el-button-outline-color: var(--color-brand);
}

.osc-hub-add-target-btn:hover:not(.is-disabled) {
  border-color: var(--color-brand);
}

@container osc-hub-frame (max-width: 480px) {
  .osc-hub-target-fields {
    grid-template-columns: 1fr;
  }

  .osc-hub-listen-fields {
    grid-template-columns: 1fr;
  }
}
</style>
