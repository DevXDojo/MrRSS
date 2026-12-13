<script setup lang="ts">
import { ref } from 'vue';
import {
  PhArrowLeft,
  PhArrowRight,
  PhArrowDown,
  PhPlay,
  PhPause,
  PhDownloadSimple,
} from '@phosphor-icons/vue';
import HeroHeadline from './HeroHeadline.vue';
import SignalSculpture from './SignalSculpture.vue';
import { t, reducedMotion, paused } from '../site';
import { heroModels } from '../scrollScenes';

const index = ref(0);
function change(delta: number) {
  index.value = (index.value + delta + heroModels.length) % heroModels.length;
}
</script>
<template>
  <section id="overview" :aria-label="t('产品概览', 'Overview')">
    <div class="wrap hero">
      <div class="content">
        <HeroHeadline />
        <p>
          {{
            t(
              '开源 RSS 阅读器，支持 AI 摘要、翻译与问答。',
              'An open-source RSS reader with AI summaries, translation and chat.'
            )
          }}
        </p>
        <div class="cta">
          <a href="#download" class="btn filled"
            ><PhDownloadSimple :size="21" weight="bold" />{{ t('免费下载', 'Free download') }}</a
          >
          <a href="#features" class="preview"
            >{{ t('探索功能', 'Features') }} <PhArrowDown weight="bold" :size="18"
          /></a>
        </div>
      </div>
      <div class="stage">
        <div class="art"><SignalSculpture :scene="index" @advance="change(1)" /></div>
      </div>
      <div class="switcher" @keydown.left.prevent="change(-1)" @keydown.right.prevent="change(1)">
        <span class="count"
          >0{{ index + 1 }}<i><b :style="{ transform: 'translateX(' + index * 100 + '%)' }"></b></i
          ><em>03</em></span
        >

        <button class="round" :aria-label="t('上一场景', 'Previous scene')" @click="change(-1)">
          <PhArrowLeft />
        </button>
        <button class="round" :aria-label="t('下一场景', 'Next scene')" @click="change(1)">
          <PhArrowRight />
        </button>
        <button
          v-if="!reducedMotion"
          class="pause"
          :aria-label="paused ? t('播放动效', 'Play animation') : t('暂停动效', 'Pause animation')"
          @click="paused = !paused"
        >
          <PhPlay v-if="paused" weight="fill" /><PhPause v-else weight="fill" />
        </button>
      </div>
    </div>
  </section>
</template>
<style scoped>
#overview {
  view-timeline: --hero block;
  overflow: clip;
  position: relative;
}
.hero {
  min-height: max(630px, 100svh);
  padding-top: var(--nav);
  display: grid;
  grid-template-columns: 48% 52%;
  align-items: center;
  position: relative;
}
.content {
  position: relative;
  z-index: 2;
  padding-block: clamp(14px, 4svh, 60px) clamp(28px, 6svh, 80px);
  pointer-events: none;
}
.content a {
  pointer-events: auto;
}
p {
  font-size: clamp(16px, 1.33vw, 22px);
  line-height: 1.55;
  letter-spacing: 0.01em;
  color: #bcc2cb;
  font-weight: 500;
  animation: rise 0.7s 0.43s var(--ease) backwards;
}
:lang(en) p {
  max-width: 26em;
}
.cta,
.preview,
.switcher,
.count,
.pause {
  display: flex;
  align-items: center;
}
.cta {
  margin-top: clamp(23px, 3.6svh, 42px);
  gap: 34px;
  animation: rise 0.7s 0.52s var(--ease) backwards;
}
.preview {
  gap: 12px;
  font-weight: 700;
  font-size: 16px;
  transition: color 0.3s;
}
.preview svg {
  transition: transform 0.35s var(--ease);
}
.preview:hover {
  color: var(--accent);
}
.preview:hover svg {
  transform: translateY(5px);
}
.stage {
  position: relative;
  height: 100%;
}
.art {
  position: absolute;
  inset: 44% auto auto 56%;
  transform: translate(-50%, -50%);
  height: min(62vw, 96svh, 1000px);
  aspect-ratio: 1;
}
.switcher {
  position: absolute;
  bottom: clamp(32px, 7.3svh, 85px);
  right: 0;
  gap: 14px;
  animation: rise 0.7s 0.53s var(--ease) backwards;
}
.count {
  gap: 13px;
  margin-right: 14px;
  font: 13px var(--mono);
  color: white;
}
.count i {
  height: 2px;
  width: 84px;
  background: #ffffff30;
}
.count b {
  display: block;
  width: 33.333%;
  height: 100%;
  background: var(--accent);
  transition: transform 0.6s var(--ease);
}
.count em {
  font-style: normal;
  color: var(--quiet);
}
.pause {
  color: #aaa;
  justify-content: center;
  font-size: 15px;
  height: 42px;
  width: 26px;
}
.pause:hover {
  color: white;
}
@media (max-width: 1000px) {
  .cta {
    gap: 21px;
  }
  .preview {
    font-size: 15px;
  }
  p {
    font-size: 15px;
  }
}
@media (min-width: 681px) and (max-width: 740px) {
  p {
    font-size: 14px;
  }
  .count i {
    width: 58px;
  }
}
@media (max-width: 680px) {
  .hero {
    min-height: max(100svh, 620px);
    grid-template-columns: 100%;
    grid-template-rows: auto 1fr auto;
  }
  .content {
    padding: clamp(20px, 3.4svh, 42px) 0 0;
  }
  .cta {
    margin-top: 19px;
    gap: 25px;
  }
  .preview {
    font-size: 14px;
    gap: 8px;
  }
  p {
    font-size: clamp(13px, 3.6vw, 16px);
  }
  .stage {
    min-height: min(79vw, 34svh);
  }
  .art {
    height: min(108vw, 43svh);
    inset: 51% auto auto 50%;
  }
  .switcher {
    position: relative;
    bottom: auto;
    padding-bottom: 18px;
    gap: 11px;
  }
  .count {
    margin-right: auto;
  }
}
@media (max-width: 370px) {
  .count i {
    width: 50px;
  }
  .btn {
    padding-inline: 12px;
    font-size: 13px;
  }
  .cta {
    gap: 15px;
  }
  .preview {
    font-size: 13px;
  }
}
.btn {
  position: relative;
  overflow: hidden;
}
.filled::before {
  content: '';
  position: absolute;
  inset: 0;
  translate: -120% 0;
  transform: skew(-24deg);
  background: linear-gradient(90deg, transparent, #fff8, transparent);
}
.filled:hover::before {
  transition: translate 0.68s var(--ease);
  translate: 120% 0;
}
</style>
