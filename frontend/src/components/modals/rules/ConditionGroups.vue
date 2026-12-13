<script setup lang="ts">
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { FilterCondition } from '@/types/filter';
import RuleLogicConnector from './RuleLogicConnector.vue';

const props = defineProps<{ conditions: FilterCondition[] }>();
const emit = defineEmits<{ 'update:logic': [index: number, logic: 'and' | 'or'] }>();
defineSlots<{ default(props: { condition: FilterCondition; index: number }): unknown }>();
const { t } = useI18n();

const groups = computed(() => {
  const groups: Array<Array<{ condition: FilterCondition; index: number }>> = [];
  for (const [index, condition] of props.conditions.entries()) {
    // Both backend evaluators fold AND before combining the groups with OR.
    if (index === 0 || condition.logic !== 'and') groups.push([]);
    groups[groups.length - 1].push({ condition, index });
  }
  return groups;
});

const rows = computed(() =>
  groups.value.flatMap((group) =>
    group.map((row, position) => ({
      ...row,
      grouped: group.length > 1,
      first: position === 0,
      last: position === group.length - 1,
    }))
  )
);
</script>

<template>
  <div>
    <p v-if="groups.length > 1" class="mb-2 text-xs text-text-secondary">
      {{ t('modal.filter.anyGroup') }}
    </p>
    <ol class="condition-groups">
      <li v-for="row in rows" :key="row.condition.id">
        <RuleLogicConnector
          v-if="row.index > 0"
          :logic="row.first ? 'or' : 'and'"
          :class="row.first ? 'group-join' : 'condition-join'"
          @update="emit('update:logic', row.index, $event)"
        />
        <div
          class="condition-group-row"
          :class="{ grouped: row.grouped, 'group-start': row.first, 'group-end': row.last }"
        >
          <p v-if="row.first && row.grouped" class="group-label">
            {{ t('modal.filter.allInGroup') }}
          </p>
          <slot :condition="row.condition" :index="row.index" />
        </div>
      </li>
    </ol>
  </div>
</template>

<style scoped>
.condition-group-row.grouped,
.condition-groups .condition-join {
  border-inline: 1px solid var(--overlay-line);
  padding-inline: 0.5rem;
}

.condition-group-row.grouped.group-start {
  border-block-start: 1px solid var(--overlay-line);
  padding-block-start: 0.5rem;
  border-radius: var(--ui-radius-surface) var(--ui-radius-surface) 0 0;
}

.condition-group-row.grouped.group-end {
  border-block-end: 1px solid var(--overlay-line);
  padding-block-end: 0.5rem;
  border-end-start-radius: var(--ui-radius-surface);
  border-end-end-radius: var(--ui-radius-surface);
}

.group-label {
  padding: 0 0.375rem 0.375rem;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--text-secondary);
}

.condition-groups .group-join {
  justify-content: center;
  margin-block: 0.375rem;
  border: 0;
}

.group-join::before {
  display: none;
}
</style>
