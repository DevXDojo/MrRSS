<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, useId, ref, watch } from 'vue';
import { useModalClose } from '@/composables/ui/useModalClose';
import { useI18n } from 'vue-i18n';
import { PhArrowLineUp, PhCaretDown, PhListBullets } from '@phosphor-icons/vue';
import {
  buildTocItems,
  calcTocProgress,
  type HeadingSnapshot,
  type TocItem,
} from '@/composables/article/floatingToc';

const props = defineProps<{
  autoDock: boolean;
  articleId: number;
  scrollContainer: HTMLElement | null;
  showTranslations: boolean;
  translationOnly: boolean;
}>();

const { t } = useI18n();
const outlineId = useId();
const items = ref<TocItem[]>([]);
const open = ref(false);
useModalClose(() => { open.value = false; }, undefined, () => open.value && window.innerWidth < 768);
const activeIndex = ref(-1);
const articleProgress = ref(0);
const sectionProgress = ref(0);
const outline = ref<HTMLElement | null>(null);
const toggle = ref<HTMLButtonElement | null>(null);
const list = ref<HTMLUListElement | null>(null);

let boundContainer: HTMLElement | null = null;
let observedProse: HTMLElement | null = null;
let mutationObserver: MutationObserver | undefined;
let resizeObserver: ResizeObserver | undefined;
let rebuildFrame = 0;
let scrollFrame = 0;
let targets: HTMLElement[] = [];

function followActiveSection() {
  const viewport = list.value;
  const item = viewport?.children.item(activeIndex.value);
  if (!viewport?.clientHeight || !(item instanceof HTMLElement)) return;
  const viewportBox = viewport.getBoundingClientRect();
  const itemBox = item.getBoundingClientRect();
  if (itemBox.top < viewportBox.top) {
    viewport.scrollTop += itemBox.top - viewportBox.top;
  } else if (itemBox.bottom > viewportBox.bottom) {
    viewport.scrollTop += itemBox.bottom - viewportBox.bottom;
  }
}

function syncProgress() {
  const container = boundContainer;
  if (!container) return;
  const previous = activeIndex.value;
  const progress = calcTocProgress(
    container.scrollTop,
    container.scrollHeight,
    container.clientHeight,
    items.value
  );
  activeIndex.value = progress.activeIndex;
  articleProgress.value = progress.articleProgress;
  sectionProgress.value = progress.sectionProgress;
  if (previous !== progress.activeIndex) void nextTick(followActiveSection);
}

function rebuildOutline() {
  const container = boundContainer;
  if (!container) return;
  const prose = container.querySelector<HTMLElement>('.prose-content');
  if (prose !== observedProse) {
    if (observedProse) resizeObserver?.unobserve(observedProse);
    observedProse = prose;
    if (prose) resizeObserver?.observe(prose);
  }
  const headings = Array.from(prose?.querySelectorAll<HTMLElement>('h1, h2, h3, h4, h5, h6') ?? []);
  const top = container.getBoundingClientRect().top;
  const snapshots: HeadingSnapshot[] = [];
  targets = [];

  for (const [index, heading] of headings.entries()) {
    const translationNode = heading.nextElementSibling;
    const translation =
      props.showTranslations &&
      translationNode instanceof HTMLElement &&
      translationNode.classList.contains('translation-text') &&
      !translationNode.matches('.translation-inline, .translation-blockquote')
        ? translationNode
        : null;
    const target = props.translationOnly && translation && !heading.getClientRects().length
      ? translation
      : heading;
    if (!target.getClientRects().length) continue;

    targets[index] = target;
    snapshots.push({
      level: Number(heading.tagName.slice(1)),
      offsetTop: target.getBoundingClientRect().top - top + container.scrollTop,
      rawText: heading.textContent ?? '',
      translatedText: translation?.textContent ?? '',
      domIndex: index,
    });
  }

  items.value = buildTocItems(snapshots, props.articleId);
  syncProgress();
}

function queueRebuild() {
  if (rebuildFrame) return;
  rebuildFrame = window.requestAnimationFrame(() => {
    rebuildFrame = 0;
    rebuildOutline();
  });
}

function queueProgress() {
  if (scrollFrame) return;
  scrollFrame = window.requestAnimationFrame(() => {
    scrollFrame = 0;
    syncProgress();
  });
}

function bindContainer(container: HTMLElement | null) {
  mutationObserver?.disconnect();
  resizeObserver?.disconnect();
  boundContainer?.removeEventListener('scroll', queueProgress);
  observedProse = null;

  boundContainer = container;
  if (!container) {
    targets = [];
    items.value = [];
    activeIndex.value = -1;
    return;
  }

  mutationObserver?.observe(container, { childList: true, subtree: true, characterData: true });
  resizeObserver?.observe(container);
  container.addEventListener('scroll', queueProgress, { passive: true });
  queueRebuild();
}

function dismissOutline(event: KeyboardEvent) {
  if (!open.value) return;
  event.preventDefault();
  event.stopPropagation();
  open.value = false;
  toggle.value?.focus();
}

function closeOnOutsidePress(event: PointerEvent) {
  if (open.value && event.target instanceof Node && !outline.value?.contains(event.target)) {
    open.value = false;
  }
}

function goToHeading(index: number) {
  const container = boundContainer;
  const item = items.value[index];
  const heading = item && targets[item.domIndex];
  if (!container || !heading?.isConnected) return;

  const temporaryTabIndex = !heading.hasAttribute('tabindex');
  if (temporaryTabIndex) heading.setAttribute('tabindex', '-1');
  heading.focus({ preventScroll: true });
  if (temporaryTabIndex) {
    if (document.activeElement === heading) {
      heading.addEventListener('blur', () => heading.removeAttribute('tabindex'), { once: true });
    } else {
      heading.removeAttribute('tabindex');
    }
  }

  const top = container.scrollTop + heading.getBoundingClientRect().top -
    container.getBoundingClientRect().top - 12;
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  container.scrollTo({ top: Math.max(0, top), behavior: reduceMotion ? 'instant' : 'smooth' });
  open.value = false;
}

function goToTop() {
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  boundContainer?.scrollTo({ top: 0, behavior: reduceMotion ? 'instant' : 'smooth' });
}

onMounted(() => {
  mutationObserver = new MutationObserver(queueRebuild);
  if ('ResizeObserver' in window) resizeObserver = new ResizeObserver(queueRebuild);
  window.addEventListener('resize', queueRebuild);
  document.addEventListener('pointerdown', closeOnOutsidePress);
  bindContainer(props.scrollContainer);
});

watch(() => props.scrollContainer, bindContainer, { flush: 'post' });
watch(() => props.articleId, () => {
  open.value = false;
  targets = [];
  items.value = [];
  activeIndex.value = -1;
  queueRebuild();
}, { flush: 'post' });
watch([() => props.showTranslations, () => props.translationOnly], queueRebuild, { flush: 'post' });
watch(open, (expanded) => {
  if (expanded) void nextTick(followActiveSection);
});

onBeforeUnmount(() => {
  bindContainer(null);
  window.removeEventListener('resize', queueRebuild);
  document.removeEventListener('pointerdown', closeOnOutsidePress);
  window.cancelAnimationFrame(rebuildFrame);
  window.cancelAnimationFrame(scrollFrame);
});
</script>

<template>
  <aside
    v-if="items.length"
    ref="outline"
    class="article-outline"
    :class="{ 'auto-dock': autoDock, 'is-open': open }"
    @keydown.enter.stop
    @keydown.space.stop
    @keydown.esc="dismissOutline"
  >
    <button
      ref="toggle"
      type="button"
      class="outline-toggle"
      :aria-expanded="open"
      :aria-controls="outlineId"
      @click="open = !open"
    >
      <PhListBullets class="text-[var(--ui-ink)]" :size="16" aria-hidden="true" />
      <span class="shrink-0 font-medium">{{ t('article.content.outline') }}</span>
      <span v-if="items[activeIndex]" class="min-w-0 truncate text-text-secondary">{{ items[activeIndex].text }}</span>
      <span class="ms-auto shrink-0 tabular-nums text-text-secondary">{{ articleProgress }}%</span>
      <PhCaretDown :size="13" class="shrink-0" aria-hidden="true" />
    </button>

    <nav :id="outlineId" class="outline-panel" :aria-label="t('article.content.outline')">
      <div class="outline-panel-heading">
        <span class="font-semibold">{{ t('article.content.outline') }}</span>
        <span class="tabular-nums text-text-secondary">{{ articleProgress }}%</span>
      </div>
      <ul ref="list" class="outline-list">
        <li v-for="(item, index) in items" :key="item.id">
          <button
            type="button"
            class="outline-entry"
            :aria-current="index === activeIndex ? 'location' : undefined"
            :style="{ '--indent': Math.min(item.depth, 4) }"
            @click="goToHeading(index)"
          >
            {{ item.text }}
            <span
              v-if="index === activeIndex"
              class="outline-section-progress"
              :style="{ width: sectionProgress + '%' }"
              aria-hidden="true"
            ></span>
          </button>
        </li>
      </ul>
      <button type="button" class="outline-top" @click="goToTop">
        <PhArrowLineUp :size="14" aria-hidden="true" /> {{ t('article.action.backToTop') }}
      </button>
    </nav>
  </aside>
</template>

<style scoped>
.article-outline {
  grid-area: 1 / 1;
  min-width: 0;
  position: relative;
  z-index: 22;
}

.outline-toggle {
  display: flex;
  width: 100%;
  min-height: 2.375rem;
  align-items: center;
  padding: 0.375rem 0.875rem;
  gap: 0.5rem;
  border-bottom: 1px solid var(--border-color);
  background: var(--bg-secondary);
  font-size: 0.8125rem;
  text-align: start;
  cursor: pointer;
  outline-offset: -2px;
}

.outline-toggle:hover,
.outline-entry:hover,
.outline-top:hover {
  background: var(--overlay-hover);
}

.outline-panel {
  display: none;
  flex-direction: column;
  position: absolute;
  inset-inline: 0;
  inset-block-start: 100%;
  max-height: min(55dvh, 23rem);
  background: var(--overlay-paper);
  border-bottom: 1px solid var(--overlay-line);
  border-radius: 0 0 var(--overlay-radius) var(--overlay-radius);
  overflow: hidden;
  box-shadow: var(--overlay-shadow);
}

.is-open .outline-panel {
  display: flex;
}

.outline-panel-heading {
  display: none;
  align-items: center;
  justify-content: space-between;
  padding: 0.75rem;
  font-size: 0.8125rem;
  border-bottom: 1px solid var(--border-color);
}

.outline-list {
  min-height: 0;
  overflow: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  padding: 0.375rem;
}

.outline-entry {
  position: relative;
  width: 100%;
  padding: 0.375rem 0.75rem 0.375rem calc(0.875rem + var(--indent) * 0.75rem);
  min-height: 2rem;
  color: var(--text-secondary);
  overflow-wrap: anywhere;
  text-align: start;
  font-size: 0.8125rem;
  line-height: 1.4;
  cursor: pointer;
  outline-offset: -2px;
}

.outline-entry[aria-current] {
  color: var(--ui-accent-text);
  font-weight: 600;
}

.outline-section-progress {
  position: absolute;
  height: 1px;
  inset-inline-start: 0;
  bottom: 0;
  background: linear-gradient(90deg, var(--accent-companion), var(--accent-color));
}

.outline-top {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  min-height: 2rem;
  border-top: 1px solid var(--border-color);
  color: var(--text-secondary);
  font-size: 0.75rem;
  cursor: pointer;
}

@media (pointer: coarse) {
  :is(.outline-toggle, .outline-entry, .outline-top) {
    min-height: 2.75rem;
  }
}

@container reader (min-width: 46rem) {
  .article-outline.auto-dock {
    grid-area: 1 / 2;
    width: clamp(10rem, 23cqi, 14rem);
    min-height: 0;
    border-inline-start: 1px solid var(--border-color);
  }

  .auto-dock .outline-toggle {
    display: none;
  }

  .auto-dock .outline-panel {
    display: flex;
    position: static;
    height: 100%;
    max-height: none;
    box-shadow: none;
    background: var(--ui-canvas);
    border-radius: 0;
    border-bottom: 0;
  }

  .auto-dock .outline-panel-heading {
    display: flex;
  }

  .auto-dock .outline-list {
    flex: 1;
  }
}
</style>
