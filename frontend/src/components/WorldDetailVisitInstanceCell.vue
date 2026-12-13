<template>
  <SafeExternalUrlLink
    v-if="cell"
    :url="cell.href"
    :label="cell.text"
    :test-id="`world-visit-instance-${playSessionId}`"
  />
  <span v-else>{{ rowFallback }}</span>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import SafeExternalUrlLink from "./SafeExternalUrlLink.vue";
import { formatVrcInstanceCell } from "../utils/vrcInstanceDisplay";

const props = defineProps<{
  instanceId?: string;
  playSessionId: string;
}>();

const { t } = useI18n();

const cell = computed(() => {
  const id = props.instanceId?.trim() ?? "";
  if (!id) return null;
  return formatVrcInstanceCell(id, t);
});

const rowFallback = computed(
  () => props.instanceId?.trim() || t("common.dash"),
);
</script>
