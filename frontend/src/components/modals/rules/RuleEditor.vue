<script setup lang="ts">
import { ref, computed, watch, useId, nextTick, useTemplateRef, type Ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPlus, PhInfo } from '@phosphor-icons/vue';
import RuleLogicConnector from './RuleLogicConnector.vue';
import RuleAction from './RuleAction.vue';
import RuleConditionItem from './RuleConditionItem.vue';
import { useRuleOptions, type Condition } from '@/composables/rules/useRuleOptions';
import { useRuleConditions } from '@/composables/rules/useRuleConditions';
import { useRuleActions } from '@/composables/rules/useRuleActions';
import OverlayTabs from '@/components/common/OverlayTabs.vue';
import SettingsEditorDialog from '@/components/settings/base/SettingsEditorDialog.vue';
import { useSettingsEditorGuard } from '@/composables/ui/useSettingsEditorGuard';
import { useConditionValidation } from '@/composables/rules/useConditionValidation';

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
const paneId = useId();
const conditionValidation = useConditionValidation(conditions, paneId + '-panel-conditions');
const addActionButton = useTemplateRef<HTMLButtonElement>('addActionButton');
const activePane = ref<'conditions' | 'actions'>('conditions');
const panes = computed(() => [
  { id: 'conditions' as const, label: t('modal.rule.condition') },
  { id: 'actions' as const, label: t('modal.rule.actions') },
]);
const { canLeave, dismiss } = useSettingsEditorGuard(
  () => hasUnsavedChanges.value,
  () => !!props.saving,
  () => emit('close')
);

// Initialize form when rule changes
watch(
  () => props.rule,
  (newRule) => {
    activePane.value = 'conditions';
    conditionValidation.resetValidation();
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
  conditionValidation.focusValue(conditions.value.length - 1);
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

// Save handler
function handleSave(): void {
  if (props.saving) return;
  if (
    !conditionValidation.validate(() => {
      activePane.value = 'conditions';
    })
  )
    return;
  if (!actions.value.length) {
    activePane.value = 'actions';
    void nextTick(() => addActionButton.value?.focus());
    return;
  }

  const rule: Rule = {
    id: props.rule ? props.rule.id : Date.now(),
    name: ruleName.value || t('modal.rule.rules'),
    enabled: props.rule ? props.rule.enabled : true,
    conditions: [...conditions.value],
    actions: [...actions.value],
  };

  emit('save', rule);
}
</script>

<template>
  <SettingsEditorDialog
    :title="editorTitle"
    :busy="saving"
    :before-close="canLeave"
    @close="emit('close')"
  >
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

      <OverlayTabs
        v-model="activePane"
        :id-prefix="paneId"
        :label="editorTitle"
        :items="panes"
        :disabled="saving"
      />

      <div
        v-show="activePane === 'conditions'"
        :id="paneId + '-panel-conditions'"
        :aria-labelledby="paneId + '-tab-conditions'"
        role="tabpanel"
        class="space-y-2"
      >
        <!-- Logic Precedence Tip -->
        <p v-if="conditions.length > 1" class="flex items-start gap-2 text-xs text-text-secondary">
          <PhInfo :size="15" class="shrink-0" aria-hidden="true" />
          {{ t('modal.filter.logicPrecedence') }}
        </p>

        <!-- Empty state -->
        <div v-if="conditions.length === 0" class="py-1 text-text-secondary">
          <p class="text-sm">{{ t('modal.filter.conditionAlways') }}</p>
        </div>

        <!-- Condition list -->
        <div v-else>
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
              :incomplete="conditionValidation.isIncomplete(condition)"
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
        <button type="button" class="overlay-button overlay-ghost" @click="addCondition">
          <PhPlus :size="16" />
          {{ t('modal.rule.addCondition') }}
        </button>
      </div>

      <div
        v-show="activePane === 'actions'"
        :id="paneId + '-panel-actions'"
        :aria-labelledby="paneId + '-tab-actions'"
        role="tabpanel"
        class="space-y-2"
      >
        <!-- Empty state -->
        <div v-if="actions.length === 0" class="py-1 text-text-secondary">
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
          ref="addActionButton"
          type="button"
          class="overlay-button overlay-ghost"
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
      <button
        type="button"
        class="overlay-button overlay-secondary"
        :disabled="saving"
        @click="dismiss"
      >
        {{ t('common.cancel') }}
      </button>
      <button
        type="button"
        class="overlay-button overlay-primary"
        :disabled="saving"
        @click="handleSave"
      >
        {{ saving ? t('common.action.saving') : t('common.action.saveChanges') }}
      </button>
    </template>
  </SettingsEditorDialog>
</template>

<style scoped>
@reference "../../../style.css";
.input-field {
  @apply p-2 border rounded-md text-text-primary text-sm transition-colors;
  min-height: var(--ui-control-height);
  border-color: var(--overlay-line);
  background-color: var(--overlay-inset);
}
</style>
