<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 24 24"
    fill="currentColor"
    fill-rule="evenodd"
    :data-site="site"
  >
    <path :d="pathD" />
  </svg>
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
