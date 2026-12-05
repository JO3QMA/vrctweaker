<template>
  <aside class="profiles-sidebar">
    <div class="sidebar-toolbar">
      <VtButton
        variant="tertiary"
        class="sidebar-toggle"
        data-testid="sidebar-toggle-btn"
        :aria-label="t('launcher.toggleSidebar')"
        :aria-expanded="open"
        @click="emit('toggle')"
      >
        <VtIcon size="default"><component :is="open ? Fold : Expand" /></VtIcon>
      </VtButton>
    </div>
    <VtButton
      v-show="open"
      variant="secondary"
      class="btn-add"
      @click="emit('addNew')"
    >
      {{ t("launcher.newProfile") }}
    </VtButton>
    <div v-show="open" class="profiles-list">
      <div
        v-for="p in profiles"
        :key="p.id"
        class="profile-card"
        :class="{ active: selectedId === p.id }"
        :data-testid="`profile-card-${p.id}`"
        @click="emit('select', p)"
      >
        <span class="profile-name">{{ p.name }}</span>
        <span
          v-if="p.id === dirtyProfileId"
          class="unsaved-dot"
          data-testid="unsaved-dot"
          :title="t('launcher.unsavedBanner')"
        />
        <VtTag v-if="p.isDefault" variant="primary" size="small">{{
          t("launcher.defaultTag")
        }}</VtTag>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { Expand, Fold } from "@element-plus/icons-vue";
import type { LaunchProfileDTO } from "../../wails/app";
import VtButton from "../VtButton.vue";
import VtIcon from "../VtIcon.vue";
import VtTag from "../VtTag.vue";

/**
 * プロファイル一覧のサイドバー。開閉状態・選択・未保存の表示は props で受け取り、
 * 操作は toggle / select / addNew として親へ通知する。
 */
defineProps<{
  profiles: LaunchProfileDTO[];
  selectedId: string | null;
  /** Unsaved launch profile edits を持つプロファイルの ID（なければ null）。 */
  dirtyProfileId: string | null;
  open: boolean;
}>();

const emit = defineEmits<{
  toggle: [];
  select: [profile: LaunchProfileDTO];
  addNew: [];
}>();

const { t } = useI18n();
</script>

<style scoped>
.profiles-sidebar {
  width: 200px;
  flex-shrink: 0;
  transition: width 0.15s ease;
}

.sidebar-toolbar {
  display: flex;
  margin-bottom: var(--space-action-group);
  align-items: center;
}

.sidebar-toggle {
  flex-shrink: 0;
}

.profiles-list {
  width: 100%;
}

.btn-add {
  width: 100%;
  margin-bottom: var(--space-action-group);
  border-style: dashed !important;
  color: var(--color-text-secondary) !important;
}

.btn-add:hover {
  color: var(--color-brand) !important;
}

.profile-card {
  padding: var(--space-form-field);
  margin-bottom: var(--space-action-group);
  background: var(--color-bg-elevated);
  border-radius: var(--radius);
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
  transition: background 0.15s;
}

.profile-card:hover,
.profile-card.active {
  background: var(--color-bg-muted);
}

.profile-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.unsaved-dot {
  width: var(--space-action-group);
  height: var(--space-action-group);
  border-radius: 50%;
  background: var(--color-warning);
  flex-shrink: 0;
}
</style>
