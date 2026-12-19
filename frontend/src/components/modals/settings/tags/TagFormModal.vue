<script setup lang="ts">
import { ref, computed, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import type { Tag } from '@/types/models';
import { PhCheck, PhTag } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';

interface Props {
  editingTag: Tag | null;
  initialName?: string;
  saving?: boolean;
  error?: string;
}

const props = withDefaults(defineProps<Props>(), {
  initialName: '',
});

const emit = defineEmits<{
  close: [];
  save: [name: string, color: string];
}>();

const { t } = useI18n();
const store = useAppStore();

const newTagName = ref('');
const newTagColor = ref('#3B82F6');
const nameId = useId();

// Predefined colors - sorted by color wheel
const predefinedColors = [
  '#EF4444', // red
  '#F97316', // orange
  '#EAB308', // yellow
  '#84CC16', // lime
  '#10B981', // green
  '#06B6D4', // cyan
  '#3B82F6', // blue
  '#6366F1', // indigo
  '#8B5CF6', // violet
  '#EC4899', // pink
];

// Initialize form when editingTag changes
watch(
  () => props.editingTag,
  (tag) => {
    if (tag) {
      newTagName.value = tag.name;
      newTagColor.value = tag.color;
    } else {
      newTagName.value = props.initialName || '';
      newTagColor.value = '#3B82F6';
    }
  },
  { immediate: true }
);

// Computed feeds for the tag being edited
const feedsForTag = computed(() => {
  if (!props.editingTag) return [];
  return store.feeds.filter((f) => f.tags?.some((t) => t.id === props.editingTag!.id));
});

function saveTag(event?: KeyboardEvent) {
  if (props.saving || event?.isComposing || event?.repeat) return;
  const name = newTagName.value.trim();
  if (!name) {
    return;
  }
  emit('save', name, newTagColor.value);
}

function closeForm() {
  emit('close');
}

// Computed title
const modalTitle = computed(() => {
  return props.editingTag ? t('modal.tag.editTag') : t('modal.tag.createTag');
});

// Computed button text
const saveButtonText = computed(() => {
  return props.editingTag ? t('common.action.save') : t('common.action.add');
});
</script>

<template>
  <!-- Tag Form Modal -->
  <BaseModal
    :title="modalTitle"
    size="md"
    :z-index="110"
    :loading="saving"
    :before-close="() => !saving"
    @close="closeForm"
  >
    <!-- Form -->
    <div class="tag-form space-y-4 p-4 sm:px-5">
      <!-- Name -->
      <div>
        <label :for="nameId" class="mb-1.5 block text-sm font-medium">
          {{ t('modal.tag.name') }}
        </label>
        <div class="relative">
          <PhTag
            :size="17"
            weight="fill"
            aria-hidden="true"
            :style="{ color: newTagColor }"
            class="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2"
          />
          <input
            v-model="newTagName"
            :id="nameId"
            :disabled="saving"
            type="text"
            class="input-field w-full ps-10"
            :placeholder="t('modal.tag.name')"
            @keydown.enter="saveTag"
          />
        </div>
      </div>

      <!-- Color -->
      <fieldset :disabled="saving">
        <legend class="mb-1.5 flex items-center gap-2 text-sm font-medium">
          {{ t('modal.tag.color') }}
        </legend>
        <div class="tag-palette">
          <button
            v-for="color in predefinedColors"
            :key="color"
            type="button"
            :aria-label="t('modal.tag.colorChoice', { color })"
            :aria-pressed="newTagColor === color"
            class="tag-swatch grid size-8 cursor-pointer place-items-center"
            :style="{ backgroundColor: color }"
            @click="newTagColor = color"
          >
            <PhCheck
              v-if="newTagColor === color"
              :size="18"
              weight="bold"
              class="swatch-check"
              aria-hidden="true"
            />
          </button>
        </div>
      </fieldset>

      <!-- Feeds using this tag (only for editing) -->
      <div v-if="editingTag && feedsForTag.length > 0" class="pt-4 border-t border-border">
        <h4 class="mb-2 text-sm font-medium">
          {{ t('modal.tag.assignedFeeds', { count: feedsForTag.length }) }}
        </h4>
        <ul
          class="max-h-40 divide-y divide-[var(--overlay-line)] overflow-y-auto overscroll-contain"
        >
          <li
            v-for="feed in feedsForTag"
            :key="feed.id"
            class="break-words py-1.5 text-sm text-text-secondary"
          >
            {{ feed.title }}
          </li>
        </ul>
      </div>
    </div>

    <!-- Footer -->
    <template #footer>
      <p v-if="error" role="alert" class="mb-2 text-sm text-[var(--overlay-danger)]">{{ error }}</p>
      <ModalFooter
        align="right"
        :secondary-button="{
          label: t('common.action.cancel'),
          disabled: saving,
          onClick: closeForm,
        }"
        :primary-button="{
          label: saveButtonText,
          disabled: !newTagName.trim() || saving,
          loading: saving,
          onClick: saveTag,
        }"
      />
    </template>
  </BaseModal>
</template>

<style scoped>
@reference "../../../../style.css";
.tag-form {
  container-type: inline-size;
}

.tag-palette {
  display: grid;
  grid-template-columns: repeat(10, 2rem);
  justify-content: space-between;
  gap: 0.625rem 0.5rem;
  padding-block: 0.125rem;
}

@container (max-width: 24.5rem) {
  .tag-palette {
    grid-template-columns: repeat(5, minmax(0, 2rem));
    max-width: 17rem;
  }
}

.tag-swatch {
  border-radius: 50%;
  box-shadow: inset 0 0 0 1px rgb(0 0 0 / 12%);
}

.tag-swatch:hover {
  box-shadow: 0 0 0 2px var(--ui-hairline);
}

.tag-swatch[aria-pressed='true'] {
  box-shadow:
    0 0 0 2px var(--overlay-paper),
    0 0 0 4px var(--accent-color);
}

.swatch-check {
  color: #fff;
  filter: drop-shadow(0 1px 2px #000);
}
@media (width < 768px), (pointer: coarse) {
  .tag-palette { grid-template-columns: repeat(5, minmax(0, 44px)); max-width: 18rem; }
  .tag-swatch { width: 100%; height: auto; aspect-ratio: 1; }
}
</style>
