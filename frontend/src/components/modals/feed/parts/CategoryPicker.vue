<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhCheck, PhFolder, PhFolderPlus } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';

const props = defineProps<{
  categories: string[];
  current?: string;
  count?: number;
  saving?: boolean;
}>();
const emit = defineEmits<{ close: []; select: [value: string] }>();
const { t } = useI18n();
const choicesRoot = ref<HTMLElement>();
const query = ref('');
const destination = ref(props.current);
const name = computed(() => query.value.trim());
const choices = computed(() => {
  const all = new Set(['', ...props.categories]);
  if (destination.value) all.add(destination.value);
  const values = [...all];
  if (props.count && destination.value !== undefined) {
    values.splice(values.indexOf(destination.value), 1);
    values.unshift(destination.value);
  }
  return values.filter((value) =>
    label(value).toLocaleLowerCase().includes(name.value.toLocaleLowerCase())
  );
});
const create = computed(
  () => name.value && !choices.value.some((value) => label(value) === name.value)
);

function label(value: string) {
  return value || t('sidebar.feedList.uncategorized');
}
function choose(value: string) {
  if (props.saving) return;
  if (!props.count) return emit('select', value);
  destination.value = value;
  if (choicesRoot.value) choicesRoot.value.scrollTop = 0;
  query.value = '';
  if (document.activeElement instanceof HTMLInputElement) document.activeElement.blur();
}
</script>

<template>
  <BaseModal
    size="md"
    :height="categories.length > 5 ? 'min(38rem, 88dvh)' : 'auto'"
    :loading="saving"
    :title="t(count ? 'common.action.moveFeeds' : 'common.form.category')"
    @close="emit('close')"
  >
    <div ref="choicesRoot" class="h-full overflow-y-auto overscroll-contain">
      <div class="sticky top-0 z-10 bg-[var(--overlay-paper)] px-4 py-3">
        <input
          v-model="query"
          type="search"
          class="input-field w-full"
          :aria-label="t('modal.feed.findCategory')"
          :placeholder="t('modal.feed.findCategory')"
          :disabled="saving"
          @input="count && (destination = undefined)"
        />
      </div>
      <div class="category-choices px-3 pb-3">
        <button
          v-if="create"
          type="button"
          class="text-[var(--ui-accent-text)]"
          @click="choose(name)"
        >
          <PhFolderPlus :size="20" class="shrink-0" />
          <span>{{ t('modal.feed.createCategory', { name }) }}</span>
        </button>
        <button
          v-for="value in choices"
          :key="value"
          type="button"
          :aria-pressed="value === destination"
          @click="choose(value)"
        >
          <PhFolder :size="20" class="shrink-0" />
          <span>{{ label(value) }}</span>
          <PhCheck v-if="value === destination" :size="18" weight="bold" class="ms-auto shrink-0" />
        </button>
      </div>
    </div>
    <template v-if="count" #footer>
      <div class="flex min-w-0 items-center justify-between gap-3">
        <span class="text-sm text-text-secondary">{{
          t('modal.feed.selectedFeeds', { count })
        }}</span>
        <button
          type="button"
          class="overlay-button overlay-primary min-w-24"
          :disabled="saving || destination === undefined"
          @click="destination !== undefined && emit('select', destination)"
        >
          {{ t('common.action.move') }}
        </button>
      </div>
    </template>
  </BaseModal>
</template>

<style scoped>
.category-choices button {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  width: 100%;
  min-height: 48px;
  text-align: start;
  padding: 0.625rem;
  font-size: 0.9375rem;
  border-radius: 0.625rem;
  overflow-wrap: anywhere;
}
.category-choices button:is(:hover, [aria-pressed='true']) {
  background: var(--overlay-hover);
  color: var(--ui-accent-text);
}
</style>
