<template>
  <a
    v-if="safe"
    href="#"
    class="bio-link-chip"
    :title="url.trim()"
    :aria-label="ariaLabel"
    data-testid="bio-link-chip"
    :data-site="site"
    :data-external-url="safeHref"
    @click.prevent="onOpen"
  >
    <VtIcon size="compact" decorative>
      <BioLinkSiteIcon :site="site" />
    </VtIcon>
    <span class="bio-link-chip-label">{{ label }}</span>
  </a>
  <span
    v-else
    class="bio-link-chip bio-link-chip--static"
    data-testid="bio-link-chip"
    :data-site="site"
    :title="url.trim()"
  >
    <VtIcon size="compact" decorative>
      <BioLinkSiteIcon :site="site" />
    </VtIcon>
    <span class="bio-link-chip-label">{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import BioLinkSiteIcon from "./BioLinkSiteIcon.vue";
import VtIcon from "./VtIcon.vue";
import { openValidatedExternalHttpUrl } from "@/utils/openExternalHttpUrl";
import { formatError } from "@/utils/formatError";
import { showToast } from "@/utils/showToast";
import {
  bioLinkHostname,
  detectBioLinkSite,
} from "../utils/bioLinkHost";
import { parseSafeHttpUrl } from "@/utils/safeHttpUrl";

const props = defineProps<{
  url: string;
}>();

const { t } = useI18n();

const parsed = computed(() => parseSafeHttpUrl(props.url));
const safe = computed(() => parsed.value.ok);
const safeHref = computed(() =>
  parsed.value.ok ? parsed.value.href : undefined,
);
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

async function onOpen() {
  const href = safeHref.value;
  if (!href) {
    return;
  }
  try {
    const opened = await openValidatedExternalHttpUrl(href);
    if (!opened) {
      showToast.warning(t("userDetail.openExternalUrlError"));
    }
  } catch (e: unknown) {
    showToast.error(formatError(e, t("userDetail.openExternalUrlError")));
  }
}
</script>

<style scoped>
.bio-link-chip {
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

.bio-link-chip:hover {
  border-color: color-mix(
    in srgb,
    var(--color-link) 45%,
    var(--color-border)
  );
  background: color-mix(in srgb, var(--color-link) 8%, var(--color-bg-muted));
}

.bio-link-chip--static {
  cursor: default;
  color: var(--color-text-secondary);
}

.bio-link-chip-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>