<script setup lang="ts">
import { PhCheckCircle, PhCircle } from '@phosphor-icons/vue';
import { useI18n } from 'vue-i18n';
import type { ActionOption } from '@/composables/rules/useRuleOptions';

const props = defineProps<{ options: ActionOption[] }>();
const actions = defineModel<string[]>({ required: true });
const { t } = useI18n();
const pairs = [
  ['favorite', 'unfavorite'],
  ['hide', 'unhide'],
  ['mark_read', 'mark_unread'],
  ['read_later', 'remove_read_later'],
];

function toggle(value: string) {
  const existing = actions.value.indexOf(value);
  if (existing >= 0) {
    actions.value.splice(existing, 1);
    return;
  }
  // Only replace an opposite action on an explicit tap. Preserve the order
  // of unrelated effects and don't rewrite an existing rule on open.
  const pair = pairs.find((values) => values.includes(value));
  const opposite = actions.value.findIndex((action) => pair?.includes(action));
  if (opposite >= 0) actions.value.splice(opposite, 1, value);
  else actions.value.push(value);
}
</script>

<template>
  <div class="rule-choices">
    <p class="mb-3 text-sm text-text-secondary">{{ t('modal.rule.chooseActions') }}</p>
    <div class="grid grid-cols-2 gap-2">
      <button
        v-for="option in props.options"
        :key="option.value"
        type="button"
        :aria-pressed="actions.includes(option.value)"
        @click="toggle(option.value)"
      >
        <PhCheckCircle v-if="actions.includes(option.value)" weight="fill" :size="19" />
        <PhCircle v-else :size="19" />
        <span>{{ t(option.labelKey) }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.rule-choices button {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  text-align: start;
  overflow-wrap: anywhere;
  padding: 0.75rem 0.625rem;
  border-radius: var(--ui-radius-control);
  min-height: 54px;
  border: 1px solid var(--overlay-line);
  font-size: 0.875rem;
}
.rule-choices button svg { flex-shrink: 0; color: var(--text-secondary); }
.rule-choices button[aria-pressed='true'] {
  color: var(--ui-accent-text);
  background: var(--ui-selected);
  border-color: var(--accent-color);
  font-weight: 600;
}
.rule-choices button[aria-pressed='true'] svg { color: inherit; }
</style>
