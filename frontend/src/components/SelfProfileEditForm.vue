<template>
  <el-form
    ref="formRef"
    class="self-profile-edit-form"
    label-position="top"
    size="default"
    :model="model"
    :rules="rules"
    data-testid="self-profile-edit-form"
    @submit.prevent
  >
    <VtAlert
      v-if="bioLinksTrimmedFromCache"
      variant="warning"
      :title="t('selfProfile.edit.bioLinksTrimmedFromCache')"
      class="bio-links-trim-alert"
    />
    <el-form-item :label="t('selfProfile.edit.pronouns')" prop="pronouns">
      <el-input
        v-model="model.pronouns"
        :disabled="saving"
        clearable
        data-testid="self-profile-edit-pronouns"
      />
      <p class="field-rune-hint text-body-sm">
        {{ countRunes((model.pronouns ?? "").trim()) }} /
        {{ MAX_PRONOUNS_RUNES }}
      </p>
    </el-form-item>
    <el-form-item :label="t('selfProfile.edit.bio')" prop="bio">
      <el-input
        v-model="model.bio"
        type="textarea"
        :rows="4"
        :disabled="saving"
        data-testid="self-profile-edit-bio"
      />
      <p class="field-rune-hint text-body-sm">
        {{ countRunes(model.bio ?? "") }} / {{ MAX_BIO_RUNES }}
      </p>
    </el-form-item>
    <el-form-item :label="t('selfProfile.edit.bioLinks')">
      <div class="bio-links-editor">
        <div
          v-for="(row, index) in bioLinkRows"
          :key="row.id"
          class="bio-link-row"
        >
          <el-form-item
            :prop="`bioLinks.${index}`"
            :rules="bioLinkRules"
            class="bio-link-field"
          >
            <el-input
              v-model="row.value"
              :placeholder="t('selfProfile.edit.bioLinkPlaceholder')"
              :disabled="saving"
              :data-testid="`self-profile-edit-bio-link-${index}`"
              @input="syncBioLinkModelFromRows"
            />
          </el-form-item>
          <VtButton
            variant="tertiary"
            :data-testid="`self-profile-edit-bio-link-remove-${index}`"
            :disabled="saving"
            @click="removeBioLink(index)"
          >
            {{ t("selfProfile.edit.removeBioLink") }}
          </VtButton>
        </div>
        <VtButton
          v-if="bioLinkRows.length < maxBioLinks"
          variant="secondary"
          data-testid="self-profile-edit-bio-link-add"
          :disabled="saving"
          @click="addBioLink"
        >
          {{ t("selfProfile.edit.addBioLink") }}
        </VtButton>
      </div>
    </el-form-item>
    <p class="self-profile-status-hint text-body-sm">
      {{ t("selfProfile.edit.statusOnDashboard") }}
      <router-link
        :to="{ name: 'dashboard' }"
        class="dashboard-link"
        data-testid="self-profile-edit-dashboard-link"
      >
        {{ t("selfProfile.edit.openDashboard") }}
      </router-link>
    </p>
    <div class="self-profile-edit-actions">
      <VtButton
        variant="secondary"
        data-testid="self-profile-edit-cancel"
        :disabled="saving"
        @click="emit('cancel')"
      >
        {{ t("common.cancel") }}
      </VtButton>
      <VtButton
        variant="primary"
        data-testid="self-profile-edit-save"
        :loading="saving"
        :disabled="saving"
        @click="onSave"
      >
        {{ t("selfProfile.edit.save") }}
      </VtButton>
    </div>
  </el-form>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { FormInstance, FormItemRule } from "element-plus";
import VtAlert from "./VtAlert.vue";
import VtButton from "./VtButton.vue";
import type { UserCacheDTO } from "../wails/app";
import { normalizeSelfProfileBioLink } from "../utils/selfProfileBioLink";
import { jsonStringArray } from "../utils/vrcUserCacheDisplay";

const MAX_BIO_LINKS = 3;
const MAX_BIO_RUNES = 512;
const MAX_PRONOUNS_RUNES = 32;

type BioLinkRow = { id: number; value: string };

const props = withDefaults(
  defineProps<{
    initial: UserCacheDTO;
    saving?: boolean;
  }>(),
  { saving: false },
);

const saving = computed(() => props.saving);

const emit = defineEmits<{
  cancel: [];
  save: [payload: { bio: string; bioLinks: string[]; pronouns: string }];
}>();

const { t } = useI18n();
const formRef = ref<FormInstance>();
const maxBioLinks = MAX_BIO_LINKS;

let nextBioLinkRowId = 1;
const bioLinkRows = ref<BioLinkRow[]>([]);
const bioLinksTrimmedFromCache = ref(false);

const model = reactive({
  bio: "",
  pronouns: "",
  /** Mirrors bioLinkRows values for el-form prop paths. */
  bioLinks: [] as string[],
});

function syncBioLinkModelFromRows() {
  model.bioLinks = bioLinkRows.value.map((r) => r.value);
}

function syncFromInitial(user: UserCacheDTO) {
  bioLinksTrimmedFromCache.value = false;
  model.bio = user.bio ?? "";
  model.pronouns = user.pronouns ?? "";
  let links = jsonStringArray(user.bioLinksJson);
  if (links.length > MAX_BIO_LINKS) {
    bioLinksTrimmedFromCache.value = true;
    links = links.slice(0, MAX_BIO_LINKS);
  }
  const vals = links.length > 0 ? links : [""];
  bioLinkRows.value = vals.map((value) => ({
    id: nextBioLinkRowId++,
    value,
  }));
  syncBioLinkModelFromRows();
}

onMounted(() => {
  syncFromInitial(props.initial);
});

function countRunes(s: string): number {
  return [...s].length;
}

const rules = {
  bio: [
    {
      validator: (
        _r: unknown,
        value: string,
        callback: (e?: Error) => void,
      ) => {
        if (countRunes(value ?? "") > MAX_BIO_RUNES) {
          callback(
            new Error(
              t("formValidation.maxLength", { max: String(MAX_BIO_RUNES) }),
            ),
          );
          return;
        }
        callback();
      },
      trigger: ["blur", "change"],
    },
  ],
  pronouns: [
    {
      validator: (
        _r: unknown,
        value: string,
        callback: (e?: Error) => void,
      ) => {
        if (countRunes((value ?? "").trim()) > MAX_PRONOUNS_RUNES) {
          callback(
            new Error(
              t("formValidation.maxLength", {
                max: String(MAX_PRONOUNS_RUNES),
              }),
            ),
          );
          return;
        }
        callback();
      },
      trigger: ["blur", "change"],
    },
  ],
};

const bioLinkRules: FormItemRule[] = [
  {
    validator: (_rule, value, callback) => {
      const s = typeof value === "string" ? value.trim() : "";
      if (!s) {
        callback();
        return;
      }
      const normalized = normalizeSelfProfileBioLink(s);
      if (!normalized) {
        callback(new Error(t("selfProfile.edit.bioLinkInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  },
];

function addBioLink() {
  if (bioLinkRows.value.length >= MAX_BIO_LINKS) return;
  bioLinkRows.value.push({ id: nextBioLinkRowId++, value: "" });
  syncBioLinkModelFromRows();
}

function removeBioLink(index: number) {
  bioLinkRows.value.splice(index, 1);
  if (bioLinkRows.value.length === 0) {
    bioLinkRows.value.push({ id: nextBioLinkRowId++, value: "" });
  }
  syncBioLinkModelFromRows();
}

async function onSave() {
  syncBioLinkModelFromRows();
  const form = formRef.value;
  if (!form) return;
  const valid = await form.validate().catch(() => false);
  if (!valid) return;
  const links: string[] = [];
  for (const row of bioLinkRows.value) {
    const normalized = normalizeSelfProfileBioLink(row.value);
    if (normalized) links.push(normalized);
  }
  emit("save", {
    bio: model.bio.trim(),
    bioLinks: links,
    pronouns: model.pronouns.trim(),
  });
}
</script>

<style scoped>
.self-profile-edit-form {
  margin-top: var(--space-block);
}

.bio-links-editor {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
  width: 100%;
}

.bio-link-row {
  display: flex;
  gap: var(--space-action-group);
  align-items: flex-start;
}

.bio-link-field {
  flex: 1;
  margin-bottom: 0;
}

.field-rune-hint {
  margin: var(--space-inline) 0 0;
  color: var(--color-text-secondary);
}

.self-profile-status-hint {
  color: var(--color-text-secondary);
  margin: 0 0 var(--space-block);
}

.dashboard-link {
  color: var(--color-link);
  text-decoration: none;
}

.dashboard-link:hover {
  text-decoration: underline;
}

.self-profile-edit-actions {
  display: flex;
  gap: var(--space-action-group);
  flex-wrap: wrap;
  padding-bottom: var(--space-block);
}
</style>
