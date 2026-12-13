<script setup lang="ts">
import { ref, watch, onMounted } from 'vue';
import { PhPlus, PhTrash } from '@phosphor-icons/vue';
import KeyValueInput from './KeyValueInput.vue';

export interface KeyValuePair {
  id: string;
  key: string;
  value: string;
}

interface Props {
  modelValue: string; // JSON string of key-value pairs
  keyPlaceholder?: string;
  valuePlaceholder?: string;
  addButtonText?: string;
  removeButtonTitle?: string;
  emptyKeyWarning?: string;
  emptyValueWarning?: string;
  debounceMs?: number;
  /** Only allow ASCII characters (for HTTP headers) */
  asciiOnly?: boolean;
  compact?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  keyPlaceholder: 'Key',
  valuePlaceholder: 'Value',
  addButtonText: 'Add',
  removeButtonTitle: 'Remove',
  emptyKeyWarning: '',
  emptyValueWarning: '',
  debounceMs: 500,
  asciiOnly: false,
});

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

// Parse JSON string to array
function parseJsonString(jsonString: string): KeyValuePair[] {
  if (!jsonString || jsonString.trim() === '') return [];
  try {
    const parsed = JSON.parse(jsonString) as Record<string, string>;
    return Object.entries(parsed).map(([key, value], index) => ({
      id: `${Date.now()}-${index}`,
      key,
      value,
    }));
  } catch {
    return [];
  }
}

// Convert array to JSON string
function jsonStringify(pairs: KeyValuePair[]): string {
  const validPairs = pairs.filter((p) => p.key.trim() !== '');
  if (validPairs.length === 0) return '';
  const obj: Record<string, string> = {};
  validPairs.forEach((p) => {
    obj[p.key] = p.value;
  });
  return JSON.stringify(obj);
}

const pairs = ref<KeyValuePair[]>([]);
let saveTimeout: ReturnType<typeof setTimeout> | null = null;

function loadPairs() {
  pairs.value = parseJsonString(props.modelValue);
}

function updateKey(pairId: string, value: string) {
  const pair = pairs.value.find((p) => p.id === pairId);
  if (pair) {
    pair.key = value;
    debouncedSave();
  }
}

function updateValue(pairId: string, value: string) {
  const pair = pairs.value.find((p) => p.id === pairId);
  if (pair) {
    pair.value = value;
    debouncedSave();
  }
}

function savePairs() {
  const jsonString = jsonStringify(pairs.value);
  emit('update:modelValue', jsonString);
}

function addPair() {
  pairs.value.push({
    id: `${Date.now()}-${Math.random()}`,
    key: '',
    value: '',
  });
  debouncedSave();
}

function removePair(id: string) {
  const index = pairs.value.findIndex((p) => p.id === id);
  if (index !== -1) {
    pairs.value.splice(index, 1);
    debouncedSave();
  }
}

function debouncedSave() {
  if (saveTimeout) clearTimeout(saveTimeout);
  if (props.debounceMs <= 0) {
    savePairs();
    return;
  }
  saveTimeout = setTimeout(() => {
    savePairs();
    saveTimeout = null;
  }, props.debounceMs);
}

// Watch for external changes
watch(
  () => props.modelValue,
  (newValue) => {
    if (newValue !== jsonStringify(pairs.value)) loadPairs();
  }
);

onMounted(() => {
  loadPairs();
});

// Export for component usage
defineOptions({
  name: 'KeyValueList',
});
</script>

<template>
  <div class="key-value-list w-full" :class="{ 'key-value-list-compact': compact && pairs.length }">
    <div v-if="pairs.length" class="key-value-pairs min-w-0 space-y-1">
      <div v-for="pair in pairs" :key="pair.id" class="key-value-pair">
        <KeyValueInput
          :model-value="pair.key"
          :placeholder="keyPlaceholder"
          :ascii-only="asciiOnly"
          :commit-on-input="debounceMs <= 0"
          @update:model-value="updateKey(pair.id, $event)"
        />
        <KeyValueInput
          :model-value="pair.value"
          :placeholder="valuePlaceholder"
          :ascii-only="asciiOnly"
          :commit-on-input="debounceMs <= 0"
          @update:model-value="updateValue(pair.id, $event)"
        />
        <button
          type="button"
          class="setting-icon-action setting-icon-action-danger"
          :title="removeButtonTitle"
          :aria-label="removeButtonTitle"
          @click="removePair(pair.id)"
        >
          <PhTrash :size="14" class="sm:w-4 sm:h-4" />
        </button>
      </div>
    </div>
    <button
      type="button"
      class="key-value-add btn-secondary text-xs"
      @click="addPair"
    >
      <PhPlus :size="14" class="sm:w-4 sm:h-4" />
      <span>{{ addButtonText }}</span>
    </button>
  </div>
</template>

<style scoped>
.key-value-pair {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr) auto;
  align-items: center;
  gap: 0.375rem;
}

@container settings-pane (max-width: 28rem) {
  .key-value-pair + .key-value-pair {
    padding-block-start: 0.5rem;
    border-block-start: 1px solid var(--ui-line);
  }
  .key-value-pair { grid-template-columns: minmax(0, 1fr) auto; }
  .key-value-pair > :nth-child(2) { grid-column: 1 / -1; grid-row: 2; }
  .key-value-pair > button { grid-column: 2; grid-row: 1; }
}

.key-value-pairs + .key-value-add {
  margin-block-start: 0.25rem;
}

@media (pointer: fine) {
  .key-value-list-compact {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 0.25rem 0.5rem;
  }

  .key-value-list-compact .key-value-pairs {
    flex: 1 1 14rem;
  }

  .key-value-list-compact .key-value-add {
    margin-block-start: 0;
    margin-inline-start: auto;
  }
}
</style>
