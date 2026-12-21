<template>
  <div class="self-profile-view route-scroll-root">
    <h1 class="page-title">{{ t("selfProfile.title") }}</h1>
    <VtAlert
      v-if="!isLoggedIn"
      variant="info"
      :title="t('selfProfile.loginRequired')"
      class="login-hint"
    >
      <router-link class="settings-link" to="/settings/account">
        {{ t("selfProfile.openSettings") }}
      </router-link>
    </VtAlert>
    <div v-else-if="loading" class="msg">{{ t("selfProfile.loading") }}</div>
    <VtAlert
      v-else-if="loadError && !selected"
      variant="warning"
      :title="loadError"
    />
    <div v-else-if="selected" class="detail-wrap">
      <VrcUserCacheDetail
        variant="self"
        :selected="selected"
        :refresh-loading="refreshLoading"
        :self-editing="editing"
        :self-save-loading="saveLoading"
        @refresh="onRefresh"
        @start-edit="editing = true"
        @cancel-edit="editing = false"
        @save-edit="onSaveEdit"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { formatError } from "../utils/formatError";
import { showToast } from "../utils/showToast";
import VrcUserCacheDetail from "../components/VrcUserCacheDetail.vue";
import VtAlert from "../components/VtAlert.vue";
import { useSessionUnlock } from "../composables/useSessionUnlock";
import { App, SELF_PROFILE_UPDATE_OUTCOME } from "../wails/app";
import type { UserCacheDTO } from "../wails/app";

const { t } = useI18n();
const { beginStartupUnlock } = useSessionUnlock();

const isLoggedIn = ref(false);
const loading = ref(true);
const refreshLoading = ref(false);
const saveLoading = ref(false);
const editing = ref(false);
const loadError = ref<string | null>(null);
const selected = ref<UserCacheDTO | null>(null);
let saveGen = 0;
let loadGen = 0;
let viewMounted = false;

function formatBackendError(e: unknown, fallback: string): string {
  if (e instanceof Error && e.message) return e.message;
  if (typeof e === "string" && e) return e;
  return fallback;
}

async function load(forceRefresh = false): Promise<void> {
  if (!isLoggedIn.value) {
    loading.value = false;
    selected.value = null;
    loadError.value = null;
    return;
  }
  loadError.value = null;
  if (forceRefresh) {
    refreshLoading.value = true;
  } else {
    loading.value = true;
  }
  const gen = ++loadGen;
  try {
    const row = await App.getSelfProfile(forceRefresh);
    if (gen !== loadGen) return;
    if (forceRefresh && (saveLoading.value || editing.value)) return;
    selected.value = row;
  } catch (e) {
    if (gen !== loadGen) return;
    if (forceRefresh && (saveLoading.value || editing.value)) return;
    selected.value = null;
    loadError.value = formatBackendError(e, t("selfProfile.loadFailed"));
  } finally {
    if (gen === loadGen) {
      loading.value = false;
      refreshLoading.value = false;
    }
  }
}

async function onRefresh(): Promise<void> {
  await load(true);
}

async function onSaveEdit(payload: {
  bio: string;
  bioLinks: string[];
  pronouns: string;
}): Promise<void> {
  const gen = ++saveGen;
  saveLoading.value = true;
  try {
    const result = await App.updateSelfProfile(payload);
    if (gen !== saveGen) return;
    if (result.user) {
      selected.value = result.user;
    } else if (result.outcome === SELF_PROFILE_UPDATE_OUTCOME.partialBioSaved) {
      try {
        const refreshed = await App.getSelfProfile(false);
        if (gen !== saveGen) return;
        selected.value = refreshed;
      } catch {
        /* keep prior selection */
      }
    }
    editing.value = false;
    loadGen++;
    if (result.outcome === SELF_PROFILE_UPDATE_OUTCOME.partialBioSaved) {
      showToast.warning(t("selfProfile.edit.savePartialBioOnly"));
    } else {
      showToast.success(t("selfProfile.edit.saveSuccess"));
    }
  } catch (e) {
    if (gen !== saveGen) return;
    showToast.error(formatError(e, t("selfProfile.edit.saveFailed")));
  } finally {
    if (gen === saveGen) {
      saveLoading.value = false;
    }
  }
}

onMounted(async () => {
  viewMounted = true;
  await beginStartupUnlock().catch(() => undefined);
  if (!viewMounted) return;
  isLoggedIn.value = await App.isLoggedIn();
  if (!viewMounted) return;
  await load();
});

onUnmounted(() => {
  viewMounted = false;
  saveGen++;
  loadGen++;
});
</script>

<style scoped>
.self-profile-view {
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.login-hint {
  margin-bottom: var(--space-block);
}

.settings-link {
  color: var(--color-link);
  text-decoration: none;
}

.settings-link:hover {
  text-decoration: underline;
}

.msg {
  padding: var(--space-block);
  color: var(--color-text-secondary);
}

.detail-wrap {
  flex: 1;
  min-height: 0;
  min-width: 0;
  width: 100%;
  align-self: stretch;
  display: flex;
  flex-direction: column;
}
</style>
