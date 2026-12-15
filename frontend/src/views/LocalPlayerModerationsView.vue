<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import VtAlert from "../components/VtAlert.vue";
import VtButton from "../components/VtButton.vue";
import { App } from "../wails/app";
import type {
  LocalPlayerModerationAccountDTO,
  LocalPlayerModerationEntryDTO,
  LocalPlayerModerationSaveEntryDTO,
  LocalPlayerModerationStatusDTO,
} from "../wails/app";
import { showToast } from "../utils/showToast";
import { moderationVrcUserIdRule } from "../utils/elFormRules";
import type { FormInstance, FormRules } from "element-plus";

type EditableRow = LocalPlayerModerationEntryDTO & {
  pendingDelete?: boolean;
  isNew?: boolean;
};

const { t } = useI18n();

const status = ref<LocalPlayerModerationStatusDTO | null>(null);
const accounts = ref<LocalPlayerModerationAccountDTO[]>([]);
const selectedAccountId = ref("");
const rows = ref<EditableRow[]>([]);
const searchQuery = ref("");
const loadError = ref("");
const loading = ref(false);
const saving = ref(false);
const addDialogVisible = ref(false);
const addFormRef = ref<FormInstance>();
const addForm = ref({ vrcUserId: "", state: "hide" as "hide" | "show" });

const addFormRules = computed<FormRules>(() => ({
  vrcUserId: [moderationVrcUserIdRule(t)],
}));

let loadSeq = 0;
let accountWatchSuspended = false;

const filteredRows = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  const visible = rows.value;
  if (!q) {
    return visible;
  }
  return visible.filter((r) => {
    const id = (r.vrcUserId ?? "").toLowerCase();
    const name = (r.displayName ?? "").toLowerCase();
    return id.includes(q) || name.includes(q);
  });
});

const pendingDeleteCount = computed(
  () => rows.value.filter((r) => r.pendingDelete).length,
);

const controlsDisabled = computed(() => loading.value || saving.value);

const dirty = ref(false);

const selectedAccountInList = computed(() =>
  accounts.value.some((a) => a.accountUserId === selectedAccountId.value),
);

const showMissingAccountFileHint = computed(
  () => Boolean(selectedAccountId.value.trim()) && !selectedAccountInList.value,
);

async function refreshStatus(): Promise<void> {
  status.value = await App.getLocalPlayerModerationStatus();
}

async function loadAccounts(): Promise<void> {
  accounts.value = await App.listLocalPlayerModerationAccounts();
  if (!selectedAccountId.value && accounts.value.length > 0) {
    selectedAccountId.value = accounts.value[0].accountUserId;
  }
}

async function loadEntries(): Promise<void> {
  const seq = ++loadSeq;
  if (!selectedAccountId.value.trim()) {
    rows.value = [];
    dirty.value = false;
    return;
  }
  loading.value = true;
  loadError.value = "";
  try {
    const account = selectedAccountId.value;
    const data = await App.listLocalPlayerModerationEntries(account);
    if (seq !== loadSeq) {
      return;
    }
    rows.value = (data ?? []).map((r) => ({ ...r }));
    dirty.value = false;
  } catch {
    if (seq !== loadSeq) {
      return;
    }
    loadError.value = t("avatarModerations.loadError");
    rows.value = [];
    dirty.value = false;
  } finally {
    if (seq === loadSeq) {
      loading.value = false;
    }
  }
}

async function bootstrap(): Promise<void> {
  loadError.value = "";
  accountWatchSuspended = true;
  try {
    await refreshStatus();
    if (status.value?.supported === false) {
      return;
    }
    await loadAccounts();
    if (!selectedAccountId.value) {
      const self = await App.getSelfProfile(false);
      if (self?.vrcUserId) {
        selectedAccountId.value = self.vrcUserId;
      }
    }
    await loadEntries();
  } catch {
    loadError.value = t("avatarModerations.loadError");
  } finally {
    accountWatchSuspended = false;
  }
}

onMounted(() => {
  void bootstrap();
});

watch(selectedAccountId, () => {
  if (accountWatchSuspended) {
    return;
  }
  void loadEntries();
});

function markDirty(): void {
  dirty.value = true;
}

function setRowState(row: EditableRow, state: string): void {
  if (row.isOpaque) return;
  row.state = state;
  markDirty();
}

function removeRow(row: EditableRow): void {
  if (row.pendingDelete) {
    row.pendingDelete = false;
    markDirty();
    return;
  }
  if (row.isNew) {
    rows.value = rows.value.filter((r) => r.rowId !== row.rowId);
  } else {
    row.pendingDelete = true;
  }
  markDirty();
}

function openAddDialog(): void {
  addForm.value = { vrcUserId: "", state: "hide" };
  addDialogVisible.value = true;
}

async function confirmAdd(): Promise<void> {
  const form = addFormRef.value;
  if (!form) return;
  try {
    await form.validate();
  } catch {
    return;
  }
  const id = addForm.value.vrcUserId.trim();
  if (rows.value.some((r) => !r.isOpaque && r.vrcUserId?.trim() === id)) {
    showToast.error(t("avatarModerations.duplicateUser"));
    return;
  }
  rows.value.push({
    rowId: `entry:new:${crypto.randomUUID()}`,
    vrcUserId: id,
    displayName: "",
    state: addForm.value.state,
    isOpaque: false,
    isNew: true,
  });
  addDialogVisible.value = false;
  markDirty();
}

function buildSavePayload(): LocalPlayerModerationSaveEntryDTO[] {
  const out: LocalPlayerModerationSaveEntryDTO[] = [];
  for (const row of rows.value) {
    if (row.pendingDelete) {
      out.push({
        rowId: row.rowId,
        vrcUserId: row.vrcUserId,
        state: row.state,
        rawValue: row.rawValue,
        isOpaque: row.isOpaque,
        omit: true,
      });
      continue;
    }
    const entry: LocalPlayerModerationSaveEntryDTO = {
      rowId: row.rowId,
      vrcUserId: row.vrcUserId,
      state: row.state,
      isOpaque: row.isOpaque,
      omit: false,
    };
    if (row.isOpaque || row.rawValue !== undefined) {
      entry.rawValue = row.rawValue;
    }
    out.push(entry);
  }
  return out;
}

async function save(): Promise<void> {
  if (!selectedAccountId.value.trim()) {
    showToast.error(t("avatarModerations.noAccount"));
    return;
  }
  saving.value = true;
  const snapshot = buildSavePayload();
  const account = selectedAccountId.value;
  try {
    await App.saveLocalPlayerModerationEntries(account, snapshot);
  } catch {
    showToast.error(t("avatarModerations.saveError"));
    saving.value = false;
    return;
  }
  saving.value = false;
  showToast.success(t("avatarModerations.saved"));
  try {
    await loadAccounts();
    await loadEntries();
    await refreshStatus();
  } catch {
    showToast.warning(t("avatarModerations.reloadAfterSave"));
  }
}

function stateLabel(state: string, raw?: string): string {
  switch (state) {
    case "hide":
      return t("avatarModerations.stateHide");
    case "show":
      return t("avatarModerations.stateShow");
    default:
      return t("avatarModerations.stateUnknown", { value: raw ?? "" });
  }
}
</script>

<template>
  <div class="avatar-moderations-view route-scroll-root">
    <h1 class="page-title">{{ t("avatarModerations.title") }}</h1>
    <p class="text-body-sm avatar-moderations-intro">
      {{ t("avatarModerations.intro") }}
      <code>{{
        status?.directory ||
        "%LocalAppData%Low\\VRChat\\VRChat\\LocalPlayerModerations\\"
      }}</code>
    </p>

    <VtAlert
      v-if="status?.supported === false"
      variant="info"
      :title="t('avatarModerations.unsupported')"
      data-testid="avatar-moderations-unsupported"
    />

    <template v-else>
      <VtAlert
        v-if="status?.vrchatRunning"
        variant="warning"
        :title="t('avatarModerations.vrchatRunningWarning')"
        class="avatar-moderations-alert"
        data-testid="avatar-moderations-vrchat-running"
      />
      <VtAlert
        v-if="loadError"
        variant="danger"
        :title="loadError"
        class="avatar-moderations-alert"
      />

      <el-card shadow="never" class="section-card">
        <div class="account-toolbar">
          <label class="text-body-sm" for="avatar-mod-account-select">
            {{ t("avatarModerations.accountLabel") }}
          </label>
          <el-select
            id="avatar-mod-account-select"
            v-model="selectedAccountId"
            filterable
            :allow-create="false"
            default-first-option
            :disabled="controlsDisabled"
            :placeholder="t('avatarModerations.accountPlaceholder')"
            class="account-select"
            data-testid="avatar-moderations-account"
          >
            <el-option
              v-for="acc in accounts"
              :key="acc.accountUserId"
              :label="acc.fileName"
              :value="acc.accountUserId"
            />
          </el-select>
          <VtButton
            variant="tertiary"
            data-testid="avatar-moderations-reload"
            :loading="loading"
            @click="bootstrap"
          >
            {{ t("common.refresh") }}
          </VtButton>
        </div>

        <div class="filter-toolbar">
          <el-input
            v-model="searchQuery"
            clearable
            :placeholder="t('avatarModerations.searchPlaceholder')"
            data-testid="avatar-moderations-search"
          />
          <VtButton
            variant="secondary"
            data-testid="avatar-moderations-add"
            :disabled="controlsDisabled"
            @click="openAddDialog"
          >
            {{ t("avatarModerations.addEntry") }}
          </VtButton>
          <VtButton
            variant="primary"
            data-testid="avatar-moderations-save"
            :loading="saving"
            :disabled="!dirty || controlsDisabled"
            @click="save"
          >
            {{ t("common.save") }}
          </VtButton>
        </div>

        <VtAlert
          v-if="showMissingAccountFileHint"
          variant="info"
          :title="t('avatarModerations.noAccountFile')"
          class="avatar-moderations-alert"
          data-testid="avatar-moderations-missing-file"
        />

        <VtAlert
          v-if="pendingDeleteCount > 0"
          variant="warning"
          :title="
            t('avatarModerations.pendingDeleteBanner', {
              count: pendingDeleteCount,
            })
          "
          class="avatar-moderations-alert"
          data-testid="avatar-moderations-pending-delete"
        />

        <div v-if="loading" class="vt-text-muted">
          {{ t("common.loading") }}
        </div>
        <el-table
          v-else
          :data="filteredRows"
          stripe
          size="small"
          class="avatar-moderations-table"
          data-testid="avatar-moderations-table"
          :empty-text="t('avatarModerations.empty')"
        >
          <el-table-column
            :label="t('avatarModerations.colUserId')"
            min-width="220"
          >
            <template #default="{ row }">
              <span
                class="mono"
                :class="{ 'row-pending-delete': row.pendingDelete }"
                >{{ row.vrcUserId || row.rowId }}</span
              >
            </template>
          </el-table-column>
          <el-table-column
            :label="t('avatarModerations.colDisplayName')"
            min-width="120"
          >
            <template #default="{ row }">
              {{ row.displayName || t("avatarModerations.displayNameUnknown") }}
            </template>
          </el-table-column>
          <el-table-column
            :label="t('avatarModerations.colState')"
            min-width="160"
          >
            <template #default="{ row }">
              <el-select
                v-if="!row.isOpaque"
                :model-value="row.state"
                size="small"
                data-testid="avatar-moderations-state"
                :disabled="controlsDisabled || row.pendingDelete"
                @update:model-value="
                  setRowState(row as EditableRow, String($event))
                "
              >
                <el-option
                  value="hide"
                  :label="t('avatarModerations.stateHide')"
                />
                <el-option
                  value="show"
                  :label="t('avatarModerations.stateShow')"
                />
                <el-option
                  v-if="row.state === 'unknown'"
                  value="unknown"
                  :label="stateLabel('unknown', row.rawValue)"
                />
              </el-select>
              <span v-else class="text-body-sm">{{
                t("avatarModerations.opaqueLine")
              }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('avatarModerations.colRaw')" width="72">
            <template #default="{ row }">
              {{ row.rawValue || "—" }}
            </template>
          </el-table-column>
          <el-table-column width="100" align="right">
            <template #default="{ row }">
              <VtButton
                :variant="row.pendingDelete ? 'secondary' : 'danger'"
                size="small"
                data-testid="avatar-moderations-delete"
                :disabled="controlsDisabled"
                @click="removeRow(row as EditableRow)"
              >
                {{
                  row.pendingDelete
                    ? t("avatarModerations.undoDelete")
                    : t("common.delete")
                }}
              </VtButton>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </template>

    <el-dialog
      v-model="addDialogVisible"
      :title="t('avatarModerations.addEntry')"
      width="420px"
      destroy-on-close
    >
      <el-form
        ref="addFormRef"
        :model="addForm"
        :rules="addFormRules"
        label-position="top"
      >
        <el-form-item
          :label="t('avatarModerations.colUserId')"
          prop="vrcUserId"
        >
          <el-input
            v-model="addForm.vrcUserId"
            data-testid="avatar-moderations-add-user-id"
          />
        </el-form-item>
        <el-form-item :label="t('avatarModerations.colState')">
          <el-radio-group v-model="addForm.state">
            <el-radio value="hide">{{
              t("avatarModerations.stateHide")
            }}</el-radio>
            <el-radio value="show">{{
              t("avatarModerations.stateShow")
            }}</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <VtButton variant="secondary" @click="addDialogVisible = false">
          {{ t("common.cancel") }}
        </VtButton>
        <VtButton
          variant="primary"
          data-testid="avatar-moderations-add-confirm"
          @click="confirmAdd"
        >
          {{ t("common.confirm") }}
        </VtButton>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.avatar-moderations-intro {
  margin-bottom: var(--space-block);
  color: var(--color-text-secondary);
}

.avatar-moderations-intro code {
  font-size: var(--font-size-12);
}

.avatar-moderations-alert {
  margin-bottom: var(--space-block);
}

.account-toolbar,
.filter-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-action-group);
  margin-bottom: var(--space-block);
}

.account-select {
  min-width: 280px;
  flex: 1;
}

.filter-toolbar .el-input {
  flex: 1;
  min-width: 200px;
}

.avatar-moderations-table {
  width: 100%;
}

.mono {
  font-family: var(--font-family-ui);
  font-size: var(--font-size-12);
}

.row-pending-delete {
  text-decoration: line-through;
  opacity: 0.65;
}
</style>
