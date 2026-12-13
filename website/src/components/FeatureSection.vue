<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { PhArrowDown } from '@phosphor-icons/vue';
import { features, aiExample, chapterIds } from '../features';
import { t, selectedFeature, reducedMotion, paused } from '../site';
import { featurePosition } from '../scrollScenes';

import obsidian from '../../../frontend/public/assets/plugin_icons/obsidian.svg';
import notion from '../../../frontend/public/assets/plugin_icons/notion.svg';
import fresh from '../../../frontend/public/assets/plugin_icons/freshrss.svg';
import zotero from '../../../frontend/public/assets/plugin_icons/zotero.png';
import mini from '../../../frontend/public/assets/plugin_icons/miniflux-dark.svg';
import siyuan from '../../../frontend/public/assets/plugin_icons/siyuan.svg';
const pluginIcons = [obsidian, notion, fresh, zotero, mini, siyuan];
const section = ref<HTMLElement>();
const position = ref(0);
const still = computed(() => paused.value || reducedMotion.value);
const active = computed(() => (still.value ? selectedFeature.value : Math.round(position.value)));
const detail = ref(-1);
watch(active, () => (detail.value = -1));
const feature = computed(() => features.value[active.value]);
const example = computed(() => aiExample(active.value, detail.value));

function track() {
  position.value = featurePosition(section.value!);
  if (!still.value) selectedFeature.value = active.value;
}
function select(i: number) {
  if (still.value) {
    selectedFeature.value = i;
    return;
  }
  const el = section.value!;
  const { top, height } = el.getBoundingClientRect();
  const travel = height - el.firstElementChild!.clientHeight;
  window.scrollTo({
    top: window.scrollY + top + (travel * i) / (features.value.length - 1),
    behavior: 'smooth',
  });
}
function followHash() {
  if (still.value) selectedFeature.value = Math.max(0, chapterIds.indexOf(location.hash.slice(1)));
}
onMounted(() => {
  followHash();
  track();
  window.addEventListener('hashchange', followHash);
  window.addEventListener('scroll', track, { passive: true });
  window.addEventListener('resize', track);
});
onUnmounted(() => {
  window.removeEventListener('hashchange', followHash);
  window.removeEventListener('scroll', track);
  window.removeEventListener('resize', track);
});
</script>

<template>
  <section id="features" ref="section" :class="{ still }" :aria-label="t('功能特性', 'Features')">
    <div class="theater">
      <div class="wrap">
        <div class="show">
          <div class="copy">
            <div class="eyebrow">{{ feature.section }}</div>
            <div
              v-for="(item, i) in features"
              :key="chapterIds[i]"
              v-show="i === active"
              class="caption"
            >
              <h2>{{ item.name }}</h2>
              <p class="body-copy" :key="i === active ? detail : -1" aria-live="polite">
                {{ i === active ? (item.notes[detail]?.[1] ?? item.info) : item.info }}
              </p>
            </div>
            <div v-if="example" class="example" :key="example[0] + example[1]">
              <span><component :is="feature.icon" weight="bold" />{{ example[0] }}</span>
              <div>{{ example[1] }}</div>
            </div>
            <a v-else class="next" href="#download"
              >{{ t('获取 MrRSS', 'Get MrRSS') }}<PhArrowDown weight="bold"
            /></a>
          </div>
          <div class="model" data-signal="feature">
            <div class="dial"></div>
            <div class="orbit"></div>
            <div
              :key="active"
              class="pins"
              :class="{ many: feature.notes.length > 4, brands: active === 3 }"
            >
              <button
                v-for="([label], i) in feature.notes"
                :key="i"
                :aria-label="label"
                :aria-pressed="i === detail"
                @click="detail = detail === i ? -1 : i"
              >
                <img v-if="active === 3" :src="pluginIcons[i]" alt="" />{{ label }}
              </button>
            </div>
          </div>
        </div>
        <div class="chapters" role="group" :aria-label="t('切换功能', 'Choose a feature')">
          <button
            v-for="(item, i) in features"
            :key="i"
            @click="select(i)"
            :aria-pressed="i === active"
            :aria-label="item.name"
          >
            <div class="meter">
              <i
                :style="{
                  transform:
                    'scaleX(' +
                    Math.min(1, Math.max(0, (still ? active : position) - i + 0.65)) +
                    ')',
                }"
              ></i>
            </div>
            <span class="number">0{{ i + 1 }}</span
            ><component :is="item.icon" weight="bold" />
            <span class="full">{{ item.name }}</span><span class="short">{{ item.short }}</span>
          </button>
        </div>
      </div>
    </div>
    <span
      v-for="(id, i) in chapterIds.slice(1)"
      :key="id"
      :id="id"
      :style="{ '--position': i + 1 }"
      class="destination"
    ></span>
  </section>
</template>

<style scoped>
#features {
  --step: 72svh;
  position: relative;
  scroll-margin-top: calc(-1 * var(--nav));
}
#features:not(.still)::after {
  content: '';
  display: block;
  height: calc(var(--step) * 4);
}
.theater {
  position: sticky;
  top: 0;
  min-height: 100svh;
  overflow: clip;
}
.wrap {
  display: grid;
  grid-template-rows: 1fr auto;
  min-height: 100svh;
  padding-top: var(--nav);
  padding-bottom: clamp(22px, 5svh, 72px);
}
.show {
  display: grid;
  grid-template-columns: 43% 52%;
  gap: 5%;
  align-items: center;
}
.copy {
  position: relative;
  z-index: 1;
}
.caption {
  animation: rise 0.52s var(--ease);
}
h2 {
  font-size: clamp(42px, 5.25vw, 85px);
  line-height: 1.14;
  margin-block: 28px 21px;
}
:lang(en) h2 {
  font-size: clamp(40px, 5.1vw, 82px);
}
p {
  max-width: 26em;
  color: #c1c9d4;
  text-wrap: pretty;
}
.example {
  margin-top: clamp(22px, 4svh, 40px);
  padding: 5px 0 5px 18px;
  font-size: clamp(15px, 1.16vw, 19px);
  line-height: 1.6;
  border-left: 2px solid var(--brand);
  animation: rise 0.4s var(--ease) backwards;
}
.example span {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--accent);
  font-size: 0.92em;
  font-weight: 600;
}
.example span svg {
  font-size: 1.15em;
}
.example div {
  text-wrap: balance;
  margin-top: 6px;
  mask-image: linear-gradient(90deg, black 42%, transparent 50%);
  mask-size: 250% 100%;
  animation: write 0.85s 0.12s var(--ease) backwards;
}
@keyframes write {
  from {
    mask-position: 100% 0;
  }
  to {
    mask-position: 0 0;
  }
}
.next {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  color: var(--accent);
  font-size: 15px;
  font-weight: 700;
  margin-top: 36px;
}
.next svg {
  transition: transform 0.35s var(--ease);
}
.next:hover svg {
  transform: translateY(5px);
}
.model {
  position: relative;
  width: min(100%, 67svh);
  aspect-ratio: 1;
  justify-self: center;
  display: grid;
  place-items: center;
  cursor: grab;
  touch-action: pan-y;
  user-select: none;
  isolation: isolate;
}
.dial,
.orbit {
  position: absolute;
  border-radius: 50%;
  pointer-events: none;
}
.dial {
  width: 93%;
  height: 93%;
  background: repeating-conic-gradient(#70bfff44 0 0.25deg, transparent 0.25deg 3deg);
  mask-image: radial-gradient(circle closest-side, transparent 97%, #000 97.4%);
  animation: rotate 80s linear infinite;
}
.orbit {
  width: 88%;
  height: 88%;
  border: 1px solid #4daafc26;
  animation: rotate 32s linear infinite reverse;
}
.orbit::after,
.orbit::before {
  content: '';
  position: absolute;
  top: 50%;
  width: 7px;
  height: 7px;
  background: var(--accent);
  border-radius: 100%;
  box-shadow: 0 0 14px #309bff;
}
.orbit::before {
  left: -4px;
}
.orbit::after {
  right: -4px;
}
@keyframes rotate {
  to {
    transform: rotate(360deg);
  }
}
.pins button {
  position: absolute;
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: 9px;
  background: #0c121bf2;
  border: 1px solid #d3eaff38;
  font-size: 14px;
  font-weight: 600;
  color: #e1e9fa;
  border-radius: 9px;
  padding: 11px 15px;
  backdrop-filter: blur(10px);
  animation: rise 0.45s var(--ease) backwards;
  transition:
    background 0.25s,
    transform 0.3s var(--ease),
    border-color 0.25s;
}
.pins button::before {
  content: '+';
  font: 18px/1 var(--mono);
  color: var(--accent);
}
.pins.brands button::before {
  display: none;
}
.pins img {
  width: 20px;
  height: 20px;
  object-fit: contain;
}
.pins button:hover,
.pins button[aria-pressed='true'] {
  transform: scale(1.06);
  border-color: var(--accent);
  background: #09274b;
  color: white;
}
.pins button[aria-pressed='true']::before {
  content: '−';
}
.pins button:first-child {
  left: 4%;
  top: 11%;
}
.pins button:nth-child(2) {
  right: -1%;
  top: 62%;
  animation-delay: 0.09s;
}
.pins button:nth-child(3) {
  left: 2%;
  bottom: 14%;
  animation-delay: 0.16s;
}
.pins.many button:nth-child(2) {
  top: 12%;
  right: 2%;
}
.pins.many button:nth-child(3) {
  top: 46%;
  bottom: auto;
  left: -3%;
}
.pins.many button:nth-child(4) {
  top: 46%;
  right: -3%;
  animation-delay: 0.1s;
}
.pins:not(.many) button:nth-child(4) {
  right: 4%;
  top: 8%;
  animation-delay: 0.12s;
}
.pins button:nth-child(5) {
  bottom: 10%;
  left: 6%;
  animation-delay: 0.14s;
}
.pins button:nth-child(6) {
  bottom: 9%;
  right: 8%;
  animation-delay: 0.18s;
}
.destination {
  top: calc(var(--step) * var(--position));
  position: absolute;
  left: 0;
  scroll-margin-top: calc(-1 * var(--nav));
}
.still .destination {
  top: 0;
}
.caption p {
  animation: rise 0.38s var(--ease);
}
.model:active {
  cursor: grabbing;
}
.chapters {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 16px;
}
button {
  display: flex;
  align-items: center;
  gap: 12px;
  position: relative;
  text-align: left;
  padding: 24px 0 8px;
  color: var(--quiet);
  font-size: clamp(14px, 1.2vw, 20px);
  font-weight: 700;
  transition: color 0.3s;
}
button svg {
  font-size: 1.35em;
}
button[aria-pressed='true'],
button:hover {
  color: white;
}
button[aria-pressed='true'] svg,
button[aria-pressed='true'] .number {
  color: var(--accent);
}
.number {
  margin-left: auto;
  order: 1;
  font: 12px var(--mono);
  padding-right: 4px;
}
.meter {
  position: absolute;
  inset: 0 0 auto;
  height: 2px;
  background: #ffffff28;
}
.meter i {
  display: block;
  transform-origin: left;
  height: 100%;
  background: var(--accent);
}
.short {
  display: none;
}
@media (max-width: 1120px) {
  .number {
    display: none;
  }
}
@media (max-width: 1000px) {
  .full {
    display: none;
  }
  .short {
    display: inline;
  }
  .pins button {
    font-size: 12px;
    padding: 8px;
    gap: 5px;
  }
  .pins img {
    width: 17px;
    height: 17px;
  }
}
@media (max-width: 740px) {
  .wrap {
    padding-bottom: 18px;
  }
  .show {
    display: flex;
    flex-direction: column-reverse;
    gap: 20px;
    justify-content: center;
  }
  .model {
    width: min(45svh, 100%);
    flex: none;
  }
  .copy,
  .chapters {
    background: var(--ink);
    box-shadow: 0 0 18px 12px var(--ink);
  }
  .pins button {
    min-height: 34px;
  }
  .copy {
    width: 100%;
    min-height: clamp(198px, 29svh, 265px);
  }
  h2,
  :lang(en) h2 {
    font-size: clamp(31px, 8.2vw, 49px);
    margin: 15px 0;
  }
  .example {
    margin-top: 14px;
    padding: 0 0 0 12px;
    line-height: 1.5;
    font-size: clamp(13px, 3.55vw, 16px);
  }
  .example div {
    margin-top: 3px;
  }
  .next {
    position: absolute;
    top: -4px;
    right: 0;
    font-size: 12px;
    margin: 0;
    gap: 6px;
  }
  .body-copy {
    max-width: 100%;
    line-height: 1.7;
    font-size: clamp(13px, 3.75vw, 16px);
  }
  button {
    flex-direction: column;
    font-size: 12px;
    gap: 5px;
    padding-top: 14px;
  }
  button svg {
    font-size: 21px;
  }
  .chapters {
    gap: 8px;
    position: relative;
  }
}
@media (max-width: 740px) and (min-height: 661px) and (max-height: 780px) {
  .model {
    width: min(37svh, 100%);
  }
  .show {
    gap: 12px;
  }
  .body-copy {
    font-size: 13px;
    line-height: 1.55;
  }
  h2,
  :lang(en) h2 {
    font-size: 30px;
    margin: 10px 0;
  }
  .example {
    margin-top: 10px;
    font-size: 13px;
  }
  .copy {
    min-height: 212px;
  }
}
@media (max-height: 660px) {
  .copy {
    padding-bottom: 12px;
  }
  h2,
  :lang(en) h2 {
    font-size: 32px;
    margin: 12px 0;
  }
  p {
    font-size: 14px;
    line-height: 1.5;
  }
}

@media (max-height: 660px) and (max-width: 740px) {
  .example {
    display: none;
  }
  .copy {
    min-height: 145px;
  }
  .show {
    gap: 10px;
  }
  .pins button {
    font-size: 11px;
    padding: 4px 6px;
  }
  .model {
    width: min(100%, 40svh);
  }
  .pins.many button:nth-child(3) {
    left: -9%;
  }
  .pins.many button:nth-child(4) {
    right: -9%;
  }
}
@media (max-height: 500px) and (min-width: 560px) {
  .wrap {
    padding-bottom: 8px;
  }
  .show {
    display: grid;
    grid-template-columns: 48% 48%;
    gap: 4%;
  }
  .copy {
    min-height: 0;
    background: none;
    box-shadow: none;
  }
  .body-copy {
    font-size: 13px;
    line-height: 1.5;
  }
  .example,
  .next {
    display: none;
  }
  h2,
  :lang(en) h2 {
    font-size: 26px;
    margin: 10px 0;
  }
  .model {
    width: min(82%, 57svh);
  }
  .pins button {
    min-height: 28px;
    font-size: 11px;
    padding: 4px;
  }
  .chapters button {
    padding-block: 10px 5px;
    font-size: 11px;
    gap: 4px;
    flex-direction: row;
    justify-content: center;
  }
  .chapters button svg {
    font-size: 15px;
  }
}
</style>
