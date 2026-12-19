<script setup lang="ts">
import ContextMenuTrigger from '@/components/common/ContextMenuTrigger.vue';
import { useI18n } from 'vue-i18n';
import { PhFunnel, PhPencil, PhTrash } from '@phosphor-icons/vue';
import type { SavedFilter } from '@/types/filter';

const { t } = useI18n();

interface Props {
  filter: SavedFilter;
  isActive: boolean;
  isDragging?: boolean;
  isEditMode?: boolean;
  compactMode?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  isDragging: false,
  isEditMode: false,
  compactMode: false,
});

const emit = defineEmits<{
  click: [];
  contextmenu: [event: MouseEvent];
  dragstart: [event: Event];
  dragend: [];
  edit: [filter: SavedFilter];
  delete: [filter: SavedFilter];
}>();

// Handle click
function handleClick() {
  emit('click');
}

// Handle context menu
function handleContextMenu(event: MouseEvent) {
  emit('contextmenu', event);
}

// Handle drag start
function handleDragStart(event: Event) {
  emit('dragstart', event);
}

// Handle drag end
function handleDragEnd() {
  emit('dragend');
}

// Handle edit
function handleEdit(event: Event) {
  event.stopPropagation();
  emit('edit', props.filter);
}

// Handle delete
function handleDelete(event: Event) {
  event.stopPropagation();
  emit('delete', props.filter);
}
</script>

<template>
  <div
    :class="[
      'cursor-pointer select-none transition-colors flex items-center justify-between gap-2',
      isActive
        ? 'bg-[var(--ui-selected)] text-accent font-semibold'
        : 'bg-transparent hover:bg-[var(--ui-hover)]',
      props.compactMode ? 'px-1 sm:px-1.5 py-0.5 sm:py-1' : 'px-2 sm:px-3 py-1.5 sm:py-2 mx-1',
      isDragging ? 'opacity-50' : '',
    ]"
    draggable="true"
    @click="handleClick"
    @contextmenu="handleContextMenu"
    @dragstart="handleDragStart"
    @dragend="handleDragEnd"
  >
    <!-- Icon and filter name -->
    <div class="flex items-center gap-0.5 sm:gap-1 flex-1 min-w-0">
      <PhFunnel
        :size="18"
        class="shrink-0"
        :weight="isActive ? 'fill' : 'duotone'"
        :class="isActive ? 'text-[var(--ui-accent-text)]' : 'text-text-secondary'"
      />
      <span
        :title="filter.name"
        :class="[
          'whitespace-nowrap overflow-hidden text-ellipsis text-xs sm:text-sm font-medium',
          isActive ? 'text-accent' : 'text-text-primary',
        ]"
        >{{ filter.name }}</span
      >
    </div>

    <!-- Edit mode actions -->
    <ContextMenuTrigger v-if="!isEditMode" :subject="filter.name" @open="handleContextMenu" />
    <div v-if="isEditMode" class="flex shrink-0 gap-1">
      <button class="toolbar-button size-7" :title="t('common.edit')" @click="handleEdit">
        <PhPencil :size="14" />
      </button>
      <button
        class="toolbar-button is-danger size-7"
        :title="t('common.delete')"
        @click="handleDelete"
      >
        <PhTrash :size="14" />
      </button>
    </div>
  </div>
</template>
