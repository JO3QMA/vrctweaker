<template>
  <span class="bio-link-site-icon" :data-site="site" aria-hidden="true">
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
    >
      <path :d="pathD" />
    </svg>
  </span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import type { BioLinkSite } from "../utils/bioLinkHost";
import { BIO_LINK_SITE_ICON_PATHS } from "../utils/bioLinkSiteIconPaths";

const props = defineProps<{
  site: BioLinkSite;
}>();

const pathD = computed(() => BIO_LINK_SITE_ICON_PATHS[props.site]);
</script>

<style scoped>
.bio-link-site-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--icon-size-16);
  height: var(--icon-size-16);
  flex-shrink: 0;
}

.bio-link-site-icon svg {
  width: 100%;
  height: 100%;
}
</style>
