<template>
  <a
    v-if="safe"
    href="#"
    class="safe-external-url-link"
    :class="linkClass"
    :title="title"
    :aria-label="ariaLabel"
    :data-testid="testId"
    :data-external-url="safeHref"
    :data-site="dataSite"
    @click.prevent="onOpen"
  >
    <slot>{{ display }}</slot>
  </a>
  <span
    v-else
    :class="textClass"
    :data-testid="testId ? `${testId}-text` : undefined"
    :data-site="dataSite"
  >
    <slot>{{ display }}</slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { openExternalHttpUrlWithToast } from "@/utils/openExternalHttpUrlWithToast";
import {
  parseSafeHttpUrl,
  parseSafeHttpUrlAllowSchemeless,
} from "@/utils/safeHttpUrl";

const { t } = useI18n();

const props = withDefaults(
  defineProps<{
    url: string;
    /** Visible label; defaults to url. */
    label?: string;
    title?: string;
    ariaLabel?: string;
    linkClass?: string;
    textClass?: string;
    testId?: string;
    /** When true, `example.com` is treated as `https://example.com`. */
    allowSchemeless?: boolean;
    dataSite?: string;
  }>(),
  {
    label: undefined,
    title: undefined,
    ariaLabel: undefined,
    linkClass: "",
    textClass: "wrap",
    testId: undefined,
    allowSchemeless: false,
    dataSite: undefined,
  },
);

const display = computed(() => props.label ?? props.url);
const parsed = computed(() =>
  props.allowSchemeless
    ? parseSafeHttpUrlAllowSchemeless(props.url)
    : parseSafeHttpUrl(props.url),
);
const safe = computed(() => parsed.value.ok);
const safeHref = computed(() =>
  parsed.value.ok ? parsed.value.href : undefined,
);

async function onOpen() {
  const href = safeHref.value;
  if (!href) {
    return;
  }
  await openExternalHttpUrlWithToast(
    href,
    t("userDetail.openExternalUrlError"),
  );
}
</script>

<style scoped>
.safe-external-url-link {
  color: var(--color-link);
  text-decoration: underline;
  cursor: pointer;
}
</style>
