<script setup lang="ts">
import { ref, computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhMagnifyingGlass } from '@phosphor-icons/vue';
import BaseModal from '@/components/common/BaseModal.vue';
import ModalFooter from '@/components/common/ModalFooter.vue';
import type { MultiSelectOption } from '@/types/global';

const { t } = useI18n();

interface Props {
  title?: string;
  message?: string;
  options?: MultiSelectOption[];
  confirmText?: string;
  cancelText?: string;
  searchable?: boolean;
}

// Use i18n translations if not provided
const getConfirmText = (customText?: string) => customText || t('common.confirm');
const getCancelText = (customText?: string) => customText || t('common.cancel');

const emit = defineEmits<{
  confirm: [values: string[]];
  cancel: [];
  close: [];
}>();

const props = withDefaults(defineProps<Props>(), {
  title: 'Select',
  message: '',
  options: () => [],
  confirmText: undefined,
  cancelText: undefined,
  searchable: false,
});

const selectedValues = ref<string[]>([]);
const searchQuery = ref('');

// Filter options based on search query
const filteredOptions = computed(() => {
  if (!props.searchable || !searchQuery.value.trim()) {
    return props.options;
  }

  const query = searchQuery.value.toLowerCase().trim();
  return props.options.filter((option: MultiSelectOption) =>
    option.label.toLowerCase().includes(query)
  );
});

function handleConfirm() {
  emit('confirm', selectedValues.value);
  emit('close');
}

function handleCancel() {
  emit('cancel');
  emit('close');
}
</script>

<template>
  <BaseModal :title="title" size="md" :closable="false" :z-index="150" @close="handleCancel">
    <!-- Body -->
    <div class="px-4 py-3 sm:px-5 sm:py-4">
      <p v-if="message" class="m-0 mb-3 text-sm leading-relaxed text-[var(--ui-muted)]">
        {{ message }}
      </p>

      <!-- Search Input -->
      <div v-if="searchable" class="relative mb-2">
        <PhMagnifyingGlass
          :size="16"
          aria-hidden="true"
          class="pointer-events-none absolute start-3 top-1/2 -translate-y-1/2 text-text-secondary"
        />
        <input
          v-model="searchQuery"
          type="text"
          :aria-label="t('common.select.searchPlaceholder')"
          :placeholder="t('common.select.searchPlaceholder')"
          class="selection-search input-field w-full ps-9"
        />
      </div>

      <!-- Options List -->
      <div class="max-h-64 overflow-y-auto overscroll-contain">
        <label
          v-for="option in filteredOptions"
          :key="option.value"
          class="selection-option flex min-h-9 cursor-pointer items-center gap-2.5 px-2 py-1.5"
        >
          <input
            v-model="selectedValues"
            type="checkbox"
            :value="option.value"
            class="size-4 shrink-0 accent-accent"
          />

          <span
            v-if="option.color"
            class="size-2.5 shrink-0 rounded-full ring-1 ring-[var(--overlay-line)]"
            :style="{ backgroundColor: option.color }"
            aria-hidden="true"
          />
          <span class="min-w-0 flex-1 break-words text-sm">{{ option.label }}</span>
        </label>

        <!-- Empty State -->
        <div
          v-if="filteredOptions.length === 0"
          class="px-3 py-8 text-center text-text-secondary text-sm"
        >
          {{
            searchable && searchQuery ? t('common.select.noResults') : t('common.select.noOptions')
          }}
        </div>
      </div>
    </div>

    <!-- Footer -->
    <template #footer>
      <ModalFooter
        :secondary-button="{
          label: getCancelText(cancelText),
          onClick: handleCancel,
        }"
        :primary-button="{
          label: getConfirmText(confirmText),
          onClick: handleConfirm,
        }"
      >
        <template #left>
          <p role="status" class="me-auto text-xs tabular-nums text-[var(--ui-muted)]">
            {{
              t('common.search.totalAndSelected', {
                total: options.length,
                selected: selectedValues.length,
              })
            }}
          </p>
        </template>
      </ModalFooter>
    </template>
  </BaseModal>
</template>

<style scoped>
.selection-option:is(:hover, :focus-within) {
  background-color: var(--overlay-hover);
}

.selection-option:has(:checked) {
  color: var(--ui-accent-text);
  font-weight: 600;
}

@media (pointer: coarse) {
  .selection-option {
    min-height: 2.75rem;
  }
}
</style>
