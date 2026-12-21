<template>
  <section
    v-if="cookieSupported || cookieActionError"
    class="cookie-section"
    data-testid="video-cookie-linkage"
    :aria-labelledby="cookieSupported ? 'ytdlp-cookie-heading' : undefined"
  >
    <template v-if="cookieSupported">
      <h2 id="ytdlp-cookie-heading" class="video-block-title">
        {{ t("video.cookieLinkage.section") }}
      </h2>
      <div class="cookie-alerts">
        <VtAlert
          v-if="cookieActionError"
          variant="danger"
          :title="cookieActionError"
          class="cookie-action-error"
        />
        <VtAlert
          variant="warning"
          class="cookie-always-warn"
          :title="t('video.cookieLinkage.alwaysWarn')"
        />
        <VtAlert
          v-if="!toolsEffectiveOfficial"
          variant="info"
          class="cookie-official-hint"
          data-testid="video-cookie-official-hint"
          :title="t('video.cookieLinkage.officialHint')"
        />
        <VtAlert
          v-if="cookieSourceKind === 'unsupported'"
          variant="warning"
          :title="t('video.cookieLinkage.unsupportedForm')"
        />
        <VtAlert
          v-if="showLinuxProtonCookieHint"
          variant="info"
          data-testid="video-cookie-linux-proton-hint"
          :title="t('video.cookieLinkage.linuxProtonHint')"
        />
      </div>
      <div class="cookie-switch-row">
        <div class="cookie-toggle-label">
          <span>{{ t("video.cookieLinkage.enableLabel") }}</span>
          <el-text type="info" size="small" class="hint block-hint">{{
            t("video.cookieLinkage.lockHint")
          }}</el-text>
        </div>
        <el-switch
          v-model="cookieEnabled"
          class="cookie-switch"
          data-testid="video-cookie-enable"
          :disabled="cookieBusy"
          :aria-label="t('video.cookieLinkage.enableLabel')"
          @change="onCookieEnableChange"
        />
      </div>
      <el-form
        ref="cookieFormRef"
        :model="cookieFormModel"
        :rules="cookieFormRules"
        label-position="top"
        size="default"
        class="cookie-form"
      >
        <el-form-item :label="t('video.cookieLinkage.sourceLabel')">
          <el-radio-group
            v-model="cookieDraftSource"
            data-testid="video-cookie-source"
            :disabled="cookieBusy"
            @change="onCookieSourceChange"
          >
            <el-radio-button value="browser">{{
              t("video.cookieLinkage.sourceBrowser")
            }}</el-radio-button>
            <el-radio-button value="file">{{
              t("video.cookieLinkage.sourceFile")
            }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item
          v-if="cookieDraftSource === 'browser'"
          :label="t('video.cookieLinkage.browserLabel')"
        >
          <el-select
            v-model="cookieDraftBrowser"
            data-testid="video-cookie-browser"
            :disabled="cookieBusy"
            @change="onCookieBrowserChange"
          >
            <el-option value="chrome" label="Chrome" />
            <el-option value="edge" label="Edge" />
            <el-option value="firefox" label="Firefox" />
          </el-select>
        </el-form-item>
        <el-form-item
          v-else
          :label="t('video.cookieLinkage.cookiesFileLabel')"
          prop="cookiesFilePath"
        >
          <div class="path-input-group">
            <el-input
              v-model="cookieFormModel.cookiesFilePath"
              data-testid="video-cookie-file-path"
              :placeholder="t('video.cookieLinkage.cookiesFilePh')"
              :disabled="cookieBusy"
              @change="onCookiePathChange"
            />
            <VtButton
              variant="secondary"
              data-testid="video-cookie-file-browse"
              :disabled="cookieBusy"
              @click="browseCookieFile"
            >
              {{ t("video.cookieLinkage.browse") }}
            </VtButton>
          </div>
        </el-form-item>
      </el-form>
    </template>
    <VtAlert
      v-else-if="cookieActionError"
      variant="danger"
      :title="cookieActionError"
      class="cookie-action-error cookie-unsupported-error"
    />
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import {
  ElMessageBox,
  type CheckboxValueType,
  type FormInstance,
  type FormRules,
} from "element-plus";
import VtAlert from "./VtAlert.vue";
import VtButton from "./VtButton.vue";
import {
  VT_BUTTON_DANGER_CONFIRM_CLASS,
  VT_BUTTON_SECONDARY_CANCEL_CLASS,
} from "./vtButtonClasses";
import { cookiesFilePathRule } from "../utils/elFormRules";
import { validateElForm } from "../utils/elFormValidate";
import { useValidatedFormA11y } from "../composables/useValidatedFormA11y";
import { App, type CookieLinkageStatusDTO } from "../wails/app";
import { cookieLinkageErrorI18nKey } from "../views/cookieLinkageErrors";
import { showToast } from "../utils/showToast";

const { t } = useI18n();

const cookieSupported = ref(false);
const cookieEnabled = ref(false);
const cookieBusy = ref(false);
const cookieActionError = ref("");
const cookieRiskAcknowledged = ref(false);
const cookieSourceKind = ref("");
const cookieDraftSource = ref<"browser" | "file">("browser");
const cookieDraftBrowser = ref("chrome");
const cookieDraftCookiesPath = ref("");
const cookieFormRef = ref<FormInstance>();
useValidatedFormA11y(cookieFormRef);
const cookieFormModel = reactive({ cookiesFilePath: "" });
const cookieFormRules = computed<FormRules>(() => ({
  cookiesFilePath:
    cookieDraftSource.value === "file" ? [cookiesFilePathRule(t)] : [],
}));
const toolsEffectiveOfficial = ref(true);
const showLinuxProtonCookieHint = ref(false);
let cookieViewGen = 0;

function isCookieViewStale(gen: number): boolean {
  return gen !== cookieViewGen;
}

function isMessageBoxDismiss(e: unknown): boolean {
  return e === "cancel" || e === "close" || e === "backdrop";
}

function userFacingCookieError(raw: string): string {
  if (!raw) return "";
  return t(cookieLinkageErrorI18nKey(raw));
}

function isFileDraftReadyForWrite(): boolean {
  return cookieFormModel.cookiesFilePath.trim() !== "";
}

function isBrowserFileKindSwitch(priorEffectiveKind: string): boolean {
  const to = cookieDraftSource.value;
  return (
    (priorEffectiveKind === "browser" && to === "file") ||
    (priorEffectiveKind === "file" && to === "browser")
  );
}

function revertDraftToEffective(
  priorEffectiveKind: string,
  priorDraftBrowser: string,
  priorDraftPath: string,
) {
  if (priorEffectiveKind === "file") {
    cookieDraftSource.value = "file";
    cookieDraftCookiesPath.value = priorDraftPath;
    cookieFormModel.cookiesFilePath = priorDraftPath;
  } else if (priorEffectiveKind === "browser") {
    cookieDraftSource.value = "browser";
    cookieDraftBrowser.value = priorDraftBrowser;
  }
}

function applyCookieStatus(st: CookieLinkageStatusDTO) {
  cookieSupported.value = !!st.supported;
  cookieEnabled.value = !!st.enabled;
  cookieRiskAcknowledged.value = !!st.riskAcknowledged;
  cookieSourceKind.value = st.sourceKind || "";
  if (st.sourceKind === "browser" && st.browser) {
    cookieDraftSource.value = "browser";
    cookieDraftBrowser.value = st.browser;
  } else if (st.sourceKind === "file" && st.cookiesFilePath) {
    cookieDraftSource.value = "file";
    cookieDraftCookiesPath.value = st.cookiesFilePath;
    cookieFormModel.cookiesFilePath = st.cookiesFilePath;
  } else if (st.sourceKind === "unsupported") {
    // keep draft; user picks v1 form to replace
  }
}

async function refreshCookieStatus(gen: number) {
  const st = await App.getYTDLPCookieLinkageStatus();
  if (isCookieViewStale(gen)) return;
  applyCookieStatus(st);
  try {
    const maintain = await App.getYTDLPMaintainStatus();
    if (isCookieViewStale(gen)) return;
    toolsEffectiveOfficial.value = !!maintain.effectiveOfficial;
  } catch {
    if (!isCookieViewStale(gen)) toolsEffectiveOfficial.value = true;
  }
}

async function ensureCookieRiskAck(gen: number): Promise<boolean> {
  if (cookieRiskAcknowledged.value) return true;
  await ElMessageBox.confirm(
    t("video.cookieLinkage.riskAckBody"),
    t("video.cookieLinkage.riskAckTitle"),
    {
      confirmButtonText: t("video.cookieLinkage.riskAckConfirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning",
      confirmButtonClass: VT_BUTTON_DANGER_CONFIRM_CLASS,
      cancelButtonClass: VT_BUTTON_SECONDARY_CANCEL_CLASS,
    },
  );
  if (isCookieViewStale(gen)) return false;
  await App.acknowledgeYTDLPCookieLinkageRisk();
  if (isCookieViewStale(gen)) return false;
  cookieRiskAcknowledged.value = true;
  return true;
}

async function writeCookieFromDraft(gen: number): Promise<boolean> {
  if (cookieDraftSource.value === "browser") {
    await App.setYTDLPCookieLinkageBrowser(cookieDraftBrowser.value);
  } else {
    if (!(await validateElForm(cookieFormRef.value))) {
      return false;
    }
    cookieDraftCookiesPath.value = cookieFormModel.cookiesFilePath;
    await App.setYTDLPCookieLinkageCookiesFile(cookieDraftCookiesPath.value);
  }
  if (isCookieViewStale(gen)) return false;
  await refreshCookieStatus(gen);
  return true;
}

async function refreshAfterError(gen: number) {
  try {
    await refreshCookieStatus(gen);
  } catch (refreshErr) {
    if (!isCookieViewStale(gen)) {
      cookieActionError.value = userFacingCookieError(
        refreshErr instanceof Error ? refreshErr.message : String(refreshErr),
      );
    }
  }
}

async function onCookieEnableChange(on: CheckboxValueType) {
  const desired = on === true;
  const gen = ++cookieViewGen;
  cookieBusy.value = true;
  cookieActionError.value = "";
  try {
    await ensureCookieRiskAck(gen);
    if (isCookieViewStale(gen)) return;
    if (desired) {
      if (!(await writeCookieFromDraft(gen))) {
        cookieEnabled.value = false;
        if (!isCookieViewStale(gen)) {
          showToast.error(t("video.cookieLinkage.errors.generic"));
        }
        return;
      }
    } else {
      await App.disableYTDLPCookieLinkage();
      if (isCookieViewStale(gen)) return;
      await refreshCookieStatus(gen);
    }
  } catch (e) {
    if (isCookieViewStale(gen)) return;
    cookieEnabled.value = !desired;
    if (isMessageBoxDismiss(e)) return;
    const message = userFacingCookieError(
      e instanceof Error ? e.message : String(e),
    );
    cookieActionError.value = message;
    showToast.error(message);
  } finally {
    if (!isCookieViewStale(gen)) cookieBusy.value = false;
  }
}

async function onCookieSourceChange() {
  if (!cookieEnabled.value) return;
  const priorEffectiveKind = cookieSourceKind.value;
  const priorDraftBrowser = cookieDraftBrowser.value;
  const priorDraftPath = cookieDraftCookiesPath.value;
  const gen = ++cookieViewGen;
  cookieBusy.value = true;
  cookieActionError.value = "";
  try {
    await ensureCookieRiskAck(gen);
    if (isCookieViewStale(gen)) return;
    if (
      isBrowserFileKindSwitch(priorEffectiveKind) &&
      cookieDraftSource.value === "file" &&
      !isFileDraftReadyForWrite()
    ) {
      await App.disableYTDLPCookieLinkage();
      if (isCookieViewStale(gen)) return;
      await refreshCookieStatus(gen);
      return;
    }
    if (!(await writeCookieFromDraft(gen))) {
      revertDraftToEffective(
        priorEffectiveKind,
        priorDraftBrowser,
        priorDraftPath,
      );
      await refreshCookieStatus(gen);
      if (!isCookieViewStale(gen)) {
        showToast.error(t("video.cookieLinkage.errors.generic"));
      }
      return;
    }
  } catch (e) {
    if (isCookieViewStale(gen)) return;
    if (isMessageBoxDismiss(e)) {
      revertDraftToEffective(
        priorEffectiveKind,
        priorDraftBrowser,
        priorDraftPath,
      );
      return;
    }
    const message = userFacingCookieError(
      e instanceof Error ? e.message : String(e),
    );
    cookieActionError.value = message;
    showToast.error(message);
    if (
      isBrowserFileKindSwitch(priorEffectiveKind) &&
      cookieDraftSource.value === "file" &&
      !isFileDraftReadyForWrite()
    ) {
      revertDraftToEffective(
        priorEffectiveKind,
        priorDraftBrowser,
        priorDraftPath,
      );
    } else {
      await refreshAfterError(gen);
    }
  } finally {
    if (!isCookieViewStale(gen)) cookieBusy.value = false;
  }
}

async function onCookieBrowserChange() {
  if (!cookieEnabled.value || cookieDraftSource.value !== "browser") return;
  await onCookieSourceChange();
}

async function onCookiePathChange() {
  if (!cookieEnabled.value || cookieDraftSource.value !== "file") return;
  await onCookieSourceChange();
}

function dirOfPath(p: string): string {
  if (!p) return "";
  const sep = p.includes("\\") ? "\\" : "/";
  const idx = p.lastIndexOf(sep);
  return idx >= 0 ? p.slice(0, idx) : "";
}

async function browseCookieFile() {
  const gen = ++cookieViewGen;
  cookieBusy.value = true;
  cookieActionError.value = "";
  try {
    const picked = await App.openFileDialog(
      t("video.cookieLinkage.browseTitle"),
      dirOfPath(cookieDraftCookiesPath.value),
      "*.txt",
    );
    if (!picked || isCookieViewStale(gen)) return;
    cookieDraftCookiesPath.value = picked;
    cookieFormModel.cookiesFilePath = picked;
    if (!cookieEnabled.value || cookieDraftSource.value !== "file") return;
    await ensureCookieRiskAck(gen);
    if (isCookieViewStale(gen)) return;
    if (!(await writeCookieFromDraft(gen))) return;
  } catch (e) {
    if (isCookieViewStale(gen)) return;
    if (isMessageBoxDismiss(e)) return;
    cookieActionError.value = userFacingCookieError(
      e instanceof Error ? e.message : String(e),
    );
    await refreshAfterError(gen);
  } finally {
    if (!isCookieViewStale(gen)) cookieBusy.value = false;
  }
}

onBeforeUnmount(() => {
  cookieViewGen++;
});

onMounted(async () => {
  try {
    showLinuxProtonCookieHint.value = !(await App.runtimeIsWindows());
  } catch {
    showLinuxProtonCookieHint.value = false;
  }
  try {
    await refreshCookieStatus(++cookieViewGen);
  } catch (e) {
    cookieActionError.value = userFacingCookieError(
      e instanceof Error ? e.message : String(e),
    );
  }
});
</script>

<style scoped>
.cookie-section {
  margin-top: var(--space-section);
  padding-top: var(--space-form-field);
  border-top: 1px solid var(--color-border);
  width: 100%;
}
.video-block-title {
  margin: 0 0 var(--space-form-field);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-600);
}
.cookie-alerts {
  margin-bottom: var(--space-form-field);
}
.cookie-alerts :deep(.el-alert) {
  margin-bottom: var(--space-form-field);
}
.cookie-alerts :deep(.el-alert:last-child) {
  margin-bottom: 0;
}
.cookie-unsupported-error {
  margin-bottom: 0;
}
.cookie-switch-row {
  display: flex;
  align-items: flex-start;
  gap: var(--space-block);
  margin-bottom: var(--space-action-group);
}
.cookie-toggle-label {
  flex: 1;
  min-width: 0;
}
.block-hint {
  display: block;
  margin-top: var(--space-inline-tight);
}
.cookie-switch {
  flex-shrink: 0;
  margin-top: var(--space-inline-tight);
}
.cookie-form {
  margin-top: var(--space-form-field);
}
.path-input-group {
  display: flex;
  gap: var(--space-action-group);
  align-items: center;
  flex-wrap: wrap;
  width: 100%;
}
.path-input-group :deep(.el-input) {
  flex: 1;
  min-width: 0;
}
.hint {
  color: var(--color-text-secondary);
}
</style>
