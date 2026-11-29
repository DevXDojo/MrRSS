<script setup lang="ts">
import { ref, computed, watch, useId, type Ref, type ComputedRef } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPlus, PhFunnel, PhListChecks, PhInfo } from '@phosphor-icons/vue';
import RuleLogicConnector from './RuleLogicConnector.vue';
import RuleAction from './RuleAction.vue';
import RuleConditionItem from './RuleConditionItem.vue';
import {
  useRuleOptions,
  type Condition,
  isMultiSelectField,
} from '@/composables/rules/useRuleOptions';
import { useRuleConditions } from '@/composables/rules/useRuleConditions';
import { useRuleActions } from '@/composables/rules/useRuleActions';
import { ButtonControl } from '@/components/settings';
import SettingsEditorDialog from '@/components/settings/base/SettingsEditorDialog.vue';
import { useSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';

const { t } = useI18n();

// Use composables
const { actionOptions } = useRuleOptions();

const {
  addCondition: addConditionHelper,
  removeCondition: removeConditionHelper,
  onFieldChange,
  toggleNegate,
} = useRuleConditions();

const {
  addAction: addActionHelper,
  removeAction: removeActionHelper,
  updateAction: updateActionHelper,
} = useRuleActions(actionOptions);

interface Rule {
  id: number;
  name: string;
  enabled: boolean;
  conditions: Condition[];
  actions: string[];
  position?: number;
}

interface Props {
  rule?: Rule | null;
  saving?: boolean;
  saveFailed?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  rule: null,
});

const emit = defineEmits<{
  close: [];
  save: [rule: Rule];
}>();

// Form data
const ruleName = ref('');
const conditions: Ref<Condition[]> = ref([]);
const actions: Ref<string[]> = ref([]);

// Store initial state for unsaved changes detection
const initialState = ref<{
  ruleName: string;
  conditions: Condition[];
  actions: string[];
}>({
  ruleName: '',
  conditions: [],
  actions: [],
});

// Check if there are unsaved changes
const hasUnsavedChanges = computed(() => {
  // If it's a new rule and has any content, consider it unsaved
  if (!props.rule) {
    return ruleName.value !== '' || conditions.value.length > 0 || actions.value.length > 0;
  }

  // For existing rules, compare with initial state
  const currentConditions = JSON.stringify(conditions.value);
  const initialConditions = JSON.stringify(initialState.value.conditions);
  const currentActions = JSON.stringify(actions.value);
  const initialActions = JSON.stringify(initialState.value.actions);

  return (
    ruleName.value !== initialState.value.ruleName ||
    currentConditions !== initialConditions ||
    currentActions !== initialActions
  );
});

// Computed title
const editorTitle = computed(() => {
  return props.rule ? t('modal.rule.editRule') : t('modal.rule.addRule');
});
const nameId = useId();
const { canLeave, dismiss } = useSettingsEditorGuard(
  () => hasUnsavedChanges.value,
  () => !!props.saving,
  () => emit('close')
);

// Initialize form when rule changes
watch(
  () => props.rule,
  (newRule) => {
    if (newRule) {
      ruleName.value = newRule.name || '';
      conditions.value = newRule.conditions ? JSON.parse(JSON.stringify(newRule.conditions)) : [];
      actions.value = newRule.actions ? [...newRule.actions] : [];
    } else {
      ruleName.value = '';
      conditions.value = [];
      actions.value = [];
    }

    // Store initial state for unsaved changes detection
    initialState.value = {
      ruleName: ruleName.value,
      conditions: JSON.parse(JSON.stringify(conditions.value)),
      actions: [...actions.value],
    };
  },
  { immediate: true }
);

// Condition helpers
function addCondition(): void {
  addConditionHelper(conditions.value);
}

function removeCondition(index: number): void {
  removeConditionHelper(conditions.value, index);
}

function handleFieldChange(index: number): void {
  onFieldChange(conditions.value[index]);
}

function handleToggleNegate(index: number): void {
  toggleNegate(conditions.value[index]);
}

// Action helpers
function addAction(): void {
  addActionHelper(actions);
}

function removeAction(index: number): void {
  removeActionHelper(actions, index);
}

function updateAction(index: number, value: string): void {
  updateActionHelper(actions, index, value);
}

// Form validation
const isValid: ComputedRef<boolean> = computed(() => {
  return actions.value.length > 0;
});

// Save handler
function handleSave(): void {
  if (!isValid.value || props.saving) return;

  const rule: Rule = {
    id: props.rule ? props.rule.id : Date.now(),
    name: ruleName.value || t('modal.rule.rules'),
    enabled: props.rule ? props.rule.enabled : true,
    conditions: conditions.value.filter((c) => {
      if (isMultiSelectField(c.field)) {
        return c.values && c.values.length > 0;
      }
      return c.value !== '';
    }),
    actions: [...actions.value],
  };

  emit('save', rule);
}
</script>

<template>
  <SettingsEditorDialog :title="editorTitle" :busy="saving" :before-close="canLeave" @close="emit('close')">
    <fieldset :disabled="saving" class="min-w-0 space-y-4">
      <!-- Rule Name -->
      <div class="space-y-1">
        <label :for="nameId" class="block text-sm font-medium text-text-primary">{{
          t('modal.rule.name')
        }}</label>
        <input
          v-model="ruleName"
          :id="nameId"
          type="text"
          :placeholder="t('modal.rule.namePlaceholder')"
          class="input-field w-full"
        />
      </div>

      <!-- Conditions Section -->
      <div class="space-y-2 border-t border-border pt-3">
        <div class="flex items-center justify-between">
          <h5 class="flex items-center gap-2 text-sm font-medium text-text-primary">
            <PhFunnel :size="16" />
            {{ t('modal.rule.condition') }}
          </h5>
        </div>

        <!-- Logic Precedence Tip -->
        <p class="flex items-start gap-2 text-xs text-text-secondary">
          <PhInfo :size="15" class="shrink-0" aria-hidden="true" />
          {{ t('modal.rule.logicPrecedence') }}
        </p>

        <!-- Empty state -->
        <div
          v-if="conditions.length === 0"
          class="rounded-md border border-border bg-bg-secondary px-2.5 py-1.5 text-text-secondary"
        >
          <p class="text-sm">{{ t('modal.filter.conditionAlways') }}</p>
        </div>

        <!-- Condition list -->
        <div v-else class="space-y-1.5">
          <div v-for="(condition, index) in conditions" :key="condition.id">
            <!-- Logic connector -->
            <RuleLogicConnector
              v-if="index > 0"
              :logic="condition.logic || 'and'"
              @update="(logic) => (condition.logic = logic)"
            />

            <!-- Condition card -->
            <RuleConditionItem
              :condition="condition"
              :index="index"
              @update:field="
                (value) => {
                  condition.field = value;
                  handleFieldChange(index);
                }
              "
              @update:operator="(value) => (condition.operator = value)"
              @update:value="(value) => (condition.value = value)"
              @update:values="(values) => (condition.values = values)"
              @update:negate="handleToggleNegate(index)"
              @remove="removeCondition(index)"
            />
          </div>
        </div>

        <!-- Add condition button -->
        <button class="btn-secondary flex items-center gap-1.5 text-xs" @click="addCondition">
          <PhPlus :size="16" />
          {{ t('modal.rule.addCondition') }}
        </button>
      </div>

      <!-- Actions Section -->
      <div class="space-y-2 border-t border-border pt-3">
        <div class="flex items-center justify-between">
          <h5 class="flex items-center gap-2 text-sm font-medium text-text-primary">
            <PhListChecks :size="16" />
            {{ t('modal.rule.actions') }}
          </h5>
        </div>

        <!-- Empty state -->
        <div
          v-if="actions.length === 0"
          class="rounded-md border border-border bg-bg-secondary px-2.5 py-1.5 text-text-secondary"
        >
          <p class="text-sm">{{ t('setting.rule.noActionsSelected') }}</p>
        </div>

        <!-- Action list -->
        <div v-else class="space-y-1">
          <RuleAction
            v-for="(action, index) in actions"
            :key="index"
            :action="action"
            :index="index"
            :selected-actions="actions"
            :all-action-options="actionOptions"
            @update="(value) => updateAction(index, value)"
            @remove="removeAction(index)"
          />
        </div>

        <!-- Add action button -->
        <button
          class="btn-secondary flex items-center gap-1.5 text-xs"
          :disabled="actions.length >= actionOptions.length"
          @click="addAction"
        >
          <PhPlus :size="16" />
          {{ t('modal.rule.addAction') }}
        </button>
      </div>
    </fieldset>

    <!-- Footer -->
    <template #footer>
      <p v-if="saveFailed" role="alert" class="mr-auto text-xs text-red-600 dark:text-red-400">
        {{ t('common.errors.savingSettings') }}
      </p>
      <ButtonControl
        type="secondary"
        :label="t('common.cancel')"
        :disabled="saving"
        @click="dismiss"
      />
      <ButtonControl
        type="primary"
        :label="saving ? t('common.action.saving') : t('common.action.saveChanges')"
        :disabled="!isValid"
        :loading="saving"
        @click="handleSave"
      />
    </template>
  </SettingsEditorDialog>
</template>

<style scoped>
@reference "../../../style.css";
.input-field {
  @apply p-2 border border-border rounded-md bg-bg-primary text-text-primary text-sm focus:border-accent focus:outline-none transition-colors;
  min-height: var(--ui-control-height);
}
</style>
