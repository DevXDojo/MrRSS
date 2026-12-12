<script setup lang="ts">
import { computed, useId } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhProhibit, PhTrash } from '@phosphor-icons/vue';
import BaseSelect from '@/components/common/BaseSelect.vue';
import BaseMultiSelect from '@/components/common/BaseMultiSelect.vue';
import BaseDatePicker from '@/components/common/BaseDatePicker.vue';
import {
  useRuleOptions,
  type Condition,
  isDateField,
  isBooleanField,
  isNumberField,
  needsOperator,
} from '@/composables/rules/useRuleOptions';
import type { SelectOption } from '@/types/select';

const { t } = useI18n();

// Helper function to translate feed type code to display text
function getFeedTypeLabel(typeCode: string): string {
  const mapping: Record<string, string> = {
    regular: t('modal.feed.typeRegular'),
    freshrss: t('modal.feed.typeFreshRSS'),
    rsshub: t('modal.feed.typeRSSHub'),
    script: t('modal.feed.typeCustomScript'),
    xpath: t('modal.feed.typeXPath'),
    email: t('modal.feed.typeEmail'),
  };
  return mapping[typeCode] || typeCode;
}

const {
  fieldOptions,
  textOperatorOptions,
  booleanOptions,
  feedNames,
  feedCategories,
  feedTypes,
  feedTags,
} = useRuleOptions();

interface Props {
  condition: Condition;
  index: number;
  incomplete?: boolean;
}

const props = defineProps<Props>();
const valueErrorId = useId();
const multiValues = computed(() =>
  props.condition.values?.length
    ? props.condition.values
    : props.condition.value
      ? [props.condition.value]
      : []
);

const emit = defineEmits<{
  'update:field': [value: string];
  'update:operator': [value: string];
  'update:value': [value: string];
  'update:values': [values: string[]];
  'update:negate': [];
  remove: [];
}>();

// Build options for BaseSelect
const fieldSelectOptions = computed<SelectOption[]>(() => {
  return fieldOptions.map((opt) => ({
    value: opt.value,
    label: t(opt.labelKey),
  }));
});

const operatorSelectOptions = computed<SelectOption[]>(() => {
  return textOperatorOptions.map((opt) => ({
    value: opt.value,
    label: t(opt.labelKey),
  }));
});

const booleanSelectOptions = computed<SelectOption[]>(() => {
  return booleanOptions.map((opt) => ({
    value: opt.value,
    label: t(opt.labelKey),
  }));
});

const updateStatusOptions = computed<SelectOption[]>(() => {
  return [
    { value: 'success', label: t('modal.filter.updateSuccess') },
    { value: 'failed', label: t('modal.filter.updateFailed') },
  ];
});

function handleValueChange(event: Event): void {
  const target = event.target as HTMLInputElement;
  emit('update:value', target.value);
}

function handleMultiSelectUpdate(values: (string | number)[]): void {
  emit('update:value', '');
  emit('update:values', values.map(String));
}
</script>

<template>
  <div class="condition-row" :data-condition-index="index" :class="{ 'condition-incomplete': incomplete }">
    <div class="condition-fields">
      <!-- Field selector -->
      <div class="condition-field">
        <span class="condition-label">{{ t('modal.filter.filterField') }}</span>
        <BaseSelect
          :model-value="condition.field"
          :options="fieldSelectOptions"
          @update:model-value="emit('update:field', String($event))"
        />
      </div>

      <!-- Operator selector (only for article_title) -->
      <div v-if="needsOperator(condition.field)" class="condition-operator">
        <span class="condition-label">{{ t('modal.filter.filterOperator') }}</span>
        <BaseSelect
          :model-value="condition.operator"
          :options="operatorSelectOptions"
          @update:model-value="emit('update:operator', String($event))"
        />
      </div>

      <!-- Value input -->
      <div class="condition-value" data-condition-value>
        <span class="condition-label">{{ t('modal.filter.filterValue') }}</span>

        <!-- Date input -->
        <BaseDatePicker
          v-if="isDateField(condition.field)"
          :model-value="condition.value"
          :aria-label="t('modal.filter.filterValue')"
          :placeholder="t('modal.filter.filterValue')"
          @update:model-value="emit('update:value', String($event))"
        />

        <!-- Boolean select -->
        <BaseSelect
          v-else-if="isBooleanField(condition.field)"
          :model-value="condition.value"
          :options="booleanSelectOptions"
          @update:model-value="emit('update:value', String($event))"
        />

        <!-- Number input -->
        <input
          v-else-if="isNumberField(condition.field)"
          type="number"
          :value="condition.value"
          :aria-label="t('modal.filter.filterValue')"
          :aria-invalid="incomplete || undefined"
          :aria-describedby="incomplete ? valueErrorId : undefined"
          class="input-field w-full text-xs sm:text-sm"
          :placeholder="t('modal.filter.filterValue')"
          @input="handleValueChange"
        />

        <!-- Special dropdown for feed_last_update_status -->
        <BaseSelect
          v-else-if="condition.field === 'feed_last_update_status'"
          :model-value="condition.value"
          :options="updateStatusOptions"
          @update:model-value="emit('update:value', String($event))"
        />

        <!-- Multi-select dropdown for feed name -->
        <BaseMultiSelect
          v-else-if="condition.field === 'feed_name'"
          :model-value="multiValues"
          :options="feedNames.map((name) => ({ value: name, label: name }))"
          :placeholder="t('common.search.selectItems')"
          :searchable="true"
          @update:model-value="handleMultiSelectUpdate"
        />

        <!-- Multi-select dropdown for category -->
        <BaseMultiSelect
          v-else-if="condition.field === 'feed_category'"
          :model-value="multiValues"
          :options="feedCategories.map((cat) => ({ value: cat, label: cat }))"
          :placeholder="t('common.search.selectItems')"
          :searchable="true"
          @update:model-value="handleMultiSelectUpdate"
        />

        <!-- Multi-select dropdown for feed type -->
        <BaseMultiSelect
          v-else-if="condition.field === 'feed_type'"
          :model-value="multiValues"
          :options="feedTypes.map((type) => ({ value: type, label: getFeedTypeLabel(type) }))"
          :placeholder="t('common.search.selectItems')"
          @update:model-value="handleMultiSelectUpdate"
        />

        <!-- Multi-select dropdown for feed tags -->
        <BaseMultiSelect
          v-else-if="condition.field === 'feed_tags'"
          :model-value="multiValues"
          :options="feedTags.map((tag) => ({ value: tag, label: tag }))"
          :placeholder="t('common.search.selectItems')"
          :searchable="true"
          @update:model-value="handleMultiSelectUpdate"
        />

        <!-- Regular text input -->
        <input
          v-else
          type="text"
          :value="condition.value"
          :aria-label="t('modal.filter.filterValue')"
          :aria-invalid="incomplete || undefined"
          :aria-describedby="incomplete ? valueErrorId : undefined"
          class="input-field w-full text-xs sm:text-sm"
          :placeholder="t('modal.filter.filterValue')"
          @input="handleValueChange"
        />
      </div>

      <div class="condition-controls">
        <button
          class="overlay-button condition-negate"
          type="button"
          :aria-pressed="condition.negate ?? false"
          @click="emit('update:negate')"
        >
          <PhProhibit :size="15" aria-hidden="true" />
          {{ t('modal.filter.not') }}
        </button>
        <button
          class="overlay-icon-button condition-remove"
          type="button"
          :title="t('setting.rule.removeCondition')"
          :aria-label="t('setting.rule.removeCondition')"
          @click="emit('remove')"
        >
          <PhTrash :size="16" aria-hidden="true" />
        </button>
      </div>
    </div>
    <p
      v-if="incomplete"
      :id="valueErrorId"
      role="alert"
      class="mt-2 text-xs"
      style="color: var(--overlay-danger)"
    >
      {{ t('modal.filter.conditionValueRequired') }}
    </p>
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.condition-fields {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.6fr) auto;
  align-items: end;
  gap: 0.625rem;
}

.condition-fields:has(.condition-operator) {
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 0.875fr) minmax(0, 1.4fr) auto;
}

.condition-row {
  container-type: inline-size;
  border-inline-start: 2px solid var(--overlay-line);
  padding: 0.75rem;
  background: var(--overlay-inset);
}

.condition-incomplete {
  border-inline-start-color: var(--overlay-danger);
}

.condition-label {
  display: block;
  margin-block-end: 0.25rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.condition-field,
.condition-operator,
.condition-value {
  min-width: 0;
}

.condition-controls {
  display: flex;
  align-items: center;
  gap: 0.125rem;
  margin-inline-start: auto;
}

.condition-negate {
  padding-inline: 0.375rem;
  color: var(--text-secondary);
  font-size: 0.75rem;
}

.condition-negate[aria-pressed='true'] {
  background-color: var(--overlay-hover);
  color: var(--accent-color);
}

.condition-remove:hover {
  color: var(--overlay-danger);
}

.input-field {
  @apply px-2 py-1.5 text-text-primary;
  border-radius: var(--ui-radius-control);
  min-height: var(--ui-control-height);
  border: 1px solid var(--overlay-line);
  background-color: var(--overlay-paper);
}

.input-field[aria-invalid='true'] {
  border-color: var(--overlay-danger);
}

@container (max-width: 32rem) {
  .condition-fields,
  .condition-fields:has(.condition-operator) {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    align-items: start;
  }

  .condition-value {
    grid-column: 1 / -1;
  }

  .condition-controls {
    grid-column: 1 / -1;
  }
}

@container (max-width: 18rem) {
  .condition-fields,
  .condition-fields:has(.condition-operator) {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
