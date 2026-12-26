<template>
  <SafeExternalUrlLink
    :url="url"
    allow-schemeless
    :title="url.trim()"
    :aria-label="ariaLabel"
    test-id="bio-link-chip"
    :data-site="site"
    link-class="bio-link-chip"
    text-class="bio-link-chip bio-link-chip--static"
  >
    <VtIcon size="compact" decorative>
      <BioLinkSiteIcon :site="site" />
    </VtIcon>
    <span class="bio-link-chip-label">{{ label }}</span>
  </SafeExternalUrlLink>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import BioLinkSiteIcon from "../icons/BioLinkSiteIcon.vue";
import SafeExternalUrlLink from "./SafeExternalUrlLink.vue";
import VtIcon from "./VtIcon.vue";
import { bioLinkHostname, detectBioLinkSite } from "../utils/bioLinkHost";

const props = defineProps<{
  url: string;
}>();

const { t } = useI18n();

const site = computed(() => detectBioLinkSite(props.url));

const label = computed(() => {
  const siteKey = site.value;
  if (siteKey !== "link") {
    return t(`userDetail.bioLinkSites.${siteKey}`);
  }
  return bioLinkHostname(props.url);
});

const ariaLabel = computed(() =>
  t("userDetail.bioLinkOpen", {
    site: label.value,
    url: props.url.trim(),
  }),
);
</script>

<style scoped>
:deep(.bio-link-chip) {
  display: inline-flex;
  align-items: center;
  gap: var(--space-inline-tight);
  max-width: 100%;
  padding: 0.2rem 0.55rem;
  border: 1px solid var(--color-border);
  border-radius: 999px;
  background: var(--color-bg-muted);
  color: var(--color-link);
  font-size: var(--font-size-14);
  line-height: var(--line-height-tight);
  text-decoration: none;
  cursor: pointer;
  transition:
    border-color 0.15s ease,
    background-color 0.15s ease;
}

:deep(a.bio-link-chip:hover) {
  border-color: color-mix(in srgb, var(--color-link) 45%, var(--color-border));
  background: color-mix(in srgb, var(--color-link) 8%, var(--color-bg-muted));
}

:deep(.bio-link-chip--static) {
  cursor: default;
  color: var(--color-text-secondary);
  text-decoration: none;
}

.bio-link-chip-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
