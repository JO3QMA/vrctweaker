<template>
  <div class="editor-toolbar">
    <VtAlert
      v-if="isDirty"
      class="unsaved-banner"
      data-testid="unsaved-banner"
      variant="warning"
      :title="t('launcher.unsavedBanner')"
    />
    <div class="toolbar-actions">
      <VtButton variant="secondary" class="btn-launch" @click="emit('launch')">
        {{ t("launcher.launchWithThis") }}
      </VtButton>
      <VtButton variant="primary" class="btn-save" @click="emit('save')">
        {{ t("launcher.save") }}
      </VtButton>
      <VtButton
        variant="secondary"
        data-testid="duplicate-profile-btn"
        @click="emit('duplicate')"
      >
        {{ t("launcher.duplicate") }}
      </VtButton>
      <VtButton
        variant="danger"
        plain
        data-testid="delete-profile-btn"
        @click="emit('delete')"
      >
        {{ t("launcher.delete") }}
      </VtButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import VtAlert from "../VtAlert.vue";
import VtButton from "../VtButton.vue";

/**
 * エディタ上部のツールバー。Unsaved launch profile edits のバナーと、
 * Launch profile editor actions（Profile launch・明示保存・複製・削除）を並べる。
 */
defineProps<{
  isDirty: boolean;
}>();

const emit = defineEmits<{
  launch: [];
  save: [];
  duplicate: [];
  delete: [];
}>();

const { t } = useI18n();
</script>

<style scoped>
.editor-toolbar {
  display: flex;
  flex-direction: column;
  gap: var(--space-form-field);
  margin-bottom: var(--space-block);
}

.unsaved-banner {
  width: 100%;
}

.toolbar-actions {
  display: flex;
  gap: var(--space-action-group);
  justify-content: flex-end;
  flex-wrap: wrap;
  align-items: center;
}
</style>
