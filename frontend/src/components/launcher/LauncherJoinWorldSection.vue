<template>
  <section class="join-world-section" data-testid="join-world-section">
    <h3 class="join-world-title">{{ t("launcher.joinWorldSection") }}</h3>
    <p class="join-world-lead text-body-sm">
      {{ t("launcher.joinWorldLead") }}
    </p>

    <el-form-item :label="t('launcher.joinWorldId')" prop="joinWorldId">
      <el-input
        v-model="launcherFormModel.joinWorldId"
        :placeholder="t('launcher.joinWorldIdPh')"
        data-testid="join-world-id-input"
      />
    </el-form-item>

    <el-form-item :label="t('launcher.instanceType')" prop="instanceType">
      <el-select
        v-model="launcherFormModel.instanceType"
        :placeholder="t('launcher.instanceTypePh')"
        data-testid="join-instance-type-select"
        @change="onInstanceTypeChange"
      >
        <el-option
          :label="t('launcher.instanceTypePublic')"
          :value="INSTANCE_TYPE_PUBLIC"
        />
        <el-option
          :label="t('launcher.instanceTypeFriendsPlus')"
          :value="INSTANCE_TYPE_FRIENDS_PLUS"
        />
        <el-option
          :label="t('launcher.instanceTypeFriends')"
          :value="INSTANCE_TYPE_FRIENDS"
        />
        <el-option
          :label="t('launcher.instanceTypeInvitePlus')"
          :value="INSTANCE_TYPE_INVITE_PLUS"
        />
        <el-option
          :label="t('launcher.instanceTypeInvite')"
          :value="INSTANCE_TYPE_INVITE"
        />
        <el-option
          :label="t('launcher.instanceTypeGroup')"
          :value="INSTANCE_TYPE_GROUP"
        />
      </el-select>
    </el-form-item>

    <el-form-item
      v-if="showOwnerField"
      :label="ownerFieldLabel"
      prop="instanceOwnerId"
    >
      <el-input
        v-model="launcherFormModel.instanceOwnerId"
        :placeholder="ownerFieldPlaceholder"
        data-testid="join-instance-owner-input"
      />
    </el-form-item>

    <el-form-item v-if="showGroupAccess" :label="t('launcher.groupAccessType')">
      <el-select
        v-model="launcherFormModel.groupAccessType"
        data-testid="join-group-access-select"
      >
        <el-option
          :label="t('launcher.groupAccessMembers')"
          :value="GROUP_ACCESS_MEMBERS"
        />
        <el-option
          :label="t('launcher.groupAccessPublic')"
          :value="GROUP_ACCESS_PUBLIC"
        />
        <el-option
          :label="t('launcher.groupAccessPlus')"
          :value="GROUP_ACCESS_PLUS"
        />
      </el-select>
    </el-form-item>

    <el-form-item :label="t('launcher.instanceRegion')">
      <el-select
        v-model="launcherFormModel.instanceRegion"
        data-testid="join-instance-region-select"
      >
        <el-option :label="t('launcher.regionAuto')" value="" />
        <el-option :label="t('launcher.regionJapan')" :value="REGION_JP" />
        <el-option
          :label="t('launcher.regionUsEast')"
          :value="REGION_US_EAST"
        />
        <el-option :label="t('launcher.regionUsWest')" :value="REGION_USW" />
        <el-option :label="t('launcher.regionEu')" :value="REGION_EU" />
      </el-select>
    </el-form-item>

    <el-form-item :label="t('launcher.instanceId')" prop="instanceId">
      <el-input
        v-model="launcherFormModel.instanceId"
        :placeholder="t('launcher.instanceIdPh')"
        data-testid="join-instance-id-input"
      />
    </el-form-item>

    <div class="join-world-actions">
      <VtButton
        variant="secondary"
        data-testid="join-world-paste-btn"
        @click="pasteLaunchLink"
      >
        {{ t("launcher.pasteLaunchLink") }}
      </VtButton>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, unref, type MaybeRef } from "vue";
import { useI18n } from "vue-i18n";
import type { FormInstance } from "element-plus";
import VtButton from "../VtButton.vue";
import type { LauncherFormModel } from "../../composables/useLauncherFormModel";
import { App } from "../../wails/app";
import { formatError } from "../../utils/formatError";
import { revalidateElFormField } from "../../utils/elFormValidate";
import { showToast } from "../../utils/showToast";
import {
  GROUP_ACCESS_MEMBERS,
  GROUP_ACCESS_PUBLIC,
  GROUP_ACCESS_PLUS,
  INSTANCE_TYPE_FRIENDS,
  INSTANCE_TYPE_FRIENDS_PLUS,
  INSTANCE_TYPE_GROUP,
  INSTANCE_TYPE_INVITE,
  INSTANCE_TYPE_INVITE_PLUS,
  INSTANCE_TYPE_PUBLIC,
  REGION_EU,
  REGION_JP,
  REGION_USW,
  REGION_US_EAST,
  applyJoinFieldsToLaunchArgs,
  normalizeJoinWorldDefaults,
  normalizeJoinWorldOnTypeChange,
  pickJoinWorldFields,
  syncSanitizedJoinWorldFields,
} from "../../utils/launcherJoinWorld";
import type { LaunchArgsParsedDTO } from "../../wails/app";

const props = defineProps<{
  formRef?: MaybeRef<FormInstance | undefined>;
}>();

const launchArgs = defineModel<LaunchArgsParsedDTO>("launchArgs", {
  required: true,
});
const launcherFormModel = defineModel<LauncherFormModel>("launcherFormModel", {
  required: true,
});

const { t } = useI18n();
const defaultOwnerId = ref("");

const effectiveType = computed(
  () => launcherFormModel.value.instanceType?.trim() || INSTANCE_TYPE_PUBLIC,
);

const showOwnerField = computed(
  () =>
    (launcherFormModel.value.joinWorldId ?? "").trim() !== "" &&
    effectiveType.value !== INSTANCE_TYPE_PUBLIC,
);

const showGroupAccess = computed(
  () => showOwnerField.value && effectiveType.value === INSTANCE_TYPE_GROUP,
);

const ownerFieldLabel = computed(() =>
  effectiveType.value === INSTANCE_TYPE_GROUP
    ? t("launcher.groupId")
    : t("launcher.instanceOwnerId"),
);

const ownerFieldPlaceholder = computed(() =>
  effectiveType.value === INSTANCE_TYPE_GROUP
    ? t("launcher.groupIdPh")
    : t("launcher.instanceOwnerIdPh"),
);

function revalidateJoinDependentFields() {
  const form = unref(props.formRef) as FormInstance | undefined;
  void revalidateElFormField(form, "instanceOwnerId");
  void revalidateElFormField(form, "instanceId");
}

function onInstanceTypeChange() {
  normalizeJoinWorldOnTypeChange(launcherFormModel.value, defaultOwnerId.value);
  syncSanitizedJoinWorldFields(launchArgs.value, launcherFormModel.value);
  revalidateJoinDependentFields();
}

watch(
  () =>
    [
      launcherFormModel.value.joinWorldId,
      launcherFormModel.value.instanceType,
    ] as const,
  () => {
    normalizeJoinWorldDefaults(launcherFormModel.value);
    revalidateJoinDependentFields();
  },
  { immediate: true },
);

async function pasteLaunchLink() {
  if (!navigator.clipboard?.readText) {
    showToast.error(t("launcher.pasteLaunchLinkError"));
    return;
  }
  let raw: string;
  try {
    raw = await navigator.clipboard.readText();
  } catch (e) {
    showToast.error(formatError(e, t("launcher.pasteLaunchLinkError")));
    return;
  }
  if (!raw.trim()) {
    showToast.warning(t("launcher.pasteLaunchLinkEmpty"));
    return;
  }
  try {
    const fields = await App.parseLaunchJoinInput(raw);
    launcherFormModel.value.joinWorldId = fields.joinWorldId ?? "";
    launcherFormModel.value.instanceId = fields.instanceId ?? "";
    launcherFormModel.value.instanceType =
      fields.instanceType || INSTANCE_TYPE_PUBLIC;
    launcherFormModel.value.instanceRegion = fields.instanceRegion ?? "";
    launcherFormModel.value.instanceOwnerId = fields.instanceOwnerId ?? "";
    launcherFormModel.value.groupAccessType =
      fields.groupAccessType || GROUP_ACCESS_MEMBERS;
    normalizeJoinWorldOnTypeChange(
      launcherFormModel.value,
      defaultOwnerId.value,
    );
    applyJoinFieldsToLaunchArgs(launchArgs.value, fields);
    Object.assign(
      launcherFormModel.value,
      pickJoinWorldFields(launchArgs.value),
    );
    revalidateJoinDependentFields();
    showToast.success(t("launcher.pasteLaunchLinkSuccess"));
  } catch (e) {
    showToast.error(formatError(e, t("launcher.pasteLaunchLinkError")));
  }
}

onMounted(async () => {
  try {
    const user = await App.getVRChatCurrentUser(false);
    if (user?.id?.startsWith("usr_")) {
      defaultOwnerId.value = user.id;
    }
  } catch {
    // optional default
  }
  normalizeJoinWorldDefaults(launcherFormModel.value);
});
</script>

<style scoped>
.join-world-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
  padding: var(--space-form-field);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md, 8px);
  background: var(--color-bg-muted);
}

.join-world-title {
  margin: 0;
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-600);
  color: var(--color-text-secondary);
}

.join-world-lead {
  margin: 0;
  color: var(--color-text-muted);
}

.join-world-actions {
  display: flex;
  gap: var(--space-action-group);
}
</style>
