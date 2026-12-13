<script setup lang="ts">
import { watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPlus } from '@phosphor-icons/vue';
import type { FilterCondition } from '@/types/filter';
import { useFilterFields } from '@/composables/filter/useFilterFields';
import { useFilterConditions } from '@/composables/filter/useFilterConditions';
import RuleConditionItem from '../rules/RuleConditionItem.vue';
import ConditionGroups from '../rules/ConditionGroups.vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import { useConditionValidation } from '@/composables/rules/useConditionValidation';

const { t } = useI18n();

interface Props {
  show?: boolean;
  currentFilters?: FilterCondition[];
}

const props = withDefaults(defineProps<Props>(), {
  show: false,
  currentFilters: () => [],
});

const emit = defineEmits<{
  close: [];
  apply: [filters: FilterCondition[]];
}>();

// Use composables
const { onFieldChange: handleFieldChange } = useFilterFields();

const {
  conditions,
  initializeConditions,
  addCondition: addDraftCondition,
  removeCondition,
  toggleNegate,
  clearConditions,
} = useFilterConditions();
const conditionValidation = useConditionValidation(conditions);

// Watch for modal show changes to reload filters
watch(
  () => props.show,
  (newVal) => {
    if (newVal) {
      initializeConditions(props.currentFilters);
      conditionValidation.resetValidation();
    }
  },
  { immediate: true }
);

function addCondition() {
  addDraftCondition();
  conditionValidation.focusValue(conditions.value.length - 1);
}

function onFieldChange(index: number): void {
  handleFieldChange(conditions.value[index]);
}

function applyFilters(): void {
  if (!conditionValidation.validate()) return;
  emit('apply', [...conditions.value]);
  emit('close');
}

function close() {
  emit('close');
}
</script>

<template>
  <BaseModal
    v-if="show"
    :title="t('modal.filter.filterArticles')"
    size="2xl"
    :z-index="100"
    @close="close"
  >
    <!-- Content -->
    <div :id="conditionValidation.containerId" class="space-y-3 px-4 py-3 sm:px-5 sm:py-4">
      <div class="filter-heading">
        <h4>{{ t('modal.filter.filterConditions') }}</h4>
        <button type="button" class="overlay-button overlay-secondary" @click="addCondition">
          <PhPlus :size="16" aria-hidden="true" />
          {{ t('modal.filter.addCondition') }}
        </button>
      </div>

      <!-- Empty state -->
      <p
        v-if="conditions.length === 0"
        class="rounded-xl border border-dashed border-border bg-bg-secondary p-4 text-center text-sm text-text-secondary"
      >
        {{ t('modal.filter.emptyDraft') }}
      </p>

      <!-- Condition list -->
      <ConditionGroups
        v-else
        :conditions="conditions"
        @update:logic="(index, logic) => (conditions[index].logic = logic)"
      >
        <template #default="{ condition, index }">
          <RuleConditionItem
            :condition="condition"
            :index="index"
            :incomplete="conditionValidation.isIncomplete(condition)"
            @update:field="
              (value) => {
                condition.field = value;
                onFieldChange(index);
              }
            "
            @update:operator="(value) => (condition.operator = value)"
            @update:value="(value) => (condition.value = value)"
            @update:values="(values) => (condition.values = values)"
            @update:negate="toggleNegate(index)"
            @remove="removeCondition(index)"
          />
        </template>
      </ConditionGroups>

    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        :secondary-button="{
          label: t('modal.filter.clearConditions'),
          disabled: conditions.length === 0,
          onClick: clearConditions,
        }"
        :primary-button="{
          label: t('modal.filter.applyFilters'),
          onClick: applyFilters,
        }"
      />
    </template>
  </BaseModal>
</template>

<style scoped>
.filter-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.filter-heading h4 {
  font-size: 0.875rem;
  font-weight: 650;
}
</style>
