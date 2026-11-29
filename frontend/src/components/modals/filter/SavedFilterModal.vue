<script setup lang="ts">
import { ref, watch, computed, useId, useTemplateRef } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPlus, PhInfo } from '@phosphor-icons/vue';
import type { FilterCondition } from '@/types/filter';
import type { SavedFilter } from '@/types/filter';
import { useFilterFields } from '@/composables/filter/useFilterFields';
import { useFilterConditions } from '@/composables/filter/useFilterConditions';
import RuleConditionItem from '../rules/RuleConditionItem.vue';
import RuleLogicConnector from '../rules/RuleLogicConnector.vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import { useConditionValidation } from '@/composables/rules/useConditionValidation';

const { t } = useI18n();

interface Props {
  show?: boolean;
  editFilter?: SavedFilter | null;
  currentFilters?: FilterCondition[];
}

const props = withDefaults(defineProps<Props>(), {
  show: false,
  editFilter: null,
  currentFilters: () => [],
});

const emit = defineEmits<{
  close: [];
  save: [name: string, filters: FilterCondition[]];
}>();

// Filter name input
const filterName = ref('');
const filterNameId = useId();
const filterNameInput = useTemplateRef<HTMLInputElement>('filterNameInput');
const addConditionButton = useTemplateRef<HTMLButtonElement>('addConditionButton');
const attemptedSave = ref(false);

// Use filter composables
const { onFieldChange: handleFieldChange } = useFilterFields();

const {
  conditions,
  initializeConditions,
  addCondition: addDraftCondition,
  removeCondition,
  toggleNegate,
} = useFilterConditions();
const conditionValidation = useConditionValidation(conditions);

// Safe computed for current filters
const safeCurrentFilters = computed(() => {
  return Array.isArray(props.currentFilters) ? props.currentFilters : [];
});

// Computed title
const modalTitle = computed(() => {
  return props.editFilter
    ? t('sidebar.savedFilters.editFilter')
    : t('sidebar.savedFilters.saveFilter');
});

// Computed save button text
const saveButtonText = computed(() => {
  return props.editFilter ? t('common.save') : t('sidebar.savedFilters.save');
});

// Watch for modal show changes
watch(
  () => props.show,
  (newVal) => {
    if (newVal) {
      attemptedSave.value = false;
      conditionValidation.resetValidation();
      if (props.editFilter) {
        // Edit mode: load existing filter
        filterName.value = props.editFilter.name;
        try {
          const existingConditions = JSON.parse(props.editFilter.conditions);
          initializeConditions(existingConditions);
        } catch {
          initializeConditions([]);
        }
      } else if (safeCurrentFilters.value.length > 0) {
        // Create mode: load current filters
        filterName.value = '';
        initializeConditions(safeCurrentFilters.value);
      } else {
        // Create mode: start fresh
        filterName.value = '';
        initializeConditions([]);
      }
    }
  },
  { immediate: true }
);

function addCondition() {
  addDraftCondition();
  conditionValidation.focusValue(conditions.value.length - 1);
}

function onFieldChangeIndex(index: number): void {
  handleFieldChange(conditions.value[index]);
}

function close() {
  emit('close');
}

function save() {
  attemptedSave.value = true;
  if (!filterName.value.trim()) {
    filterNameInput.value?.focus();
    return;
  }

  if (conditions.value.length === 0) {
    addConditionButton.value?.focus();
    return;
  }
  if (!conditionValidation.validate()) return;

  emit('save', filterName.value.trim(), [...conditions.value]);
  emit('close');
}
</script>

<template>
  <BaseModal v-if="show" :title="modalTitle" size="2xl" :z-index="100" @close="close">
    <div class="space-y-4 px-4 py-3 sm:px-5 sm:py-4">
      <!-- Filter Name Input -->
      <div>
        <label :for="filterNameId" class="mb-1 block text-sm font-medium">
          {{ t('sidebar.savedFilters.filterName') }}
        </label>
        <input
          v-model="filterName"
          :id="filterNameId"
          ref="filterNameInput"
          type="text"
          data-dialog-focus
          :aria-invalid="(attemptedSave && !filterName.trim()) || undefined"
          class="filter-name w-full rounded-md border px-3 py-2 text-sm"
          :placeholder="t('sidebar.savedFilters.filterNamePlaceholder')"
        />
        <p
          v-if="attemptedSave && !filterName.trim()"
          role="alert"
          class="mt-1 text-xs"
          style="color: var(--overlay-danger)"
        >
          {{ t('sidebar.savedFilters.nameRequired') }}
        </p>
      </div>

      <!-- Filter Conditions -->
      <div :id="conditionValidation.containerId" class="space-y-2">
        <h4 class="text-sm font-semibold">
          {{ t('modal.filter.filterConditions') }}
        </h4>

        <!-- Logic Precedence Tip -->
        <p v-if="conditions.length > 1" class="flex items-start gap-2 text-xs text-text-secondary">
          <PhInfo :size="15" class="shrink-0" aria-hidden="true" />
          {{ t('modal.filter.logicPrecedence') }}
        </p>

        <!-- Empty state -->
        <p
          v-if="conditions.length === 0"
          :role="attemptedSave && filterName.trim() ? 'alert' : undefined"
          class="text-sm"
          :class="attemptedSave && filterName.trim() ? 'empty-error' : 'text-text-secondary'"
        >
          {{ t('sidebar.savedFilters.conditionsRequired') }}
        </p>

        <!-- Condition list -->
        <div v-else>
          <div v-for="(condition, index) in conditions" :key="condition.id">
            <RuleLogicConnector
              v-if="index > 0"
              :logic="condition.logic || 'and'"
              @update="condition.logic = $event"
            />

            <!-- Condition card -->
            <RuleConditionItem
              :condition="condition"
              :index="index"
              :incomplete="conditionValidation.isIncomplete(condition)"
              @update:field="
                (value) => {
                  condition.field = value;
                  onFieldChangeIndex(index);
                }
              "
              @update:operator="(value) => (condition.operator = value)"
              @update:value="(value) => (condition.value = value)"
              @update:values="(values) => (condition.values = values)"
              @update:negate="toggleNegate(index)"
              @remove="removeCondition(index)"
            />
          </div>
        </div>

        <!-- Add condition button -->
        <button
          ref="addConditionButton"
          type="button"
          class="overlay-button overlay-ghost"
          @click="addCondition"
        >
          <PhPlus :size="18" />
          {{ t('modal.filter.addCondition') }}
        </button>
      </div>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        :secondary-button="{
          label: t('common.cancel'),
          onClick: close,
        }"
        :primary-button="{
          label: saveButtonText,
          onClick: save,
        }"
      />
    </template>
  </BaseModal>
</template>

<style scoped>
.filter-name {
  border-color: var(--overlay-line);
  background-color: var(--overlay-inset);
}

.filter-name[aria-invalid='true'] {
  border-color: var(--overlay-danger);
}

.empty-error {
  color: var(--overlay-danger);
}
</style>
