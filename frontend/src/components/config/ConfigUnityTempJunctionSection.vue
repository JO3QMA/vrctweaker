<template>
  <section
    v-if="showSection"
    class="unity-temp-junction"
    data-testid="unity-temp-junction"
  >
    <el-divider />
    <h3 class="text-body-sm unity-temp-junction-title">
      {{ t("config.unityTempHeader") }}
    </h3>
    <p class="text-body-sm config-help">
      {{ t("config.unityTempHelp") }}
    </p>

    <VtAlert
      variant="warning"
      class="unity-temp-junction-alert"
      data-testid="unity-temp-warning"
    >
      <ul class="unity-temp-junction-warnings">
        <li>{{ t("config.unityTempWarnShared") }}</li>
        <li>{{ t("config.unityTempWarnOfficial") }}</li>
      </ul>
    </VtAlert>

    <VtAlert
      v-if="status?.vrchatRunning"
      variant="warning"
      :title="t('config.unityTempErrRunning')"
      class="unity-temp-junction-alert"
      data-testid="unity-temp-vrchat-running"
    />

    <VtAlert
      v-if="visibleError"
      variant="danger"
      :title="visibleError"
      class="unity-temp-junction-alert"
      data-testid="unity-temp-error"
    />

    <div v-if="status?.supported" class="unity-temp-junction-status">
      <VtTag
        :variant="statusTagVariant"
        size="small"
        data-testid="unity-temp-status-tag"
      >
        {{ statusTagLabel }}
      </VtTag>
      <p
        class="text-body-sm unity-temp-junction-path"
        data-testid="unity-temp-status-path"
      >
        {{ statusPath }}
      </p>
    </div>

    <p
      v-if="unavailableMessage"
      class="text-body-sm unity-temp-junction-reason"
      data-testid="unity-temp-unavailable-reason"
    >
      {{ unavailableMessage }}
    </p>

    <p
      v-if="status?.kind === 'other'"
      class="text-body-sm unity-temp-junction-reason"
      data-testid="unity-temp-other-reason"
    >
      {{ t("config.unityTempOtherLink") }}
    </p>

    <div class="unity-temp-junction-actions">
      <VtButton
        v-if="status?.kind === 'normal'"
        variant="secondary"
        :disabled="createDisabled"
        :loading="actionLoading"
        data-testid="unity-temp-create-btn"
        @click="doCreate"
      >
        {{ t("config.unityTempCreate") }}
      </VtButton>
      <VtButton
        v-else-if="status?.kind === 'junction' || status?.kind === 'broken'"
        variant="secondary"
        :disabled="removeDisabled"
        :loading="actionLoading"
        data-testid="unity-temp-remove-btn"
        @click="doRemove"
      >
        {{ t("config.unityTempRemove") }}
      </VtButton>
      <VtButton
        variant="secondary"
        :loading="refreshLoading"
        data-testid="unity-temp-recheck-btn"
        @click="recheckStatus"
      >
        {{ t("config.unityTempRecheck") }}
      </VtButton>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, h, onBeforeUnmount, onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessageBox } from "element-plus";
import VtAlert from "../VtAlert.vue";
import VtButton from "../VtButton.vue";
import VtTag from "../VtTag.vue";
import { VT_BUTTON_SECONDARY_CANCEL_CLASS } from "../vtButtonClasses";
import { App } from "../../wails/app";
import type { UnityTempJunctionStatusDTO } from "../../wails/app";
import { UnityTempJunctionErr } from "../../utils/unityTempJunctionErrors";
import { showToast } from "../../utils/showToast";

const { t } = useI18n();

const status = ref<UnityTempJunctionStatusDTO | null>(null);
const actionErrorCode = ref("");
const statusErrorCode = ref("");
const actionLoading = ref(false);
const refreshLoading = ref(false);
const loadFailed = ref(false);
let loadGeneration = 0;
let actionGeneration = 0;
let refreshQueued = false;
let refreshPromise: Promise<void> | null = null;

const showSection = computed(
  () => !!status.value?.supported || (status.value == null && loadFailed.value),
);

const visibleError = computed(() => {
  if (
    actionErrorCode.value === UnityTempJunctionErr.VRCHAT_RUNNING &&
    status.value?.vrchatRunning
  ) {
    return statusErrorText.value;
  }
  if (
    (actionErrorCode.value === UnityTempJunctionErr.CACHE_UNSET ||
      actionErrorCode.value === UnityTempJunctionErr.SAME_DRIVE) &&
    showUnavailableReason.value
  ) {
    return statusErrorText.value;
  }
  return actionErrorText.value || statusErrorText.value;
});

const statusTagVariant = computed(() => {
  if (status.value?.kind === "junction") return "success";
  if (status.value?.kind === "broken" || status.value?.kind === "other")
    return "warning";
  return "neutral";
});

const statusTagLabel = computed(() => {
  if (status.value?.kind === "junction")
    return t("config.unityTempKindJunction");
  if (status.value?.kind === "broken") return t("config.unityTempKindBroken");
  if (status.value?.kind === "other") return t("config.unityTempKindOther");
  return t("config.unityTempKindNormal");
});

const statusPath = computed(() => {
  if (!status.value) return "";
  if (status.value.kind === "normal") return status.value.tempPath;
  const path = status.value.targetPath || status.value.tempPath;
  if (
    (status.value.kind === "junction" ||
      status.value.kind === "broken" ||
      status.value.kind === "other") &&
    status.value.targetPath
  ) {
    return t("config.unityTempLinkTarget", { path });
  }
  return path;
});

const unavailableMessage = computed(() => {
  if (status.value?.kind !== "normal" || status.value.available !== false) {
    return "";
  }
  switch (status.value.unavailableReason) {
    case "cache_unset":
    case "same_drive":
      return t("config.unityTempUnavailable");
    case "cache_unreadable":
      return t("config.unityTempErrCacheUnreadable");
    case "unsafe_cache":
      return t("config.unityTempErrUnsafeCache");
    default:
      return "";
  }
});

const showUnavailableReason = computed(
  () =>
    status.value?.kind === "normal" &&
    status.value.available === false &&
    (status.value.unavailableReason === "cache_unset" ||
      status.value.unavailableReason === "same_drive"),
);

const createDisabled = computed(
  () =>
    !status.value?.available ||
    !!status.value?.vrchatRunning ||
    actionLoading.value,
);

const removeDisabled = computed(
  () => !!status.value?.vrchatRunning || actionLoading.value,
);

function errorMessage(e: unknown): string {
  if (e instanceof Error) return e.message;
  if (typeof e === "string") return e;
  if (e && typeof e === "object" && "message" in e) {
    return String((e as { message: unknown }).message);
  }
  return "";
}

function classifyErrorCode(e: unknown): string {
  const msg = errorMessage(e);
  switch (msg) {
    case UnityTempJunctionErr.VRCHAT_RUNNING:
    case UnityTempJunctionErr.CACHE_UNSET:
    case UnityTempJunctionErr.SAME_DRIVE:
    case UnityTempJunctionErr.NOT_JUNCTION:
    case UnityTempJunctionErr.UNSUPPORTED:
    case UnityTempJunctionErr.UNSAFE_PATH:
    case UnityTempJunctionErr.FAILED:
    case UnityTempJunctionErr.RESTORE_FAILED:
      return msg;
    default:
      return UnityTempJunctionErr.FAILED;
  }
}

function classifyStatusErrorCode(e: unknown): string {
  if (errorMessage(e) === UnityTempJunctionErr.UNSUPPORTED) {
    return UnityTempJunctionErr.UNSUPPORTED;
  }
  return "status";
}

function errorText(code: string): string {
  switch (code) {
    case UnityTempJunctionErr.VRCHAT_RUNNING:
      return t("config.unityTempErrRunning");
    case UnityTempJunctionErr.CACHE_UNSET:
    case UnityTempJunctionErr.SAME_DRIVE:
      return t("config.unityTempUnavailable");
    case UnityTempJunctionErr.NOT_JUNCTION:
      return t("config.unityTempErrNotJunction");
    case UnityTempJunctionErr.UNSUPPORTED:
      return t("config.unityTempErrUnsupported");
    case UnityTempJunctionErr.UNSAFE_PATH:
    case UnityTempJunctionErr.FAILED:
    case UnityTempJunctionErr.RESTORE_FAILED:
      return t("config.unityTempErrGeneric");
    case "status":
      return t("config.unityTempErrStatus");
    default:
      return "";
  }
}

const actionErrorText = computed(() => errorText(actionErrorCode.value));
const statusErrorText = computed(() => errorText(statusErrorCode.value));

function applyStatus(next: UnityTempJunctionStatusDTO) {
  const previous = status.value;
  status.value = next;
  loadFailed.value = false;
  statusErrorCode.value = "";
  if (
    actionErrorCode.value === UnityTempJunctionErr.VRCHAT_RUNNING &&
    previous?.vrchatRunning &&
    !next.vrchatRunning
  ) {
    actionErrorCode.value = "";
  }
  if (
    (actionErrorCode.value === UnityTempJunctionErr.CACHE_UNSET ||
      actionErrorCode.value === UnityTempJunctionErr.SAME_DRIVE) &&
    previous?.available === false &&
    next.available
  ) {
    actionErrorCode.value = "";
  }
}

async function fetchStatusOnce() {
  const gen = loadGeneration;
  refreshLoading.value = true;
  try {
    const next = await App.getUnityTempJunctionStatus();
    if (gen !== loadGeneration) return;
    applyStatus(next);
  } catch (e) {
    if (gen !== loadGeneration) return;
    loadFailed.value = status.value == null;
    statusErrorCode.value = classifyStatusErrorCode(e);
  } finally {
    if (gen === loadGeneration) {
      refreshLoading.value = false;
    }
  }
}

async function refreshStatus() {
  if (refreshPromise) {
    refreshQueued = true;
    await refreshPromise;
    if (refreshQueued) {
      await refreshStatus();
    }
    return;
  }
  const gen = loadGeneration;
  refreshPromise = (async () => {
    try {
      do {
        refreshQueued = false;
        await fetchStatusOnce();
      } while (refreshQueued && gen === loadGeneration);
    } finally {
      refreshPromise = null;
    }
  })();
  await refreshPromise;
}

function onWindowFocus() {
  if (status.value?.supported === false) return;
  void refreshStatus();
}

function recheckStatus() {
  actionErrorCode.value = "";
  void refreshStatus();
}

function confirmMessage(text: string) {
  return h(
    "p",
    {
      class: "unity-temp-junction-confirm",
      style: { whiteSpace: "pre-line", wordBreak: "break-all", margin: "0" },
    },
    text,
  );
}

async function doCreate() {
  actionErrorCode.value = "";
  const current = status.value;
  if (!current?.available || current.vrchatRunning) return;
  try {
    await ElMessageBox.confirm(
      confirmMessage(
        t("config.unityTempCreateConfirm", {
          from: current.tempPath,
          to: current.candidatePath,
        }),
      ),
      t("common.confirm"),
      {
        confirmButtonText: t("config.unityTempCreateConfirmOk"),
        cancelButtonText: t("common.cancel"),
        type: "warning",
        cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
      },
    );
  } catch {
    return;
  }
  const gen = ++actionGeneration;
  actionLoading.value = true;
  try {
    await App.createUnityTempJunction();
    if (gen !== actionGeneration) return;
    showToast.success(t("config.unityTempCreateDone"));
    await refreshStatus();
  } catch (e) {
    if (gen !== actionGeneration) return;
    actionErrorCode.value = classifyErrorCode(e);
    await refreshStatus();
  } finally {
    if (gen === actionGeneration) {
      actionLoading.value = false;
    }
  }
}

async function doRemove() {
  actionErrorCode.value = "";
  const current = status.value;
  if (!current || current.vrchatRunning) return;
  try {
    await ElMessageBox.confirm(
      confirmMessage(
        t("config.unityTempRemoveConfirm", { path: current.tempPath }),
      ),
      t("common.confirm"),
      {
        confirmButtonText: t("config.unityTempRemove"),
        cancelButtonText: t("common.cancel"),
        type: "warning",
        cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
      },
    );
  } catch {
    return;
  }
  const gen = ++actionGeneration;
  actionLoading.value = true;
  try {
    await App.removeUnityTempJunction();
    if (gen !== actionGeneration) return;
    showToast.success(t("config.unityTempRemoveDone"));
    await refreshStatus();
  } catch (e) {
    if (gen !== actionGeneration) return;
    actionErrorCode.value = classifyErrorCode(e);
    await refreshStatus();
  } finally {
    if (gen === actionGeneration) {
      actionLoading.value = false;
    }
  }
}

onMounted(() => {
  window.addEventListener("focus", onWindowFocus);
  void refreshStatus();
});

onBeforeUnmount(() => {
  loadGeneration += 1;
  actionGeneration += 1;
  refreshQueued = false;
  window.removeEventListener("focus", onWindowFocus);
});

onUnmounted(() => {
  window.removeEventListener("focus", onWindowFocus);
});

defineExpose({ refreshStatus });
</script>

<style scoped>
.unity-temp-junction {
  margin-top: var(--space-block);
}

.unity-temp-junction-title {
  margin: 0 0 var(--space-inline-tight);
  font-weight: var(--font-weight-600);
}

.unity-temp-junction-alert {
  margin: var(--space-form-field) 0;
}

.unity-temp-junction-warnings {
  margin: 0;
  padding-left: var(--space-block);
}

.unity-temp-junction-status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
  margin: var(--space-form-field) 0;
}

.unity-temp-junction-path {
  margin: 0;
  word-break: break-all;
  color: var(--color-text-secondary);
}

.unity-temp-junction-reason {
  margin: 0 0 var(--space-form-field);
  color: var(--color-text-secondary);
}

.unity-temp-junction-actions {
  display: flex;
  gap: var(--space-action-group);
}
</style>
