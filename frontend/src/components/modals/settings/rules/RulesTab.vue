<script setup lang="ts">
import { useAppStore } from '@/stores/app';
import { useI18n } from 'vue-i18n';
import { nextTick, ref, watch, useTemplateRef, type Ref } from 'vue';
import { useRuleBackup } from '@/composables/rules/useRuleBackup';
import { PhLightning, PhPlus, PhDownloadSimple, PhUploadSimple } from '@phosphor-icons/vue';
import RuleEditor from '../../rules/RuleEditor.vue';
import RuleItem from './RuleItem.vue';
import type { Condition } from '@/composables/rules/useRuleOptions';
import type { SettingsData } from '@/types/settings';
import { ButtonControl, SettingGroup } from '@/components/settings';
import { useSettingsEditorNavigation } from '@/composables/ui/useSettingsEditorGuard';

const store = useAppStore();
const { t } = useI18n();

interface Rule {
  id: number;
  name: string;
  enabled: boolean;
  conditions: Condition[];
  actions: string[];
  position?: number; // Optional for backward compatibility
}

interface Props {
  settings: SettingsData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:settings': [settings: SettingsData];
}>();

// Rules list
const rules: Ref<Rule[]> = ref([]);
const { fileInput, importing, download, upload } = useRuleBackup(rules, (value) => {
  emit('update:settings', { ...props.settings, rules: value });
});

// Drag and drop state
const draggingRuleId: Ref<number | null> = ref(null);
const dragOverRuleId: Ref<number | null> = ref(null);
const dropBeforeTarget: Ref<boolean> = ref(true);

const canLeaveEditor = useSettingsEditorNavigation();
const showRuleEditor = ref(false);
const editingRule: Ref<Rule | null> = ref(null);
const applyingRuleId: Ref<number | null> = ref(null);
const savingRules = ref(false);
const saveFailed = ref(false);
const addControl = useTemplateRef<InstanceType<typeof ButtonControl>>('addControl');
let editorTrigger: HTMLElement | null = null;

function loadRules() {
  if (props.settings.rules) {
    try {
      const parsed =
        typeof props.settings.rules === 'string'
          ? JSON.parse(props.settings.rules)
          : props.settings.rules;

      // Add position field to rules that don't have it (backward compatibility)
      const loadedRules = Array.isArray(parsed) ? parsed : [];
      rules.value = loadedRules.map((rule: Rule, index: number) => ({
        ...rule,
        position: rule.position ?? index,
      }));

      // Sort rules by position
      rules.value.sort((a, b) => (a.position || 0) - (b.position || 0));
    } catch (e) {
      console.error('Error parsing rules:', e);
      rules.value = [];
    }
  }
}

// Watch for settings changes
watch(
  () => props.settings.rules,
  () => {
    loadRules();
  },
  { immediate: true }
);

// Save rules to settings
async function saveRules(nextRules: Rule[], editor = false) {
  if (savingRules.value || importing.value) return false;
  savingRules.value = true;
  saveFailed.value = false;
  try {
    const serialized = JSON.stringify(nextRules);
    const response = await fetch('/api/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ rules: serialized }),
    });
    if (!response.ok) throw new Error(`Failed to save rules (${response.status})`);
    rules.value = nextRules;
    emit('update:settings', { ...props.settings, rules: serialized });
    return true;
  } catch (e) {
    console.error('Error saving rules:', e);
    if (editor) saveFailed.value = true;
    else window.showToast(t('common.errors.savingSettings'), 'error');
    return false;
  } finally {
    savingRules.value = false;
  }
}

async function openEditor(rule: Rule | null, trigger: EventTarget | null) {
  if (!(trigger instanceof HTMLElement) || savingRules.value || importing.value) return;
  if (showRuleEditor.value && editingRule.value?.id === rule?.id) return;
  if (!(await canLeaveEditor())) return;
  editorTrigger = trigger;
  editingRule.value = rule ? { ...rule } : null;
  saveFailed.value = false;
  showRuleEditor.value = true;
}

function addRule() {
  const trigger = addControl.value?.$el;
  if (trigger instanceof HTMLElement) void openEditor(null, trigger);
}

async function closeEditor() {
  showRuleEditor.value = false;
  editingRule.value = null;
  saveFailed.value = false;
  await nextTick();
  const trigger = editorTrigger?.isConnected ? editorTrigger : addControl.value?.$el;
  if (trigger instanceof HTMLElement) {
    trigger.focus({ preventScroll: true });
    trigger.scrollIntoView?.({ block: 'nearest' });
  }
}

// Delete rule
async function deleteRule(ruleId: number): Promise<void> {
  if (savingRules.value || importing.value) return;
  if (showRuleEditor.value && editingRule.value?.id === ruleId && !(await canLeaveEditor())) return;
  const confirmed = await window.showConfirm({
    title: t('modal.rule.deleteConfirmTitle'),
    message: t('modal.rule.deleteConfirmMessage'),
    confirmText: t('common.delete'),
    cancelText: t('common.cancel'),
    isDanger: true,
  });

  if (!confirmed) return;

  if (!(await saveRules(rules.value.filter((rule) => rule.id !== ruleId)))) return;
  if (editingRule.value?.id === ruleId) await closeEditor();
  window.showToast(t('modal.rule.deletedSuccess'), 'success');
}

// Toggle rule enabled state
async function toggleRuleEnabled(rule: Rule): Promise<void> {
  await saveRules(
    rules.value.map((item) => (item.id === rule.id ? { ...item, enabled: !item.enabled } : item))
  );
}

// Save rule from editor
async function handleSaveRule(rule: Rule): Promise<void> {
  const isNew = !editingRule.value;
  const nextRules = isNew
    ? [...rules.value, { ...rule, position: rules.value.length }]
    : rules.value.map((item) =>
        item.id === rule.id ? { ...rule, enabled: item.enabled, position: item.position } : item
      );
  if (!(await saveRules(nextRules, true))) return;
  await closeEditor();
  window.showToast(t('modal.rule.savedSuccess'), 'success');

  // Apply rule to existing articles when adding a new rule
  if (isNew && rule.enabled) {
    await applyRule(rule);
  }
}

// Apply rule now
async function applyRule(rule: Rule): Promise<void> {
  applyingRuleId.value = rule.id;

  try {
    // No transformation needed - feed_type values are already codes
    const res = await fetch('/api/rules/apply', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(rule),
    });

    if (res.ok) {
      const data = await res.json();
      window.showToast(t('modal.rule.ruleAppliedSuccess', { count: data.affected }), 'success');
      store.fetchArticles();
      store.fetchUnreadCounts();
    } else {
      window.showToast(t('common.errors.savingSettings'), 'error');
    }
  } catch (e) {
    console.error('Error applying rule:', e);
    window.showToast(t('common.errors.savingSettings'), 'error');
  } finally {
    applyingRuleId.value = null;
  }
}

// Drag and drop handlers
function onDragStart(ruleId: number, event: DragEvent) {
  if (savingRules.value || importing.value) {
    event.preventDefault();
    return;
  }
  draggingRuleId.value = ruleId;
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', String(ruleId));

    // Set a custom drag image if possible (better UX)
    const target = event.target as HTMLElement;
    if (target instanceof HTMLElement) {
      try {
        event.dataTransfer.setDragImage(target, 0, 0);
      } catch (e) {
        // Fallback for browsers that don't support custom drag image
        console.debug('Could not set custom drag image:', e);
      }
    }
  }
}

function onDragEnd() {
  // Add a small delay to allow visual feedback to complete
  setTimeout(() => {
    draggingRuleId.value = null;
    dragOverRuleId.value = null;
    dropBeforeTarget.value = true;
  }, 50);
}

function onDragOver(targetRuleId: number, event: DragEvent) {
  event.preventDefault();
  if (!draggingRuleId.value || draggingRuleId.value === targetRuleId) {
    return;
  }

  dragOverRuleId.value = targetRuleId;

  // Calculate drop position based on mouse Y position
  if (event.target instanceof HTMLElement) {
    const targetElement = event.target.closest('.rule-item');
    if (targetElement) {
      const rect = targetElement.getBoundingClientRect();
      const relativeY = event.clientY - rect.top;
      const threshold = rect.height / 3; // Use 1/3 threshold for better precision
      dropBeforeTarget.value = relativeY < threshold;
    }
  }
}

function onDragLeave(event: DragEvent) {
  // Only clear if we're actually leaving the rule item
  const target = event.target as HTMLElement;
  const relatedTarget = event.relatedTarget as HTMLElement;

  if (relatedTarget && target.contains(relatedTarget)) {
    return;
  }
}

async function onDrop(targetRuleId: number, event: DragEvent) {
  event.preventDefault();
  event.stopPropagation();

  const draggedId = draggingRuleId.value;
  if (!draggedId || draggedId === targetRuleId) {
    onDragEnd();
    return;
  }

  // Find the indices BEFORE any modifications
  const draggedIndex = rules.value.findIndex((r) => r.id === draggedId);
  const targetIndex = rules.value.findIndex((r) => r.id === targetRuleId);

  if (draggedIndex === -1 || targetIndex === -1) {
    onDragEnd();
    return;
  }

  // Remove the dragged rule from its current position
  const reordered = [...rules.value];
  const [draggedRule] = reordered.splice(draggedIndex, 1);

  // Calculate the correct insertion index
  // If dragged item was before target, after removing it, target's index shifts down by 1
  let insertIndex = targetIndex;
  if (draggedIndex < targetIndex) {
    insertIndex = targetIndex - 1;
  }

  // Insert at the calculated position
  if (dropBeforeTarget.value) {
    // Insert before target (already adjusted insertIndex points to target)
    reordered.splice(insertIndex, 0, draggedRule);
  } else {
    // Insert after target
    reordered.splice(insertIndex + 1, 0, draggedRule);
  }

  await saveRules(reordered.map((rule, position) => ({ ...rule, position })));

  onDragEnd();
}

async function moveRule(index: number, direction: number) {
  const next = index + direction;
  if (next < 0 || next >= rules.value.length) return;
  const reordered = [...rules.value];
  reordered.splice(next, 0, ...reordered.splice(index, 1));
  await saveRules(reordered.map((rule, position) => ({ ...rule, position })));
}
</script>

<template>
  <div class="space-y-4 sm:space-y-6">
    <SettingGroup :plain="!rules.length" data-setting-id="modal.rule.rules" :title="t('modal.rule.rules')">
      <template #actions>
        <ButtonControl
          ref="addControl"
          data-setting-id="setting.rule.addRule"
          :label="t('setting.rule.addRule')"
          :icon="PhPlus"
          type="primary"
          class="text-xs"
          aria-haspopup="dialog"
          :disabled="savingRules || importing"
          @click="addRule"
        />
        <input
          ref="fileInput"
          type="file"
          accept=".json,application/json"
          class="hidden"
          @change="upload"
        />
        <ButtonControl
          data-setting-id="setting.rule.exportRules"
          :label="t('setting.rule.exportRules')"
          :icon="PhDownloadSimple"
          type="secondary"
          class="text-xs"
          :disabled="rules.length === 0"
          @click="download"
        />
        <ButtonControl
          data-setting-id="setting.rule.importRules"
          :label="t('setting.rule.importRules')"
          :icon="PhUploadSimple"
          type="secondary"
          class="text-xs"
          :disabled="importing || savingRules"
          @click="fileInput?.click()"
        />
      </template>
      <!-- Empty state -->
      <div v-if="rules.length === 0" class="setting-empty">
        <PhLightning :size="20" weight="duotone" aria-hidden="true" />
        <div>
          <p>{{ t('setting.rule.noRules') }}</p>
          <p>{{ t('setting.rule.noRulesHint') }}</p>
        </div>
      </div>

      <!-- Rules List -->
      <div v-else-if="rules.length" class="rules-list">
        <transition-group name="rule-reorder">
          <div v-for="(rule, index) in rules" :key="rule.id" class="rule-record">
            <RuleItem
              :rule="rule"
              :can-move-up="index > 0"
              :can-move-down="index < rules.length - 1"
              @move="moveRule(index, $event)"
              :disabled="savingRules || importing"
              :is-applying="applyingRuleId === rule.id"
              :is-dragging="draggingRuleId === rule.id"
              :is-drag-over="dragOverRuleId === rule.id"
              :is-drop-before="dragOverRuleId === rule.id && dropBeforeTarget"
              @toggle-enabled="toggleRuleEnabled(rule)"
              @apply="applyRule(rule)"
              @edit="openEditor(rule, $event.currentTarget)"
              @delete="deleteRule(rule.id)"
              @drag-start="onDragStart(rule.id, $event)"
              @drag-end="onDragEnd"
              @drag-over="onDragOver(rule.id, $event)"
              @drag-leave="onDragLeave($event)"
              @drop="onDrop(rule.id, $event)"
            />
          </div>
        </transition-group>
      </div>
    </SettingGroup>
    <RuleEditor
      v-if="showRuleEditor"
      :rule="editingRule"
      :saving="savingRules || importing"
      :save-failed="saveFailed"
      @close="closeEditor"
      @save="handleSaveRule"
    />
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
.setting-group :deep(.setting-group-label) {
  @apply sr-only;
}

/* Rules list container */
.rules-list {
  @apply divide-y divide-[var(--ui-line)];
  position: relative;
}

/* Reorder transitions for Vue's transition-group */
.rule-reorder-move,
.rule-reorder-enter-active,
.rule-reorder-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

.rule-reorder-enter-from {
  opacity: 0;
  transform: translateY(-20px);
}

.rule-reorder-leave-to {
  opacity: 0;
  transform: translateY(20px);
}

/* Ensure leaving items are taken out of layout flow */
.rule-reorder-leave-active {
  position: absolute;
  width: 100%;
  z-index: 0;
}

@media (prefers-reduced-motion: reduce) {
  .rule-reorder-move,
  .rule-reorder-enter-active,
  .rule-reorder-leave-active {
    transition: none;
  }
}

@media (width < 768px) {
  .setting-group :deep(.setting-group-actions) {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .setting-group :deep(.setting-group-actions > button:first-child) { grid-column: 1 / -1; }
  .setting-group :deep(.setting-group-label) { display: none; }
}
</style>
