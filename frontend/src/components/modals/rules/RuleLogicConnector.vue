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
    <div class="logic-connector ui-segments">
      <button
        v-for="opt in logicOptions"
        :key="opt.value"
        class="logic-btn ui-segment"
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
}

.logic-connector {
  --ui-control-height: 1.625rem;
}

.logic-btn {
  padding-inline: 0.5rem;
  font-size: 0.75rem;
}
.logic-btn[aria-pressed='true'] {
  color: white;
  background-color: var(--ui-strong-fill);
  font-weight: 650;
}

@media (max-width: 767px), (pointer: coarse) {
  .logic-connector { --ui-control-height: 2.75rem; }
  .logic-btn { min-width: 4rem; min-height: 40px; }
}
</style>
