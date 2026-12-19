<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import { PhPlus } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import TagFormModal from './TagFormModal.vue';

interface Props {
  count?: number;
  saving?: boolean;
  initial?: number[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  close: [];
  confirm: [tagIds: number[]];
}>();

const { t } = useI18n();
const store = useAppStore();

const selectedTags = ref<number[]>([...(props.initial || [])]);
const selectedOnly = ref(false);

const availableTags = computed(() => store.tags || []);

// New tag creation state
const showNewTagModal = ref(false);
const search = ref('');
const savingTag = ref(false);
const tagError = ref(false);
const visibleTags = computed(() => {
  const query = search.value.trim().toLocaleLowerCase();
  return availableTags.value.filter(
    (tag) =>
      (!selectedOnly.value || selectedTags.value.includes(tag.id)) &&
      tag.name.toLocaleLowerCase().includes(query)
  );
});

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
      search.value = newTag.name || name;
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
</script>

<template>
  <BaseModal
    :title="t(count ? 'common.action.addTags' : 'modal.tag.selectTags')"
    :height="availableTags.length > 5 ? 'min(38rem, 88dvh)' : 'auto'"
    size="md"
    :loading="saving"
    @close="emit('close')"
  >
    <div class="px-4 pb-2">
      <div class="sticky top-0 z-10 bg-[var(--overlay-paper)] py-2">
        <div class="flex items-center justify-between gap-2">
          <button
            type="button"
            class="overlay-button overlay-ghost min-w-0 whitespace-normal! aria-pressed:bg-[var(--overlay-hover)]"
            :aria-pressed="selectedOnly"
            :disabled="!selectedTags.length && !selectedOnly"
            @click="
              selectedOnly = !selectedOnly;
              search = '';
            "
          >
            {{ t('article.report.selectedOnly') }} ({{ selectedTags.length }})
          </button>
          <button
            type="button"
            class="overlay-button overlay-ghost min-w-0 whitespace-normal!"
            :disabled="saving"
            @click="openNewTagModal"
          >
            <PhPlus :size="16" />{{ t('modal.tag.createNew') }}
          </button>
        </div>
        <input
          v-if="availableTags.length"
          v-model="search"
          type="search"
          :aria-label="t('modal.tag.searchTags')"
          :placeholder="t('modal.tag.searchTags')"
          class="tag-search input-field w-full"
        />
      </div>
      <ul v-if="visibleTags.length" class="divide-y divide-[var(--overlay-line)]">
        <li v-for="tag in visibleTags" :key="tag.id">
          <label
            class="tag-option flex min-h-12 cursor-pointer items-center gap-2.5 px-2 py-1.5 text-sm"
          >
            <input
              v-model="selectedTags"
              type="checkbox"
              :value="tag.id"
              :disabled="saving"
              class="size-5 shrink-0 accent-accent"
            />
            <span
              class="size-2.5 shrink-0 rounded-full ring-1 ring-[var(--overlay-line)]"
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
    </div>
    <template #footer>
      <button
        type="button"
        class="overlay-button overlay-primary w-full"
        :disabled="(!!count && !selectedTags.length) || saving"
        @click="emit('confirm', selectedTags)"
      >
        {{ count ? t('modal.feed.tagFeeds', { count }) : t('common.done') }}
      </button>
    </template>
  </BaseModal>

  <!-- New tag modal -->
  <Teleport to="body">
    <TagFormModal
      v-if="showNewTagModal"
      :editing-tag="null"
      :initial-name="search.trim()"
      :saving="savingTag"
      :error="tagError ? t('common.errors.createFailed') : undefined"
      @close="closeNewTagModal"
      @save="handleSaveTag"
    />
  </Teleport>
</template>

<style scoped>
.tag-option:is(:hover, :focus-within) {
  background-color: var(--overlay-hover);
}
.tag-option:has(:checked) {
  color: var(--ui-accent-text);
  font-weight: 600;
}
</style>
