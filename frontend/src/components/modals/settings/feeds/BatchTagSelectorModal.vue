<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import { PhPlus } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import TagFormModal from '../tags/TagFormModal.vue';

interface Props {
  show: boolean;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
  confirm: [tagIds: number[]];
}>();

const { t } = useI18n();
const store = useAppStore();

const selectedTags = ref<number[]>([]);

const availableTags = computed(() => store.tags || []);

// New tag creation state
const showNewTagModal = ref(false);
const search = ref('');
const savingTag = ref(false);
const tagError = ref(false);
const visibleTags = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return query
    ? availableTags.value.filter((tag) => tag.name.toLocaleLowerCase().includes(query))
    : availableTags.value;
});

// Reset selection when modal opens/closes
watch(
  () => props.show,
  (newValue) => {
    if (!newValue) {
      selectedTags.value = [];
      search.value = '';
    }
  }
);

function openNewTagModal() {
  tagError.value = false;
  showNewTagModal.value = true;
}

function closeNewTagModal() {
  showNewTagModal.value = false;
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
      selectedTags.value = [...selectedTags.value, newTag.id];
      closeNewTagModal();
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

function handleConfirm() {
  if (!selectedTags.value.length) return;
  emit('confirm', selectedTags.value);
  emit('close');
}

function handleCancel() {
  emit('close');
}

function handleClose() {
  emit('close');
}
</script>

<template>
  <BaseModal
    v-if="show"
    :title="t('common.action.addTags')"
    size="md"
    :closable="false"
    @close="handleClose"
  >
    <div class="space-y-3 px-4 py-3 sm:px-5 sm:py-4">
      <p class="text-sm text-text-secondary">{{ t('modal.feed.selectTagsToAdd') }}</p>
      <input
        v-if="availableTags.length"
        v-model="search"
        type="search"
        data-dialog-focus
        :aria-label="t('modal.tag.searchTags')"
        :placeholder="t('modal.tag.searchTags')"
        class="tag-search w-full rounded-md border px-3 py-2 text-sm"
      />
      <ul
        v-if="visibleTags.length"
        class="max-h-64 divide-y divide-[var(--overlay-line)] overflow-y-auto overscroll-contain"
      >
        <li v-for="tag in visibleTags" :key="tag.id">
          <label
            class="tag-option flex min-h-10 cursor-pointer items-center gap-2.5 px-2 py-1.5 text-sm"
          >
            <input
              v-model="selectedTags"
              type="checkbox"
              :value="tag.id"
              class="size-4 shrink-0 accent-accent"
            />
            <span
              class="size-2.5 shrink-0 rounded-full"
              :style="{ backgroundColor: tag.color }"
              aria-hidden="true"
            />
            <span class="min-w-0 break-words">{{ tag.name }}</span>
          </label>
        </li>
      </ul>
      <p v-else class="text-sm text-text-secondary">
        {{ t(availableTags.length ? 'common.select.noResults' : 'modal.tag.noTags') }}
      </p>
      <p class="text-xs text-text-secondary" role="status">
        {{
          t('common.search.totalAndSelected', {
            total: availableTags.length,
            selected: selectedTags.length,
          })
        }}
      </p>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        :secondary-button="{
          label: t('common.cancel'),
          onClick: handleCancel,
        }"
        :primary-button="{
          label: t('common.action.add'),
          disabled: !selectedTags.length,
          onClick: handleConfirm,
        }"
      >
        <template #left>
          <button
            type="button"
            class="overlay-button overlay-ghost me-auto"
            @click="openNewTagModal"
          >
            <PhPlus :size="16" aria-hidden="true" />{{ t('modal.tag.createNew') }}
          </button>
        </template>
      </ModalFooter>
    </template>
  </BaseModal>

  <!-- New tag modal -->
  <Teleport to="body">
    <TagFormModal
      v-if="showNewTagModal"
      :editing-tag="null"
      :saving="savingTag"
      :error="tagError ? t('common.errors.createFailed') : undefined"
      @close="closeNewTagModal"
      @save="handleSaveTag"
    />
  </Teleport>
</template>

<style scoped>
.tag-search {
  border-color: var(--overlay-line);
  background-color: var(--overlay-inset);
}

.tag-option:is(:hover, :focus-within, :has(:checked)) {
  background-color: var(--overlay-hover);
}
</style>
