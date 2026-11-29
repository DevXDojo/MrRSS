<script setup lang="ts">
import { ref, computed } from 'vue';
import { useI18n } from 'vue-i18n';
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
      <p v-if="message" class="m-0 mb-3 text-text-primary text-sm sm:text-base">
        {{ message }}
      </p>

      <!-- Search Input -->
      <div v-if="searchable" class="mb-3">
        <input
          v-model="searchQuery"
          type="text"
          data-dialog-focus
          :aria-label="t('common.select.searchPlaceholder')"
          :placeholder="t('common.select.searchPlaceholder')"
          class="selection-search w-full rounded-md border px-3 py-2 text-sm"
        />
      </div>

      <!-- Options List -->
      <div class="max-h-64 overflow-y-auto overscroll-contain">
        <label
          v-for="(option, index) in filteredOptions"
          :key="option.value"
          class="selection-option flex min-h-9 cursor-pointer items-center gap-3 px-2 py-1.5"
        >
          <input
            v-model="selectedValues"
            type="checkbox"
            :value="option.value"
            :data-dialog-focus="(!searchable && index === 0) || undefined"
            class="size-4 shrink-0 accent-accent"
          />

          <!-- Option Label -->
          <span class="min-w-0 flex-1 break-words text-sm">
            {{ option.label }}
          </span>

          <!-- Color Indicator -->
          <span
            v-if="option.color"
            class="w-4 h-4 rounded-full border border-border"
            :style="{ backgroundColor: option.color }"
          />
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
          <p role="status" class="me-auto text-xs text-text-secondary">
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
.selection-search {
  border-color: var(--overlay-line);
  background-color: var(--overlay-inset);
}

.selection-option + .selection-option {
  border-top: 1px solid var(--overlay-line);
}

.selection-option:is(:hover, :focus-within, :has(:checked)) {
  background-color: var(--overlay-hover);
}

@media (pointer: coarse) {
  .selection-option {
    min-height: 2.75rem;
  }
}
</style>
