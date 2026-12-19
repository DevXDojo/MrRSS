<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import { PhCaretDown, PhX } from '@phosphor-icons/vue';
import { mobileControls } from '@/composables/ui/useReaderLayout';
import TagPicker from '../../settings/tags/TagPicker.vue';
import BaseSelect from '@/components/common/BaseSelect.vue';
import type { SelectOption } from '@/types/select';
import TagFormModal from '../../settings/tags/TagFormModal.vue';

interface Props {
  selectedTags: number[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:selectedTags': [value: number[]];
}>();

const { t } = useI18n();
const store = useAppStore();
const picking = ref(false);

const availableTags = computed(() => store.tags || []);

// Build options for BaseSelect
const tagOptions = computed<SelectOption[]>(() => {
  return [
    { value: '', label: t('modal.tag.selectTags') },
    ...availableTags.value.map((tag) => ({
      value: tag.id,
      label: tag.name,
      disabled: props.selectedTags.includes(tag.id),
    })),
  ];
});

// New tag creation state
const showNewTagModal = ref(false);
const savingTag = ref(false);
const tagError = ref(false);

function toggleTag(tagId: number) {
  const newSelection = props.selectedTags.includes(tagId)
    ? props.selectedTags.filter((id) => id !== tagId)
    : [...props.selectedTags, tagId];
  emit('update:selectedTags', newSelection);
}

function removeTag(tagId: number) {
  emit(
    'update:selectedTags',
    props.selectedTags.filter((id) => id !== tagId)
  );
}

function closeNewTagModal() {
  showNewTagModal.value = false;
  pendingTagName.value = '';
}

async function handleSaveTag(name: string, color: string) {
  if (savingTag.value) return;
  savingTag.value = true;
  tagError.value = false;
  try {
    const res = await fetch('/api/tags', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, color }),
    });

    if (res.ok) {
      const newTag = await res.json();
      // Refresh tags in store
      await store.fetchTags();
      // Auto-select the newly created tag
      emit('update:selectedTags', [...props.selectedTags, newTag.id]);
      closeNewTagModal();
      pendingTagName.value = '';
      window.showToast(t('modal.tag.tagCreated'), 'success');
    } else {
      tagError.value = true;
    }
  } catch (e) {
    console.error('Failed to create tag:', e);
    tagError.value = true;
  } finally {
    savingTag.value = false;
  }
}

// Handle select change
function handleSelectChange(value: string | number) {
  if (value !== '') {
    toggleTag(Number(value));
  }
}

// Handle add new tag from dropdown
function handleAddNewTag(tagName: string) {
  tagError.value = false;
  pendingTagName.value = tagName;
  showNewTagModal.value = true;
}

const pendingTagName = ref('');
</script>

<template>
  <div v-if="mobileControls" class="mb-3 sm:mb-4">
    <button
      class="input-field flex w-full items-center justify-between gap-2 text-start"
      type="button"
      aria-haspopup="dialog"
      @click="picking = true"
    >
      <span class="shrink-0">{{ t('modal.tag.selectTags') }}</span>
      <span class="ms-auto truncate text-text-secondary">
        {{ selectedTags.map(id => store.tagMap.get(id)?.name).join(' · ') }}
      </span>
      <PhCaretDown class="shrink-0" />
    </button>
    <Teleport to="body">
      <TagPicker
        v-if="picking"
        :initial="selectedTags"
        @close="picking = false"
        @confirm="emit('update:selectedTags', $event); picking = false"
      />
    </Teleport>
  </div>
  <div v-else class="mb-3 sm:mb-4">
    <label class="block mb-1.5 font-medium text-sm text-text-primary">{{
      t('modal.tag.selectTags')
    }}</label>

    <!-- Selected tags as chips -->
    <div v-if="selectedTags.length > 0" class="flex flex-wrap gap-2 mb-2">
      <span
        v-for="tagId in selectedTags"
        :key="tagId"
        class="inline-flex min-w-0 items-center gap-1.5 ps-1 pe-1 py-0.5 text-xs"
      >
        <span
          class="size-2 shrink-0 rounded-full ring-1 ring-[var(--overlay-line)]"
          :style="{ backgroundColor: store.tagMap.get(tagId)?.color }"
          aria-hidden="true"
        />
        <span class="min-w-0 break-words">{{ store.tagMap.get(tagId)?.name }}</span>
        <button
          type="button"
          class="grid size-5 shrink-0 place-items-center text-text-secondary hover:text-[var(--overlay-danger)] focus-visible:text-[var(--overlay-danger)]"
          :aria-label="t('modal.tag.removeTagName', { name: store.tagMap.get(tagId)?.name })"
          @click="removeTag(tagId)"
        >
          <PhX :size="14" aria-hidden="true" />
        </button>
      </span>
    </div>

    <!-- Available tags dropdown -->
    <BaseSelect
      :model-value="''"
      :options="tagOptions"
      searchable
      allow-add
      :add-placeholder="t('modal.tag.createNew')"
      :position="'auto'"
      @update:model-value="handleSelectChange"
      @add="handleAddNewTag"
    />

    <!-- New tag modal -->
    <Teleport to="body">
      <TagFormModal
        v-if="showNewTagModal"
        :editing-tag="null"
        :initial-name="pendingTagName"
        :saving="savingTag"
        :error="tagError ? t('common.errors.createFailed') : undefined"
        @close="closeNewTagModal"
        @save="handleSaveTag"
      />
    </Teleport>
  </div>
</template>

<style scoped>
/* Styles are now handled by BaseSelect and select.css */
</style>
