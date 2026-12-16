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
    <el-form-item :label="t('selfProfile.edit.pronouns')" prop="pronouns">
      <el-input
        v-model="model.pronouns"
        :maxlength="32"
        show-word-limit
        clearable
        data-testid="self-profile-edit-pronouns"
      />
    </el-form-item>
    <el-form-item :label="t('selfProfile.edit.bio')" prop="bio">
      <el-input
        v-model="model.bio"
        type="textarea"
        :rows="4"
        :maxlength="512"
        show-word-limit
        data-testid="self-profile-edit-bio"
      />
    </el-form-item>
    <el-form-item :label="t('selfProfile.edit.bioLinks')">
      <div class="bio-links-editor">
        <div
          v-for="(_link, index) in model.bioLinks"
          :key="index"
          class="bio-link-row"
        >
          <el-form-item
            :prop="`bioLinks.${index}`"
            :rules="bioLinkRules"
            class="bio-link-field"
          >
            <el-input
              v-model="model.bioLinks[index]"
              :placeholder="t('selfProfile.edit.bioLinkPlaceholder')"
              :data-testid="`self-profile-edit-bio-link-${index}`"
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
          v-if="model.bioLinks.length < maxBioLinks"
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
        to="/dashboard"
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
import { reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { FormInstance, FormItemRule } from "element-plus";
import VtButton from "./VtButton.vue";
import type { UserCacheDTO } from "../wails/app";
import { jsonStringArray } from "../utils/vrcUserCacheDisplay";

const MAX_BIO_LINKS = 3;
const MAX_BIO_RUNES = 512;
const MAX_PRONOUNS_RUNES = 32;

const props = defineProps<{
  initial: UserCacheDTO;
  saving?: boolean;
}>();

const emit = defineEmits<{
  cancel: [];
  save: [payload: { bio: string; bioLinks: string[]; pronouns: string }];
}>();

const { t } = useI18n();
const formRef = ref<FormInstance>();
const maxBioLinks = MAX_BIO_LINKS;

const model = reactive({
  bio: "",
  pronouns: "",
  bioLinks: [] as string[],
});

function syncFromInitial(user: UserCacheDTO) {
  model.bio = user.bio ?? "";
  model.pronouns = user.pronouns ?? "";
  const links = jsonStringArray(user.bioLinksJson);
  model.bioLinks = links.length > 0 ? [...links] : [""];
}

watch(
  () => props.initial,
  (user) => {
    if (user) syncFromInitial(user);
  },
  { immediate: true },
);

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
      try {
        const u = new URL(s);
        if (u.protocol !== "http:" && u.protocol !== "https:") {
          callback(new Error(t("selfProfile.edit.bioLinkInvalid")));
          return;
        }
      } catch {
        callback(new Error(t("selfProfile.edit.bioLinkInvalid")));
        return;
      }
      callback();
    },
    trigger: ["blur", "change"],
  },
];

function addBioLink() {
  if (model.bioLinks.length >= MAX_BIO_LINKS) return;
  model.bioLinks.push("");
}

function removeBioLink(index: number) {
  model.bioLinks.splice(index, 1);
  if (model.bioLinks.length === 0) {
    model.bioLinks.push("");
  }
}

async function onSave() {
  const form = formRef.value;
  if (!form) return;
  const valid = await form.validate().catch(() => false);
  if (!valid) return;
  const links = model.bioLinks.map((l) => l.trim()).filter(Boolean);
  emit("save", {
    bio: model.bio,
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
