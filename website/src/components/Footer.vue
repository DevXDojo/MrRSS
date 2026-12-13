<script setup lang="ts">
import { PhArrowUpRight } from '@phosphor-icons/vue';
import { repo, docs, changelog, t, reducedMotion, paused } from '../site';
function bend(event: PointerEvent) {
  if (reducedMotion.value || paused.value || event.pointerType === 'touch') return;
  const link = event.currentTarget as HTMLElement;
  const box = link.getBoundingClientRect();
  const x = (event.clientX - box.left) / box.width;
  for (const [i, letter] of Array.from(link.querySelectorAll('span')).entries()) {
    const weight = Math.max(0, 1 - Math.abs(x - (i + 0.5) * 0.155) * 4.5);
    letter.style.setProperty('--lift', String(weight));
  }
}
function reset(event: PointerEvent) {
  (event.currentTarget as HTMLElement)
    .querySelectorAll('span')
    .forEach((letter) => letter.style.removeProperty('--lift'));
}
</script>

<template>
  <footer>
    <div class="wrap">
      <a
        class="masthead"
        href="#overview"
        :aria-label="t('MrRSS · 返回顶部', 'MrRSS · Back to top')"
        @pointermove="bend"
        @pointerleave="reset"
      >
        <span v-for="(letter, i) in 'MrRSS'" :key="i" aria-hidden="true"
          ><b :style="{ '--n': i }">{{ letter }}</b></span
        >
        <div><PhArrowUpRight weight="bold" /></div>
      </a>
      <div class="foot">
        <span
          >© {{ new Date().getFullYear() }} MrRSS ·
          <a :href="repo + '/blob/main/LICENSE'">GPL-3.0</a></span
        >
        <nav :aria-label="t('相关链接', 'Resources')">
          <a :href="docs()">{{ t('文档', 'Docs') }}</a>
          <a :href="changelog()">{{ t('更新日志', 'Changelog') }}</a>
          <a :href="repo + '/blob/main/' + t('docs/SKILLS.zh.md', 'docs/SKILLS.md')"
            >Agent Skills</a
          >
          <a :href="repo + '/discussions'">{{ t('讨论区', 'Discussions') }}</a>
          <a :href="repo + '/issues'">{{ t('问题反馈', 'Issues') }}</a>
          <a :href="repo + '/blob/main/SECURITY.md'">{{ t('安全策略', 'Security') }}</a>
          <a :href="repo">GitHub</a>
        </nav>
      </div>
    </div>
  </footer>
</template>
<style scoped>
footer {
  background: var(--brand);
  color: #030b14;
  padding-block: clamp(30px, 6vw, 96px) clamp(30px, 3vw, 50px);
  position: relative;
  overflow: clip;
}
:focus-visible {
  outline-color: white;
}
.masthead {
  display: flex;
  align-items: center;
  font-size: min(21vw, 336px);
  font-weight: 800;
  letter-spacing: -0.058em;
  line-height: 0.96;
  user-select: none;
}
.masthead span {
  --lift: 0;
  display: block;
  transform-origin: bottom;
  transform: translateY(calc(-0.075em * var(--lift))) scaleY(calc(1 + var(--lift) * 0.085));
  transition: transform 0.32s var(--ease);
}
.masthead b {
  display: block;
  font-weight: inherit;
}
.masthead div {
  margin-left: auto;
  display: grid;
  place-items: center;
  width: 0.8em;
  height: 0.8em;
  border: 2px solid currentColor;
  border-radius: 50%;
  transition:
    background 0.35s,
    color 0.35s,
    border 0.35s;
}
.masthead svg {
  font-size: 0.54em;
  transition: transform 0.48s var(--ease);
}
.masthead:hover div {
  background: var(--ink);
  border-color: var(--ink);
  color: var(--accent);
}
.masthead:hover svg {
  transform: rotate(-45deg);
}
@supports (animation-timeline: view()) {
  .masthead b {
    animation: letter-in linear both;
    animation-timeline: view();
    animation-range: entry calc(var(--n) * 8%) entry calc(64% + var(--n) * 8%);
  }
  @keyframes letter-in {
    from {
      transform: translateY(0.65em) rotate(12deg);
      opacity: 0;
    }
    to {
      transform: none;
      opacity: 1;
    }
  }
}
.foot,
nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.foot {
  padding-top: 30px;
  margin-top: clamp(24px, 4vw, 68px);
  border-top: 1px solid #0005;
  font-weight: 700;
  font-size: 14px;
}
nav {
  gap: 24px;
  flex-wrap: wrap;
  justify-content: start;
}
.foot a:hover {
  text-decoration: underline;
  text-underline-offset: 6px;
}
@media (max-width: 1000px) {
  .foot {
    flex-direction: column-reverse;
    align-items: start;
    gap: 30px;
  }
  nav {
    gap: 18px;
  }
}
@media (max-width: 740px) {
  .masthead div {
    border-width: 1px;
  }
  .foot {
    font-size: 13px;
    gap: 24px;
    padding-top: 22px;
  }
}
</style>
