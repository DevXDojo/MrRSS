<script setup lang="ts">
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { PhBookOpen, PhCursorClick } from '@phosphor-icons/vue';
import XPathPicker from './XPathPicker.vue';
import type { ProxyMode } from '@/composables/feed/useFeedForm';
import type { XPathSelection } from '@/utils/xpathPicker';
import BaseSelect from '@/components/common/BaseSelect.vue';
import { openInBrowser } from '@/utils/browser';
import type { SelectOption } from '@/types/select';

interface Props {
  mode: 'add' | 'edit';
  url: string;
  proxyMode: ProxyMode;
  xpathType: 'HTML+XPath' | 'XML+XPath';
  xpathItem: string;
  xpathItemTitle: string;
  xpathItemContent: string;
  xpathItemUri: string;
  xpathItemAuthor: string;
  xpathItemTimestamp: string;
  xpathItemTimeFormat: string;
  xpathItemThumbnail: string;
  xpathItemCategories: string;
  xpathItemUid: string;
  isUrlInvalid?: boolean;
  isXpathItemInvalid?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  isUrlInvalid: false,
  isXpathItemInvalid: false,
});

const emit = defineEmits<{
  'update:url': [value: string];
  'update:xpath-type': [value: string];
  'update:xpath-item': [value: string];
  'update:xpath-item-title': [value: string];
  'update:xpath-item-content': [value: string];
  'update:xpath-item-uri': [value: string];
  'update:xpath-item-author': [value: string];
  'update:xpath-item-timestamp': [value: string];
  'update:xpath-item-time-format': [value: string];
  'update:xpath-item-thumbnail': [value: string];
  'update:xpath-item-categories': [value: string];
  'update:xpath-item-uid': [value: string];
}>();

const { t, locale } = useI18n();
const showPicker = ref(false);
function applySelection(selection: XPathSelection) {
  emit('update:xpath-item', selection.item);
  emit('update:xpath-item-title', selection.title);
  emit('update:xpath-item-uri', selection.uri);
  emit('update:xpath-item-content', selection.content);
  emit('update:xpath-item-timestamp', selection.timestamp);
  emit('update:xpath-item-thumbnail', selection.thumbnail);
  emit('update:xpath-item-uid', selection.uri);
  emit('update:xpath-item-author', '');
  emit('update:xpath-item-categories', '');
  showPicker.value = false;
}

// Build options for BaseSelect
const xpathTypeOptions = computed<SelectOption[]>(() => {
  return [
    { value: 'HTML+XPath', label: t('modal.feed.xpathHtml') },
    { value: 'XML+XPath', label: t('modal.feed.xpathXml') },
  ];
});

function openDocumentation() {
  const docUrl = locale.value.startsWith('zh')
    ? 'https://github.com/DevXDojo/MrRSS/blob/main/docs/XPATH_MODE.zh.md'
    : 'https://github.com/DevXDojo/MrRSS/blob/main/docs/XPATH_MODE.md';
  openInBrowser(docUrl);
}

// Hardcoded XPath placeholders - same across all languages
const xpathPlaceholders = {
  xpathItem: '//div[contains(@class, "post")]',
  xpathItemTitle: './/h1[contains(@class, "title")]',
  xpathItemUri: './/a[contains(@class, "link")]/@href',
  xpathItemContent: './/div[contains(@class, "content")]',
  xpathItemAuthor: './/span[contains(@class, "author")]',
  xpathItemTimestamp: './/time/@datetime',
  xpathItemTimeFormat: '2006-01-02 15:04:05',
  xpathItemThumbnail: './/img/@src',
  xpathItemCategories: './/span[contains(@class, "tag")]',
  xpathItemUid: './/article/@id',
};
</script>

<template>
  <div class="mb-3 sm:mb-4">
    <div class="mb-3">
      <label class="block mb-1 sm:mb-1.5 font-semibold text-xs sm:text-sm text-text-secondary"
        >{{ t('modal.feed.sourceUrl') }} <span class="text-[var(--overlay-danger)]">*</span></label
      >
      <input
        :value="props.url"
        type="text"
        :placeholder="t('modal.feed.sourceUrlPlaceholder')"
        :class="[
          'input-field w-full font-mono',
          props.mode === 'add' && props.isUrlInvalid ? 'border-red-500' : '',
        ]"
        @input="emit('update:url', ($event.target as HTMLInputElement).value)"
      />
    </div>

    <div class="mb-3">
      <label class="block mb-1 sm:mb-1.5 font-semibold text-xs sm:text-sm text-text-secondary">{{
        t('modal.feed.xpathType')
      }}</label>
      <BaseSelect
        :model-value="props.xpathType"
        :options="xpathTypeOptions"
        @update:model-value="emit('update:xpath-type', String($event))"
      />
    </div>

    <div class="mb-3 flex flex-wrap gap-1.5">
      <button
        v-if="props.xpathType === 'HTML+XPath'"
        type="button"
        class="overlay-button overlay-secondary"
        :disabled="props.proxyMode === 'custom' || !/^https?:\/\//i.test(props.url)"
        @click="showPicker = true"
      >
        <PhCursorClick :size="14" />{{ t('modal.feed.picker.title') }}
      </button>
      <button type="button" class="overlay-button overlay-ghost" @click="openDocumentation">
        <PhBookOpen :size="14" />
        {{ t('modal.feed.xpathDocumentation') }}
      </button>
      <p
        v-if="props.xpathType === 'HTML+XPath' && props.proxyMode === 'custom'"
        class="w-full text-xs text-text-secondary"
        role="status"
      >
        {{ t('modal.feed.picker.customProxy') }}
      </p>
    </div>
    <div class="mb-3">
      <label class="block mb-1 sm:mb-1.5 font-semibold text-xs sm:text-sm text-text-secondary"
        >{{ t('modal.feed.xpathItem') }} <span class="text-[var(--overlay-danger)]">*</span></label
      >
      <input
        :value="props.xpathItem"
        type="text"
        :placeholder="xpathPlaceholders.xpathItem"
        :class="[
          'input-field w-full font-mono',
          props.mode === 'add' && props.isXpathItemInvalid ? 'border-red-500' : '',
        ]"
        @input="emit('update:xpath-item', ($event.target as HTMLInputElement).value)"
      />
      <div class="text-xs text-text-secondary mt-1">{{ t('modal.feed.xpathItemHelp') }}</div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
      <div>
        <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
          t('modal.feed.xpathItemTitle')
        }}</label>
        <input
          :value="props.xpathItemTitle"
          type="text"
          :placeholder="xpathPlaceholders.xpathItemTitle"
          class="input-field w-full font-mono"
          @input="emit('update:xpath-item-title', ($event.target as HTMLInputElement).value)"
        />
      </div>
      <div>
        <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
          t('modal.feed.xpathItemUri')
        }}</label>
        <input
          :value="props.xpathItemUri"
          type="text"
          :placeholder="xpathPlaceholders.xpathItemUri"
          class="input-field w-full font-mono"
          @input="emit('update:xpath-item-uri', ($event.target as HTMLInputElement).value)"
        />
      </div>
    </div>

    <div class="mb-3">
      <div>
        <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
          t('modal.feed.xpathItemContent')
        }}</label>
        <input
          :value="props.xpathItemContent"
          type="text"
          :placeholder="xpathPlaceholders.xpathItemContent"
          class="input-field w-full font-mono"
          @input="emit('update:xpath-item-content', ($event.target as HTMLInputElement).value)"
        />
      </div>
    </div>

    <details class="pt-2">
      <summary class="mb-2 cursor-pointer text-sm font-medium text-accent">
        {{ t('modal.feed.xpathExtraFields') }}
      </summary>
      <div class="mb-3">
        <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
          t('modal.feed.xpathItemAuthor')
        }}</label>
        <input
          :value="props.xpathItemAuthor"
          type="text"
          :placeholder="xpathPlaceholders.xpathItemAuthor"
          class="input-field w-full font-mono"
          @input="emit('update:xpath-item-author', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
        <div>
          <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
            t('modal.feed.xpathItemTimestamp')
          }}</label>
          <input
            :value="props.xpathItemTimestamp"
            type="text"
            :placeholder="xpathPlaceholders.xpathItemTimestamp"
            class="input-field w-full font-mono"
            @input="emit('update:xpath-item-timestamp', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div>
          <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
            t('modal.feed.xpathItemTimeFormat')
          }}</label>
          <input
            :value="props.xpathItemTimeFormat"
            type="text"
            :placeholder="xpathPlaceholders.xpathItemTimeFormat"
            class="input-field w-full font-mono"
            @input="
              emit('update:xpath-item-time-format', ($event.target as HTMLInputElement).value)
            "
          />
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-3">
        <div>
          <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
            t('modal.feed.xpathItemThumbnail')
          }}</label>
          <input
            :value="props.xpathItemThumbnail"
            type="text"
            :placeholder="xpathPlaceholders.xpathItemThumbnail"
            class="input-field w-full font-mono"
            @input="emit('update:xpath-item-thumbnail', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div>
          <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
            t('modal.feed.xpathItemCategories')
          }}</label>
          <input
            :value="props.xpathItemCategories"
            type="text"
            :placeholder="xpathPlaceholders.xpathItemCategories"
            class="input-field w-full font-mono"
            @input="emit('update:xpath-item-categories', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>

      <div class="mb-3">
        <label class="block mb-1 font-semibold text-xs text-text-secondary">{{
          t('modal.feed.xpathItemUid')
        }}</label>
        <input
          :value="props.xpathItemUid"
          type="text"
          :placeholder="xpathPlaceholders.xpathItemUid"
          class="input-field w-full font-mono"
          @input="emit('update:xpath-item-uid', ($event.target as HTMLInputElement).value)"
        />
      </div>
    </details>
    <XPathPicker
      v-if="showPicker && props.proxyMode !== 'custom'"
      :url="props.url"
      :proxy-enabled="props.proxyMode === 'global'"
      @close="showPicker = false"
      @apply="applySelection"
    />
  </div>
</template>
