<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhPlus, PhTrash } from '@phosphor-icons/vue';

interface Props {
  modelValue: string;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const { t } = useI18n();
const newPrompt = ref('');

const prompts = computed<string[]>(() => {
  try {
    const parsed = JSON.parse(props.modelValue || '[]');
    return Array.isArray(parsed) ? parsed.filter((item): item is string => typeof item === 'string') : [];
  } catch {
    return [];
  }
});

function addPrompt() {
  const prompt = newPrompt.value.trim();
  if (!prompt || prompts.value.includes(prompt)) return;
  emit('update:modelValue', JSON.stringify([...prompts.value, prompt]));
  newPrompt.value = '';
}

function removePrompt(index: number) {
  emit('update:modelValue', JSON.stringify(prompts.value.filter((_, itemIndex) => itemIndex !== index)));
}
</script>

<template>
  <div class="w-full space-y-1">
    <div v-if="prompts.length > 0" class="divide-y divide-border rounded-md border border-border bg-bg-primary">
      <div
        v-for="(prompt, index) in prompts"
        :key="`${prompt}-${index}`"
        class="flex min-w-0 items-center gap-1 ps-2 pe-0.5"
      >
        <span class="min-w-0 flex-1 truncate text-sm text-text-primary" :title="prompt">
          {{ prompt }}
        </span>
        <button
          type="button"
          class="setting-icon-action setting-icon-action-danger"
          :title="t('setting.ai.removeQuickPrompt')"
          :aria-label="t('setting.ai.removeQuickPrompt')"
          @click="removePrompt(index)"
        >
          <PhTrash :size="16" />
        </button>
      </div>
    </div>

    <div class="flex flex-wrap gap-1">
      <input
        v-model="newPrompt"
        type="text"
        maxlength="500"
        class="min-h-[var(--ui-control-height)] min-w-24 flex-1 rounded-md border border-border bg-bg-primary px-2 text-sm text-text-primary outline-none transition-colors focus:border-accent"
        :placeholder="t('setting.ai.quickPromptPlaceholder')"
        :aria-label="t('setting.ai.quickPromptPlaceholder')"
        @keydown.enter.prevent="addPrompt"
      />
      <button
        type="button"
        class="btn-secondary shrink-0"
        :disabled="!newPrompt.trim()"
        @click="addPrompt"
      >
        <PhPlus :size="16" />
        {{ t('common.action.add') }}
      </button>
    </div>
  </div>
</template>
