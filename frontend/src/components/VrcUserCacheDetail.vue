<template>
  <div
    v-if="selected"
    ref="detailRoot"
    class="friend-detail"
    :class="{
      'friend-detail--self': variant === 'self',
      'friend-detail--self-editing': variant === 'self' && selfEditing,
    }"
  >
    <el-card
      class="section-card friend-detail-card"
      shadow="never"
      :body-style="{ padding: 0 }"
    >
      <div
        class="detail-sticky-header"
        :class="{ visible: stickyHeaderVisible }"
      >
        <img
          v-if="avatarSrc"
          class="detail-sticky-avatar"
          :src="avatarSrc"
          alt=""
          width="32"
          height="32"
        />
        <div
          v-else
          class="detail-sticky-avatar detail-sticky-avatar--placeholder"
        />
        <div class="detail-sticky-main">
          <p class="detail-sticky-name">{{ selected.displayName }}</p>
          <VrcStatusTag :status="selected.status" />
        </div>
      </div>
      <div class="profile-hero">
        <div class="profile-banner" aria-hidden="true">
          <img
            v-if="bannerSrc"
            class="profile-banner-img"
            :src="bannerSrc"
            alt=""
          />
          <div v-else class="profile-banner-fallback" />
        </div>
        <div class="profile-toolbar">
          <div class="profile-avatar-wrap">
            <img
              v-if="avatarSrc"
              class="profile-avatar"
              :src="avatarSrc"
              alt=""
              width="88"
              height="88"
            />
            <div v-else class="profile-avatar profile-avatar--placeholder" />
          </div>
          <div v-if="variant !== 'self'" class="profile-toolbar-actions">
            <el-checkbox
              :model-value="selected.isFavorite"
              @update:model-value="onFavoriteUpdate"
            >
              {{ t("userDetail.favorite") }}
            </el-checkbox>
          </div>
        </div>
      </div>

      <div class="profile-body">
        <div ref="nameAnchor" class="profile-name-row">
          <h2 class="profile-display-name">{{ selected.displayName }}</h2>
          <VtButton
            variant="primary"
            link
            :title="t('userDetail.copyDisplayName')"
            :aria-label="t('userDetail.copyDisplayName')"
            data-testid="friend-copy-display-name"
            class="profile-copy-name"
            @click="copyDisplayName(selected.displayName)"
          >
            <VtIcon size="default"><CopyDocument /></VtIcon>
          </VtButton>
        </div>
        <p v-if="selected.username" class="profile-handle">
          @{{ selected.username }}
        </p>
        <div class="profile-status-row">
          <VrcStatusTag :status="selected.status" />
          <span v-if="selected.statusDescription" class="profile-status-desc">{{
            selected.statusDescription
          }}</span>
        </div>
        <SelfProfileEditForm
          v-if="variant === 'self' && selfEditing && selected"
          :initial="selected"
          :saving="selfSaveLoading"
          @cancel="emit('cancelEdit')"
          @save="(payload) => emit('saveEdit', payload)"
        />
        <template v-else>
          <p
            v-if="selected.pronouns"
            class="profile-pronouns text-body-sm"
            data-testid="profile-pronouns"
          >
            <span class="profile-pronouns-label">{{
              t("userDetail.pronouns")
            }}</span>
            {{ selected.pronouns }}
          </p>
          <p v-if="selected.bio" class="profile-bio multiline">
            {{ selected.bio }}
          </p>
          <ul v-if="bioLinks.length" class="profile-bio-links" role="list">
            <li v-for="(u, i) in bioLinks" :key="`${i}-${u}`">
              <VrcBioLinkChip :url="u" />
            </li>
          </ul>
        </template>
      </div>

      <div class="profile-details-wrap">
        <el-tabs
          v-model="detailTab"
          class="profile-detail-tabs"
          :class="{ 'profile-detail-tabs--self': variant === 'self' }"
        >
          <el-tab-pane :label="t('userDetail.tabDetail')" name="detail">
            <div v-if="variant === 'self'" class="self-profile-actions">
              <VtButton
                v-if="!selfEditing"
                variant="secondary"
                data-testid="self-profile-edit"
                :disabled="refreshLoading"
                @click="emit('startEdit')"
              >
                {{ t("selfProfile.edit.open") }}
              </VtButton>
              <VtButton
                variant="primary"
                data-testid="self-profile-refresh"
                :loading="refreshLoading"
                :disabled="selfEditing"
                @click="emit('refresh')"
              >
                {{ t("selfProfile.refresh") }}
              </VtButton>
            </div>
            <el-descriptions :column="1" border size="small">
              <el-descriptions-item
                v-if="selected.state"
                :label="t('userDetail.state')"
              >
                {{ selected.state }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="locationLabel"
                :label="t('userDetail.location')"
              >
                <span class="mono wrap">{{ locationLabel }}</span>
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.developerType"
                :label="t('userDetail.developerType')"
              >
                {{ selected.developerType }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.lastPlatform || selected.platform"
                :label="t('userDetail.platform')"
              >
                {{
                  [selected.platform, selected.lastPlatform]
                    .filter(Boolean)
                    .join(" / ")
                }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="formattedLastLogin"
                :label="t('userDetail.lastLogin')"
              >
                {{ formattedLastLogin }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="formattedLastActivity"
                :label="t('userDetail.lastActivity')"
              >
                {{ formattedLastActivity }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="formattedLastMobile"
                :label="t('userDetail.lastMobile')"
              >
                {{ formattedLastMobile }}
              </el-descriptions-item>
              <el-descriptions-item
                v-if="jsonStringArray(selected.tagsJson).length"
                :label="t('userDetail.tags')"
              >
                <VrcUserTagChip
                  v-for="tag in jsonStringArray(selected.tagsJson)"
                  :key="tag"
                  :tag="tag"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="jsonStringArray(selected.currentAvatarTagsJson).length"
                :label="t('userDetail.avatarTags')"
              >
                <VrcUserTagChip
                  v-for="tag in jsonStringArray(selected.currentAvatarTagsJson)"
                  :key="tag"
                  :tag="tag"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.currentAvatarImageUrl"
                :label="t('userDetail.avatarImageUrl')"
              >
                <SafeExternalUrlLink
                  :url="selected.currentAvatarImageUrl"
                  link-class="wrap"
                  test-id="profile-avatar-image-url"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.userIcon"
                :label="t('userDetail.userIconUrl')"
              >
                <SafeExternalUrlLink
                  :url="selected.userIcon"
                  link-class="wrap"
                  test-id="profile-user-icon-url"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.imageUrl"
                :label="t('userDetail.imageUrl')"
              >
                <SafeExternalUrlLink
                  :url="selected.imageUrl"
                  link-class="wrap"
                  test-id="profile-image-url"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.profilePicOverride"
                :label="t('userDetail.profilePicOverride')"
              >
                <SafeExternalUrlLink
                  :url="selected.profilePicOverride"
                  link-class="wrap"
                  test-id="profile-pic-override-url"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.profilePicOverrideThumbnail"
                :label="t('userDetail.profilePicThumb')"
              >
                <SafeExternalUrlLink
                  :url="selected.profilePicOverrideThumbnail"
                  link-class="wrap"
                  test-id="profile-pic-override-thumb-url"
                />
              </el-descriptions-item>
              <el-descriptions-item
                v-if="selected.friendKey"
                :label="t('userDetail.friendKey')"
              >
                <span class="mono wrap">{{ selected.friendKey }}</span>
              </el-descriptions-item>
              <el-descriptions-item
                v-if="formattedCacheUpdated"
                :label="t('userDetail.cacheUpdated')"
              >
                {{ formattedCacheUpdated }}
              </el-descriptions-item>
            </el-descriptions>
          </el-tab-pane>
          <el-tab-pane
            v-if="variant !== 'self'"
            :label="t('userDetail.tabEncounters')"
            name="encounters"
            lazy
          >
            <EncounterHistoryList
              mode="user"
              :user-id="selected.vrcUserId"
              hide-display-name-column
            />
          </el-tab-pane>
          <el-tab-pane
            v-if="variant !== 'self'"
            :label="t('userDetail.tabAvatars')"
            name="avatars"
            lazy
          >
            <FriendAvatarList :user-id="selected.vrcUserId" />
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { CopyDocument } from "@element-plus/icons-vue";
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import EncounterHistoryList from "./EncounterHistoryList.vue";
import FriendAvatarList from "./FriendAvatarList.vue";
import VrcBioLinkChip from "./VrcBioLinkChip.vue";
import VrcStatusTag from "./VrcStatusTag.vue";
import VrcUserTagChip from "./VrcUserTagChip.vue";
import VtButton from "./VtButton.vue";
import VtIcon from "./VtIcon.vue";
import SafeExternalUrlLink from "./SafeExternalUrlLink.vue";
import SelfProfileEditForm from "./SelfProfileEditForm.vue";
import type { UserCacheDTO } from "../wails/app";
import { appLocaleToBcp47 } from "../i18n";
import { formatVrcUserCacheDateTime } from "../utils/formatVrcUserCacheDateTime";
import {
  copyDisplayName,
  friendDetailStickyHeaderVisible,
  friendLocationLabel,
  friendProfileBannerUrl,
  friendThumbUrl,
  jsonStringArray,
} from "../utils/vrcUserCacheDisplay";

const { t, locale } = useI18n();

const props = withDefaults(
  defineProps<{
    selected: UserCacheDTO | null;
    variant?: "default" | "self";
    refreshLoading?: boolean;
    selfEditing?: boolean;
    selfSaveLoading?: boolean;
  }>(),
  {
    variant: "default",
    refreshLoading: false,
    selfEditing: false,
    selfSaveLoading: false,
  },
);

const detailTab = ref<"detail" | "encounters" | "avatars">("detail");

const detailRoot = ref<HTMLElement | null>(null);
const nameAnchor = ref<HTMLElement | null>(null);
const stickyHeaderVisible = ref(false);

let cardBodyScrollEl: HTMLElement | null = null;

function getCardBodyEl(): HTMLElement | null {
  return detailRoot.value?.querySelector(".el-card__body") ?? null;
}

/** Self profile scrolls `.route-scroll-root`; friends scroll inside `.el-card__body`. */
function getScrollContainer(): HTMLElement | null {
  if (props.variant === "self") {
    const root = detailRoot.value?.closest(".route-scroll-root");
    if (root instanceof HTMLElement) {
      return root;
    }
    return getCardBodyEl();
  }
  return getCardBodyEl();
}

function detachCardBodyScroll() {
  if (cardBodyScrollEl) {
    cardBodyScrollEl.removeEventListener("scroll", onScroll);
    cardBodyScrollEl = null;
  }
}

function attachCardBodyScroll() {
  detachCardBodyScroll();
  const container = getScrollContainer();
  if (!container) return;
  cardBodyScrollEl = container;
  container.addEventListener("scroll", onScroll, { passive: true });
}

const emit = defineEmits<{
  favoriteChange: [user: UserCacheDTO, isFavorite: boolean];
  refresh: [];
  startEdit: [];
  cancelEdit: [];
  saveEdit: [payload: { bio: string; bioLinks: string[]; pronouns: string }];
}>();

const bannerSrc = computed(() =>
  props.selected ? friendProfileBannerUrl(props.selected) : undefined,
);

const avatarSrc = computed(() =>
  props.selected ? friendThumbUrl(props.selected) : undefined,
);

const locationLabel = computed(() =>
  props.selected ? friendLocationLabel(props.selected.location) : "",
);

const calendarLocale = computed(() => appLocaleToBcp47(String(locale.value)));

const bioLinks = computed(() =>
  props.selected
    ? jsonStringArray(props.selected.bioLinksJson).filter(
        (u) => u.trim() !== "",
      )
    : [],
);

function formatCacheField(raw: string | undefined): string | null {
  return formatVrcUserCacheDateTime(raw, calendarLocale.value);
}

const formattedLastLogin = computed(() =>
  props.selected ? formatCacheField(props.selected.lastLogin) : null,
);
const formattedLastActivity = computed(() =>
  props.selected ? formatCacheField(props.selected.lastActivity) : null,
);
const formattedLastMobile = computed(() =>
  props.selected ? formatCacheField(props.selected.lastMobile) : null,
);
const formattedCacheUpdated = computed(() =>
  props.selected ? formatCacheField(props.selected.lastUpdated) : null,
);

function onFavoriteUpdate(val: boolean | string | number | undefined) {
  const f = props.selected;
  if (!f) return;
  emit("favoriteChange", f, Boolean(val));
}

function updateStickyHeaderVisibility() {
  const container = getScrollContainer();
  const anchor = nameAnchor.value;
  if (!container || !anchor) return;
  const containerRect = container.getBoundingClientRect();
  const anchorRect = anchor.getBoundingClientRect();
  stickyHeaderVisible.value = friendDetailStickyHeaderVisible({
    scrollTop: container.scrollTop,
    anchorTopViewport: anchorRect.top,
    bodyTopViewport: containerRect.top,
  });
}

function onScroll() {
  updateStickyHeaderVisibility();
}

watch(detailTab, () => {
  void nextTick(() => updateStickyHeaderVisibility());
});

watch(
  () => props.selected?.vrcUserId,
  () => {
    detailTab.value = "detail";
  },
);

watch(
  () => props.selected,
  async (sel, prev) => {
    detachCardBodyScroll();
    stickyHeaderVisible.value = false;
    if (!sel) return;
    await nextTick();
    attachCardBodyScroll();
    const container = getScrollContainer();
    if (container && (!prev || prev.vrcUserId !== sel.vrcUserId)) {
      container.scrollTop = 0;
    }
    updateStickyHeaderVisibility();
  },
  { immediate: true },
);

onMounted(() => {
  void nextTick(() => updateStickyHeaderVisibility());
});

onUnmounted(() => {
  detachCardBodyScroll();
});
</script>

<style scoped>
.friend-detail {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.friend-detail-card {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  margin-bottom: 0;
}

.friend-detail-card :deep(.el-card__body) {
  flex: 1;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
}

/* Self profile on /me: page (.route-scroll-root) scrolls; card grows with content. */
.friend-detail--self {
  overflow: visible;
}

.friend-detail--self .friend-detail-card {
  flex: 0 1 auto;
}

.friend-detail--self .friend-detail-card :deep(.el-card__body) {
  flex: none;
  min-height: auto;
  overflow: visible;
}

.friend-detail--self-editing .profile-body,
.friend-detail--self-editing .profile-details-wrap {
  padding-bottom: var(--space-page);
}

.detail-sticky-header {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: var(--space-action-group);
  box-sizing: border-box;
  max-height: 0;
  min-height: 0;
  padding: 0 var(--space-form-field);
  overflow: hidden;
  border-bottom: 0 solid var(--color-border);
  background: color-mix(in srgb, var(--color-bg-elevated) 92%, #000);
  backdrop-filter: blur(6px);
  opacity: 0;
  transform: translateY(calc(-1 * var(--space-inline-tight)));
  pointer-events: none;
  transition:
    max-height 0.2s ease,
    opacity 0.15s ease,
    transform 0.15s ease,
    padding 0.2s ease,
    border-bottom-width 0.2s ease;
}

.detail-sticky-header.visible {
  max-height: 3.5rem;
  padding: var(--space-action-group) var(--space-form-field);
  border-bottom-width: 1px;
  opacity: 1;
  transform: translateY(0);
  pointer-events: auto;
}

.detail-sticky-avatar {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  object-fit: cover;
  flex-shrink: 0;
}

.detail-sticky-avatar--placeholder {
  background: var(--el-fill-color-light);
  border: 1px solid var(--color-border);
}

.detail-sticky-main {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: var(--space-inline-tight);
}

.detail-sticky-name {
  margin: 0;
  max-width: 22rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-700);
  color: var(--color-text-primary);
}

.profile-hero {
  position: relative;
}

.profile-banner {
  position: relative;
  height: 120px;
  overflow: hidden;
  background: linear-gradient(
    145deg,
    var(--el-fill-color-dark) 0%,
    var(--el-fill-color-darker, #1a1a1a) 100%
  );
}

.profile-banner-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.profile-banner-fallback {
  width: 100%;
  height: 100%;
  background: linear-gradient(
    160deg,
    color-mix(in srgb, var(--el-color-primary) 35%, transparent),
    var(--el-fill-color-dark)
  );
}

.profile-toolbar {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--space-form-field);
  padding: 0 var(--space-block);
  margin-top: -44px;
  position: relative;
  z-index: 1;
}

.profile-avatar-wrap {
  flex-shrink: 0;
}

.profile-avatar {
  display: block;
  width: 88px;
  height: 88px;
  border-radius: 12px;
  object-fit: cover;
  border: 3px solid var(--color-bg-elevated);
  box-sizing: border-box;
  background: var(--color-bg-elevated);
}

.profile-avatar--placeholder {
  background: var(--el-fill-color-light);
  border-style: solid;
}

.profile-toolbar-actions {
  padding-bottom: var(--space-inline-tight);
}

.profile-body {
  padding: var(--space-form-field) var(--space-block) var(--space-block);
}

.profile-name-row {
  display: flex;
  align-items: center;
  gap: var(--space-inline-tight);
  flex-wrap: wrap;
}

.profile-display-name {
  margin: 0;
  font-size: var(--font-size-20);
  font-weight: var(--font-weight-700);
  line-height: var(--line-height-tight);
  color: var(--color-text-primary);
}

.profile-copy-name {
  flex-shrink: 0;
}

.profile-handle {
  margin: var(--space-inline-tight) 0 0;
  font-size: var(--font-size-14);
  color: var(--color-text-secondary);
}

.profile-status-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-inline-tight) var(--space-action-group);
  margin-top: var(--space-action-group);
}

.profile-status-desc {
  font-size: var(--font-size-14);
  color: var(--color-text-secondary);
}

.profile-pronouns {
  margin: var(--space-action-group) 0 0;
  color: var(--color-text-primary);
}

.profile-pronouns-label {
  color: var(--color-text-secondary);
  margin-right: var(--space-inline-tight);
}

.profile-bio {
  margin: var(--space-form-field) 0 0;
  font-size: var(--font-size-14);
  line-height: var(--line-height-normal);
  color: var(--color-text-primary);
}

.profile-bio-links {
  margin: var(--space-action-group) 0 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-inline-tight);
  font-size: var(--font-size-14);
}

.profile-bio-links li {
  max-width: 100%;
  min-width: 0;
}

.profile-details-wrap {
  padding: 0 var(--space-block) var(--space-block);
  min-height: 0;
}

.profile-detail-tabs {
  min-height: 0;
}

.profile-detail-tabs--self :deep(.el-tabs__header) {
  display: none;
}

.self-profile-actions {
  margin-bottom: var(--space-form-field);
}

.profile-detail-tabs :deep(.el-tabs__header) {
  margin-bottom: var(--space-form-field);
}

.profile-detail-tabs :deep(.el-tabs__content),
.profile-detail-tabs :deep(.el-tab-pane) {
  min-height: 0;
}

.mono {
  font-family: ui-monospace, monospace;
  font-size: var(--font-size-14);
}

.wrap {
  word-break: break-all;
}

.multiline {
  white-space: pre-wrap;
}
</style>
