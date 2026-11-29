<script setup lang="ts">
import { useI18n } from 'vue-i18n';

interface Props {
  logic: 'and' | 'or' | null;
}

defineProps<Props>();

const emit = defineEmits<{
  update: [logic: 'and' | 'or'];
}>();

const { t } = useI18n();

const logicOptions: Array<{ value: 'and' | 'or'; labelKey: string }> = [
  { value: 'and', labelKey: 'modal.filter.and' },
  { value: 'or', labelKey: 'modal.filter.or' },
];
</script>

<template>
  <div class="logic-branch">
    <div class="logic-connector">
      <button
        v-for="opt in logicOptions"
        :key="opt.value"
        :class="['logic-btn', logic === opt.value ? 'active' : '']"
        type="button"
        :aria-pressed="logic === opt.value"
        @click="emit('update', opt.value)"
      >
        {{ t(opt.labelKey) }}
      </button>
    </div>
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.logic-branch {
  @apply flex items-center gap-2 py-1;
  padding-inline-start: 0.75rem;
}

.logic-branch::before {
  content: '';
  width: 0.75rem;
  height: 0.75rem;
  border-inline-start: 1px solid var(--border-color);
  border-block-end: 1px solid var(--border-color);
  border-end-start-radius: 0.25rem;
}

.logic-connector {
  @apply flex items-center gap-1 rounded-lg border border-border bg-bg-primary p-0.5;
}

.logic-btn {
  @apply cursor-pointer rounded-md px-2.5 py-1 text-xs font-semibold transition-colors;
  @apply text-text-secondary bg-transparent;
}

.logic-btn:hover {
  @apply text-text-primary bg-bg-secondary;
}

.logic-btn.active {
  @apply text-white bg-accent;
}
</style>
