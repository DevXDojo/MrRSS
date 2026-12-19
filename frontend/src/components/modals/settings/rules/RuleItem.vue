<script setup lang="ts">
import { ref, watch } from 'vue';
import BaseModal from '@/components/common/BaseModal.vue';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import { useI18n } from 'vue-i18n';
import {
  PhDotsSixVertical,
  PhDotsThree,
  PhArrowUp,
  PhArrowDown,
  PhFunnel,
  PhListChecks,
  PhPlay,
  PhPencil,
  PhTrash,
} from '@phosphor-icons/vue';
import type { Condition } from '@/composables/rules/useRuleOptions';
import { ToggleControl } from '@/components/settings';

const { t } = useI18n();

interface Rule {
  id: number;
  name: string;
  enabled: boolean;
  conditions: Condition[];
  actions: string[];
  position?: number;
}

interface Props {
  rule: Rule;
  isApplying: boolean;
  isDragging?: boolean;
  isDragOver?: boolean;
  isDropBefore?: boolean;
  disabled?: boolean;
  canMoveUp?: boolean;
  canMoveDown?: boolean;
}

defineProps<Props>();
const showActions = ref(false);
watch(mobileControls, () => { showActions.value = false; });

const emit = defineEmits<{
  'toggle-enabled': [];
  apply: [];
  move: [direction: number];
  edit: [event: MouseEvent];
  delete: [];
  'drag-start': [event: DragEvent];
  'drag-end': [];
  'drag-over': [event: DragEvent];
  'drag-leave': [event: DragEvent];
  drop: [event: DragEvent];
}>();

// Format condition for display
function formatCondition(rule: Rule): string {
  if (!rule.conditions || rule.conditions.length === 0) {
    return t('modal.filter.conditionAlways');
  }

  // Simplified display - show first condition
  const first = rule.conditions[0];
  let text = formatSingleCondition(first);

  if (rule.conditions.length > 1) {
    text += ` ${t('common.text.andNMore', { count: rule.conditions.length - 1 })}`;
  }

  return text;
}

function formatSingleCondition(condition: Condition): string {
  const fieldLabels: Record<string, string> = {
    feed_name: t('modal.feed.feedName'),
    feed_category: t('modal.feed.feedCategory'),
    article_title: t('article.parts.articleTitle'),
    published_after: t('modal.filter.publishedAfter'),
    published_before: t('modal.filter.publishedBefore'),
    is_read: t('modal.filter.readStatus'),
    is_favorite: t('modal.filter.favoriteStatus'),
    is_hidden: t('modal.filter.hiddenStatus'),
  };

  const field = fieldLabels[condition.field] || condition.field;
  const value =
    condition.value || (condition.values && condition.values.length > 0 ? condition.values[0] : '');

  if (condition.negate) {
    return `${t('modal.filter.not')} ${field}: ${value}`;
  }

  return `${field}: ${value}`;
}

// Format actions for display
function formatActions(rule: Rule): string {
  if (!rule.actions || rule.actions.length === 0) {
    return '-';
  }

  const actionLabels: Record<string, string> = {
    favorite: t('setting.rule.actionFavorite'),
    unfavorite: t('setting.rule.actionUnfavorite'),
    hide: t('setting.rule.actionHide'),
    unhide: t('setting.rule.actionUnhide'),
    mark_read: t('setting.rule.actionMarkRead'),
    mark_unread: t('setting.rule.actionMarkUnread'),
    read_later: t('setting.rule.actionReadLater'),
    remove_read_later: t('setting.rule.actionRemoveReadLater'),
  };

  return rule.actions.map((a: string) => actionLabels[a] || a).join(', ');
}
</script>

<template>
  <div
    class="rule-item-container"
    :class="{
      'drop-target': isDragOver && !isDragging,
    }"
  >
    <!-- Drop Indicator Line -->
    <div
      v-if="isDragOver && !isDragging"
      class="drop-indicator"
      :class="{
        'drop-top': isDropBefore,
        'drop-bottom': !isDropBefore,
      }"
    ></div>

    <div
      class="rule-item"
      :class="{
        dragging: isDragging,
      }"
      :draggable="!disabled && !mobileControls"
      @dragstart="emit('drag-start', $event)"
      @dragend="emit('drag-end')"
      @dragover="emit('drag-over', $event)"
      @dragleave="emit('drag-leave', $event)"
      @drop="emit('drop', $event)"
    >
      <div class="flex flex-wrap items-center gap-2">
        <!-- Drag Handle -->
        <div v-if="!mobileControls" class="drag-handle" @mousedown.stop>
          <PhDotsSixVertical :size="16" aria-hidden="true" />
        </div>

        <component
          :is="mobileControls ? 'button' : 'div'"
          class="min-w-0 flex-1 text-start"
          :type="mobileControls ? 'button' : undefined"
          :disabled="mobileControls && disabled"
          :aria-haspopup="mobileControls ? 'dialog' : undefined"
          @click="mobileControls && emit('edit', $event)"
        >
          <div class="truncate text-sm font-medium" :class="{ 'text-text-secondary': !rule.enabled }">
            {{ rule.name || t('modal.rule.rules') + ' #' + rule.id }}
          </div>
          <div class="flex flex-wrap items-center gap-1 text-xs text-text-secondary sm:gap-2">
            <span class="rule-detail">
              <PhFunnel :size="12" aria-hidden="true" />
              {{ formatCondition(rule) }}
            </span>
            <span class="text-text-tertiary">→</span>
            <span class="rule-detail">
              <PhListChecks :size="12" aria-hidden="true" />
              {{ formatActions(rule) }}
            </span>
          </div>
        </component>

        <div class="rule-actions ml-auto flex flex-wrap items-center gap-1">
          <ToggleControl
            :model-value="rule.enabled"
            :disabled="disabled"
            :aria-label="rule.name || t('modal.rule.rules')"
            @update:model-value="emit('toggle-enabled')"
          />

          <button v-if="mobileControls" type="button" class="rule-more setting-icon-action"
            :aria-label="t('article.list.more') + ' · ' + rule.name" aria-haspopup="dialog"
            :disabled="disabled" @click="showActions = true">
            <PhDotsThree :size="22" weight="bold" />
          </button>
          <template v-else>
            <button
              type="button"
              class="setting-icon-action"
              :disabled="isApplying"
              :title="t('setting.rule.applyRuleNow')"
              :aria-label="t('setting.rule.applyRuleNow')"
              @click="emit('apply')"
            >
              <PhPlay v-if="!isApplying" :size="16" />
              <span v-else class="animate-spin text-sm">⟳</span>
            </button>
            <button type="button" class="setting-icon-action" :title="t('modal.rule.editRule')" :aria-label="t('modal.rule.editRule')" aria-haspopup="dialog" :disabled="disabled" @click="emit('edit', $event)">
              <PhPencil :size="16" />
            </button>
            <button
              type="button"
              class="setting-icon-action setting-icon-action-danger"
              :title="t('modal.rule.deleteRule')"
              :aria-label="t('modal.rule.deleteRule')"
              :disabled="disabled"
              @click="emit('delete')"
            >
              <PhTrash :size="16" />
            </button>
          </template>
        </div>
      </div>
    </div>
    <Teleport to="body">
      <BaseModal v-if="showActions" size="md" :title="rule.name || t('modal.rule.rules')"
        close-on-click-outside @close="showActions = false">
        <div class="rule-sheet p-2">
          <button type="button" class="overlay-menu-item" :disabled="disabled"
            @click="showActions = false; emit('edit', $event)">
            <PhPencil :size="19" /> {{ t('modal.rule.editRule') }}
          </button>
          <button type="button" class="overlay-menu-item" :disabled="disabled || isApplying"
            @click="showActions = false; emit('apply')">
            <PhPlay :size="19" /> {{ t('setting.rule.applyRuleNow') }}
          </button>
          <template v-if="canMoveUp || canMoveDown">
            <button type="button" class="move-rule overlay-menu-item" :disabled="disabled || !canMoveUp"
              @click="showActions = false; emit('move', -1)">
              <PhArrowUp :size="19" /> {{ t('modal.rule.moveUp') }}
            </button>
            <button type="button" class="move-rule overlay-menu-item" :disabled="disabled || !canMoveDown"
              @click="showActions = false; emit('move', 1)">
              <PhArrowDown :size="19" /> {{ t('modal.rule.moveDown') }}
            </button>
          </template>
          <button type="button" class="overlay-menu-item is-danger" :disabled="disabled"
            @click="showActions = false; emit('delete')">
            <PhTrash :size="19" /> {{ t('modal.rule.deleteRule') }}
          </button>
        </div>
      </BaseModal>
    </Teleport>
  </div>
</template>

<style scoped>
@reference "../../../../style.css";
/* Container for drop zone */
.rule-item-container {
  @apply relative;
  transition: all 0.2s ease;
}

/* The actual rule item */
.rule-item {
  @apply px-3 py-1 transition-colors hover:bg-[var(--ui-hover)] focus-within:bg-[var(--ui-hover)];
  min-height: var(--setting-list-row-height);
  position: relative;
  cursor: default;
  user-select: none;
}

/* Drag handle styling */
.drag-handle {
  @apply -ml-1 shrink-0 cursor-grab rounded p-1 text-text-secondary hover:text-text-primary active:cursor-grabbing;
  transition: all 0.2s;
}

.drag-handle:is(:hover, :focus-visible) {
  color: var(--ui-accent-text);
}

/* Dragging state - lifted effect */
.rule-item.dragging {
  @apply opacity-40 scale-[0.98];
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.15);
  cursor: grabbing;
}

/* Drop target zone gets a highlight */
.rule-item-container.drop-target .rule-item {
  @apply border-accent;
  opacity: 1;
  background-color: color-mix(in srgb, var(--accent-color) 6%, var(--bg-primary));
}

/* Drop indicator line - thick and obvious */
.drop-indicator {
  @apply absolute left-0 right-0 h-0.5 bg-accent rounded-full;
  z-index: 10;
  transition: all 0.15s ease;
}

.drop-indicator.drop-top {
  @apply top-0;
  transform: translateY(-1px);
}

.drop-indicator.drop-bottom {
  @apply bottom-0;
  transform: translateY(1px);
}

/* Make the line thicker and add shadow */
.drop-indicator::after {
  content: '';
  @apply absolute left-0 right-0 h-2 rounded-full -top-[3px];
  background-color: color-mix(in srgb, var(--accent-color) 20%, transparent);
}

.drop-indicator.drop-bottom::after {
  @apply -bottom-[3px];
}

.rule-detail {
  @apply inline-flex min-w-0 items-center gap-1 break-all;
}

.rule-detail:last-child {
  color: var(--ui-accent-text);
  font-weight: 500;
}

.rule-detail svg {
  flex-shrink: 0;
}

/* Loading spinner */
.animate-spin {
  animation: spin 1s linear infinite;
  display: inline-block;
}

@keyframes spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
.rule-sheet button {
  width: 100%;
  min-height: 48px;
  gap: 0.75rem;
}

@media (width < 768px), (pointer: coarse) {
  .rule-item { padding: 0.75rem 0.375rem 0.75rem 0.875rem; }
  .rule-item button.text-start { min-height: 44px; }
  .rule-item .rule-detail { overflow-wrap: anywhere; white-space: normal; }
}
</style>
