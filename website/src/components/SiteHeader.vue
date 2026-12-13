<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { PhArrowUpRight, PhList, PhX, PhTranslate, PhArrowDown } from '@phosphor-icons/vue';
import IconGithub from '../icons/IconGithub.vue';
import { t, repo, docs, selectedFeature, reducedMotion, paused } from '../site';
import { chapterIds } from '../features';

const menu = ref(false);
const toggle = ref<HTMLButtonElement>();
const active = ref('overview');
const pinned = ref(false);
const localeLink = computed(() => {
  const id = active.value === 'features' ? chapterIds[selectedFeature.value] : active.value;
  return t('/en/', '/') + (id === 'overview' ? '' : '#' + id);
});
const links = computed(() => [
  ['features', t('AI 阅读', 'AI reading')],
  ['integrations', t('扩展生态', 'Integrations')],
  ['sources', t('订阅方式', 'Sources')],
]);
const current = computed(() =>
  active.value === 'features'
    ? selectedFeature.value === 4
      ? 'sources'
      : selectedFeature.value === 3
        ? 'integrations'
        : 'features'
    : active.value
);
function select(id: string) {
  if (paused.value || reducedMotion.value)
    selectedFeature.value = id === 'sources' ? 4 : id === 'integrations' ? 3 : 0;
}
let sections: HTMLElement[] = [];
function track() {
  pinned.value = window.scrollY > 12;
  active.value =
    sections.findLast((section) => section.getBoundingClientRect().top <= innerHeight * 0.35)?.id ??
    'overview';
}
function escape() {
  if (menu.value) {
    menu.value = false;
    toggle.value?.focus();
  }
}
function closeOnExit(event: FocusEvent) {
  const { currentTarget, relatedTarget } = event;
  if (
    currentTarget instanceof HTMLElement &&
    relatedTarget instanceof Node &&
    !currentTarget.contains(relatedTarget)
  ) {
    menu.value = false;
  }
}
onMounted(() => {
  sections = Array.from(document.querySelectorAll('main > section'));
  track();
  window.addEventListener('scroll', track, { passive: true });
});
onUnmounted(() => window.removeEventListener('scroll', track));
</script>

<template>
  <header :class="{ pinned, open: menu }" @keydown.esc="escape" @focusout="closeOnExit">
    <div class="wrap top">
      <a class="brand" href="#overview" @click="menu = false"
        ><img src="/mrrss.png" alt="" />MrRSS</a
      >
      <nav id="navigation" :aria-label="t('主导航', 'Main navigation')" @click="menu = false">
        <a
          v-for="[id, label] in links"
          :key="id"
          :href="'#' + id"
          @click="select(id)"
          :aria-current="current === id ? 'location' : undefined"
          >{{ label }}</a
        >
        <a class="text-link" :href="docs()" target="_blank" rel="noopener"
          >{{ t('文档', 'Docs') }} <PhArrowUpRight weight="bold"
        /></a>
        <a class="mobile" :href="repo" target="_blank" rel="noopener">GitHub <PhArrowUpRight /></a>
      </nav>
      <div class="actions">
        <a
          class="lang"
          :href="localeLink"
          :hreflang="t('en', 'zh-CN')"
          :aria-label="t('Switch to English', '切换中文')"
        >
          <PhTranslate :size="20" />{{ t('EN', '中文') }}
        </a>
        <a class="github" :href="repo" target="_blank" rel="noopener" aria-label="GitHub"
          ><IconGithub
        /></a>
        <a href="#download" class="btn" @click="menu = false"
          >{{ t('下载', 'Download') }}<PhArrowDown weight="bold"
        /></a>
        <button
          class="mobile"
          ref="toggle"
          aria-controls="navigation"
          :aria-label="t('菜单', 'Menu')"
          :aria-expanded="menu"
          @click="menu = !menu"
        >
          <PhX v-if="menu" /><PhList v-else />
        </button>
      </div>
    </div>
    <div v-if="menu" class="scrim" @click="menu = false"></div>
  </header>
</template>

<style scoped>
header {
  position: fixed;
  inset: 0 0 auto;
  z-index: 10;
  transition:
    background 0.25s,
    border-color 0.25s;
  border-bottom: 1px solid transparent;
}
.pinned,
.open {
  background: #07090dee;
  border-color: var(--line);
  backdrop-filter: blur(20px);
}
.top,
nav,
.actions,
.lang {
  display: flex;
  align-items: center;
}
.top {
  height: var(--nav);
  justify-content: space-between;
}
nav {
  gap: clamp(24px, 3vw, 50px);
  font-weight: 600;
  font-size: 14px;
  color: #acacb0;
}
nav a {
  position: relative;
  transition: color 0.2s;
}
nav a[aria-current],
nav a:hover,
.lang:hover,
.github:hover {
  color: white;
}
nav a[aria-current]::before {
  content: '';
  position: absolute;
  left: -13px;
  top: calc(50% - 2.5px);
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--accent);
}
.actions {
  gap: 24px;
}
.lang {
  white-space: nowrap;
  font-size: 13px;
  font-weight: 700;
  gap: 6px;
  height: 40px;
}
.lang,
.github {
  color: #ccc;
}
.github :deep(svg) {
  width: 23px;
}
.btn {
  background: #f7f6f3;
  color: var(--ink);
  height: 39px;
  font-size: 14px;
  padding-inline: 20px;
  gap: 9px;
}
.btn:hover {
  background: var(--accent);
}
.mobile,
.scrim {
  display: none;
}
@media (max-width: 900px) {
  .actions {
    gap: 16px;
  }
  nav {
    gap: 20px;
    font-size: 13px;
  }
  .github {
    display: none;
  }
}
@media (max-width: 740px) {
  .mobile {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  button.mobile {
    font-size: 24px;
    height: 40px;
  }
  .btn {
    height: 34px;
    padding-inline: 14px;
    font-size: 13px;
  }
  .actions {
    gap: 14px;
  }
  nav {
    display: none;
    position: absolute;
    inset: 100% 0 auto;
    background: var(--ink);
    border-bottom: 1px solid var(--line);
    padding: 10px 9% 22px;
    align-items: stretch;
    flex-direction: column;
    gap: 0;
    font-size: 17px;
  }
  nav a {
    padding-block: 16px;
  }
  .open nav {
    display: flex;
    animation: rise 0.38s var(--ease);
  }
  .scrim {
    display: block;
    position: absolute;
    top: 100%;
    width: 100%;
    height: 100dvh;
    background: #0009;
    z-index: -1;
  }
}

@media (max-width: 420px) {
  .actions {
    gap: 11px;
  }
  .btn {
    padding-inline: 12px;
  }
  .lang svg,
  .btn svg {
    display: none;
  }
}
@media (max-width: 360px) {
  .actions {
    gap: 9px;
  }
  .brand {
    font-size: 19px;
    gap: 6px;
  }
  .brand img {
    width: 34px;
    height: 34px;
  }
  .btn {
    font-size: 12px;
    padding-inline: 9px;
  }
}
@supports (animation-timeline: scroll()) {
  header::after {
    content: '';
    position: absolute;
    bottom: -1px;
    left: 0;
    right: 0;
    height: 2px;
    background: var(--accent);
    transform-origin: left;
    animation: progress linear both;
    animation-timeline: scroll(root);
  }
  @keyframes progress {
    from {
      transform: scaleX(0);
    }
    to {
      transform: scaleX(1);
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  header::after {
    display: none;
  }
}
</style>
