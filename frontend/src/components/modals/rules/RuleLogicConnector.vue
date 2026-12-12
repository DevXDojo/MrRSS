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
  @apply flex items-center gap-2;
  padding-block: 0.125rem;
  border-inline-start: 2px solid var(--overlay-line);
}

.logic-branch::before {
  content: '';
  width: 0.625rem;
  border-block-end: 1px solid var(--overlay-line);
}

.logic-connector {
  @apply flex items-center gap-0.5 p-0.5;
  border: 1px solid var(--overlay-line);
  border-radius: var(--ui-radius-control);
}

.logic-btn {
  @apply cursor-pointer px-2 py-1 text-xs font-semibold transition-colors;
  color: var(--text-secondary);
}

.logic-btn:hover {
  background-color: var(--overlay-hover);
}

.logic-btn.active {
  background-color: var(--overlay-hover);
  color: var(--accent-color);
}

@media (pointer: coarse) {
  .logic-btn {
    min-height: 2.75rem;
  }
}
</style>
