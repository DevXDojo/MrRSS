<script setup lang="ts">
import { computed, ref, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import type { Tag } from '@/types/models';
import { PhPencil, PhTrash, PhTag } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import TagFormModal from './TagFormModal.vue';

const { t } = useI18n();
const store = useAppStore();

const emit = defineEmits<{
  close: [];
}>();

// State
const tags = ref<Tag[]>([]);
const editingTag = ref<Tag | null>(null);
const showAddForm = ref(false);
const tagsLoading = ref(true);
const tagsLoadError = ref(false);
const saving = ref(false);
const saveError = ref(false);
const deleting = ref<number | null>(null);
const search = ref('');
const visibleTags = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return query
    ? tags.value.filter((tag) => tag.name.toLocaleLowerCase().includes(query))
    : tags.value;
});

// Fetch tags on mount
onMounted(async () => {
  await fetchTags();
});

async function fetchTags() {
  tagsLoading.value = true;
  tagsLoadError.value = false;

  try {
    const res = await fetch('/api/tags');
    if (!res.ok) {
      throw new Error(`Failed to fetch tags: HTTP ${res.status}`);
    }

    const data: unknown = await res.json();
    tags.value = Array.isArray(data) ? (data as Tag[]) : [];
  } catch (e) {
    console.error('Failed to fetch tags:', e);
    tags.value = [];
    tagsLoadError.value = true;
    window.showToast(t('modal.tag.loadFailed'), 'error');
  } finally {
    tagsLoading.value = false;
  }
}

function openAddForm() {
  saveError.value = false;
  editingTag.value = null;
  showAddForm.value = true;
}

function openEditForm(tag: Tag) {
  saveError.value = false;
  editingTag.value = tag;
  showAddForm.value = true;
}

async function handleSaveTag(name: string, color: string) {
  if (saving.value) return;
  saving.value = true;
  saveError.value = false;
  try {
    const tag = editingTag.value;
    const response = await fetch(tag ? '/api/tags/update' : '/api/tags', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(
        tag ? { id: tag.id, position: tag.position, name, color } : { name, color }
      ),
    });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    await fetchTags();
    showAddForm.value = false;
    editingTag.value = null;

    // Refresh store tags
    await store.fetchTags();
  } catch (e) {
    console.error('Failed to save tag:', e);
    saveError.value = true;
  } finally {
    saving.value = false;
  }
}

async function deleteTag(tag: Tag) {
  if (deleting.value !== null) return;
  deleting.value = tag.id;
  try {
    const confirmed = await window.showConfirm({
      title: t('modal.tag.deleteTag', { name: tag.name }),
      message: t('modal.tag.confirmDelete'),
      confirmText: t('common.delete'),
      isDanger: true,
    });
    if (!confirmed) return;
    const response = await fetch('/api/tags/delete', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: tag.id }),
    });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);

    await fetchTags();

    // Refresh store tags
    await store.fetchTags();
  } catch (e) {
    console.error('Failed to delete tag:', e);
    window.showToast(t('modal.tag.deleteFailed'), 'error');
  } finally {
    deleting.value = null;
  }
}

function getFeedCount(tag: Tag): number {
  return store.feeds.filter((f) => f.tags?.some((t) => t.id === tag.id)).length;
}

function handleEditTag(tag: Tag) {
  openEditForm(tag);
}

function handleDeleteTag(tag: Tag) {
  deleteTag(tag);
}

function closeForm() {
  showAddForm.value = false;
  editingTag.value = null;
}

function close() {
  emit('close');
}
</script>

<template>
  <!-- Tag Management Modal -->
  <BaseModal :title="t('modal.tag.manageTags')" size="md" mobile="page" :z-index="100" @close="close">
    <!-- Content -->
    <div class="px-4 py-3 sm:px-5 sm:py-4">
      <!-- Loading state -->
      <div v-if="tagsLoading" class="space-y-3 py-4" data-testid="tag-management-loading">
        <div v-for="index in 3" :key="index" class="h-9 animate-pulse rounded bg-bg-tertiary" />
      </div>

      <!-- Error state -->
      <div
        v-else-if="tagsLoadError"
        class="flex flex-col items-center py-12 text-center text-text-secondary"
        data-testid="tag-management-error"
      >
        <p>{{ t('modal.tag.loadFailed') }}</p>
        <button type="button" class="overlay-button overlay-primary mt-4" @click="fetchTags">
          {{ t('modal.tag.retry') }}
        </button>
      </div>

      <template v-else-if="tags.length">
        <input
          v-if="tags.length > 6 || search"
          v-model="search"
          :aria-label="t('modal.tag.searchTags')"
          :placeholder="t('modal.tag.searchTags')"
          class="tag-search mb-3 input-field w-full"
          type="search"
        />
        <ul class="divide-y divide-[var(--overlay-line)]">
          <li
            v-for="tag in visibleTags"
            :key="tag.id"
            class="flex min-w-0 items-center gap-2 px-2 py-1.5 hover:bg-[var(--ui-hover)] focus-within:text-accent"
          >
            <span
              class="size-3 shrink-0 rounded-full ring-1 ring-[var(--overlay-line)]"
              :style="{ backgroundColor: tag.color }"
              aria-hidden="true"
            />
            <div class="min-w-0 flex-1">
              <span class="block break-words text-sm font-medium">{{ tag.name }}</span>
              <span class="block text-xs text-text-secondary tabular-nums">
                {{ t('modal.tag.assignedFeeds', { count: getFeedCount(tag) }) }}
              </span>
            </div>
            <button
              type="button"
              class="tag-edit overlay-icon-button"
              :title="t('modal.tag.editTag')"
              :aria-label="t('modal.tag.editTagName', { name: tag.name })"
              @click="handleEditTag(tag)"
            >
              <PhPencil :size="16" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="overlay-icon-button tag-delete"
              :title="t('common.delete')"
              :aria-label="t('modal.tag.deleteTag', { name: tag.name })"
              :aria-disabled="deleting !== null"
              @click="handleDeleteTag(tag)"
            >
              <PhTrash :size="16" aria-hidden="true" />
            </button>
          </li>
        </ul>
        <p v-if="!visibleTags.length" class="text-sm text-text-secondary">
          {{ t('common.select.noResults') }}
        </p>
      </template>
      <p
        v-else
        class="flex items-center gap-3 py-2 text-sm text-text-secondary"
        data-testid="tag-management-empty"
      >
        <PhTag :size="26" weight="duotone" class="text-[var(--ui-ink)]" aria-hidden="true" />
        {{ t('modal.tag.noTags') }}
      </p>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        align="right"
        :primary-button="{
          label: t('modal.tag.addNew'),
          onClick: openAddForm,
        }"
      />
    </template>

    <!-- Tag Form Modal (Nested) -->
    <TagFormModal
      v-if="showAddForm"
      :editing-tag="editingTag"
      :saving="saving"
      :error="saveError ? t('common.errors.savingSettings') : undefined"
      @close="closeForm"
      @save="handleSaveTag"
    />
  </BaseModal>
</template>

<style scoped>
.tag-delete:hover {
  color: var(--overlay-danger);
}
</style>
