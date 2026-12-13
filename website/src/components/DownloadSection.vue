<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue';
import { PhArrowUpRight, PhDownloadSimple, PhSpinnerGap } from '@phosphor-icons/vue';
import IconWindows from '../icons/IconWindows.vue';
import IconMacos from '../icons/IconMacos.vue';
import IconLinux from '../icons/IconLinux.vue';
import { repo, latest, project, t, selectedPlatform as system } from '../site';

const platforms = [
  { name: 'Windows', icon: IconWindows, os: 'windows', ext: '-installer.exe' },
  { name: 'macOS', icon: IconMacos, os: 'darwin', ext: '.dmg' },
  { name: 'Linux', icon: IconLinux, os: 'linux', ext: '.AppImage' },
];

const platform = computed(() => platforms[system.value]);
const arm = ref(false);
const busy = ref(false);
const failed = ref(false);
let controller: AbortController | undefined;

async function download() {
  if (busy.value) return;
  busy.value = true;
  failed.value = false;
  controller = new AbortController();
  const timeout = window.setTimeout(() => controller?.abort(), 8000);
  const { os, ext } = platform.value;
  const arch = os === 'darwin' ? 'universal' : arm.value ? 'arm64' : 'amd64';
  try {
    // Resolve only on request. Never follow a URL supplied in the JSON.
    const response = await fetch('https://api.github.com/repos/' + project + '/releases/latest', {
      signal: controller.signal,
      credentials: 'omit',
    });
    if (!response.ok) throw new Error('Release unavailable');
    const { tag_name: tag, assets } = await response.json();
    if (typeof tag !== 'string' || !/^v\d+\.\d+\.\d+$/.test(tag)) throw new Error('Invalid tag');
    const file = ['MrRSS', tag.slice(1), os, arch].join('-') + ext;
    if (!assets.some((a: { name: string }) => a.name === file)) throw new Error('Missing package');
    window.location.assign(repo + '/releases/download/' + tag + '/' + file);
  } catch {
    failed.value = true;
  } finally {
    window.clearTimeout(timeout);
    busy.value = false;
  }
}
onUnmounted(() => controller?.abort());
</script>

<template>
  <section id="download" class="chapter">
    <div class="wrap">
      <div class="copy reveal">
        <div>
          <div class="eyebrow">06 / Download</div>
          <h2>{{ t('下载 MrRSS', 'Get MrRSS') }}</h2>
          <div class="links">
            <a class="text-link" :href="latest" target="_blank" rel="noopener"
              >{{ t('便携版与其他安装包', 'Portable & other builds')
              }}<PhArrowUpRight weight="bold"
            /></a>
            <a
              class="text-link"
              :href="repo + '/tree/main/docs/SERVER_MODE'"
              target="_blank"
              rel="noopener"
              >{{ t('自托管指南', 'Self-hosting guide') }}<PhArrowUpRight weight="bold"
            /></a>
          </div>
        </div>
        <div class="picker">
          <div class="platforms" :style="{ '--system': system }">
            <button
              v-for="({ name, icon, os }, i) in platforms"
              :data-platform="os"
              :key="name"
              @click="
                system = i;
                failed = false;
              "
              :aria-pressed="i === system"
              :disabled="busy"
            >
              <component :is="icon" />{{ name }}
            </button>
          </div>
          <div class="controls">
            <div v-if="system !== 1" class="arch">
              <button
                :aria-pressed="!arm"
                @click="
                  arm = false;
                  failed = false;
                "
                :disabled="busy"
              >
                x64
              </button>
              <button
                :aria-pressed="arm"
                @click="
                  arm = true;
                  failed = false;
                "
                :disabled="busy"
              >
                ARM64
              </button>
            </div>
            <span v-else>Intel + Apple Silicon</span>
            <button class="btn filled" @click="download" :disabled="busy">
              <PhSpinnerGap v-if="busy" class="loading" />
              <PhDownloadSimple v-else weight="bold" />
              {{
                busy
                  ? t('正在获取', 'Checking…')
                  : t('下载', 'Download') + ' ' + platform.ext.replace('-installer', '')
              }}
            </button>
          </div>
          <p v-if="failed" role="alert">
            {{ t('未能获取安装包。', 'Package unavailable. ')
            }}<a :href="latest">{{ t('前往 GitHub 下载', 'Download on GitHub') }} ↗</a>
          </p>
        </div>
      </div>
      <div class="mark" data-signal="download" aria-hidden="true"></div>
    </div>
  </section>
</template>

<style scoped>
.chapter {
  padding-block: clamp(42px, 8svh, 108px);
  border-top: 0;
}
.wrap {
  display: grid;
  grid-template-columns: 45% 50%;
  gap: 5%;
  align-items: center;
}
.copy {
  min-width: 0;
}
.picker {
  margin-top: clamp(30px, 5svh, 64px);
}
.links {
  color: #bbb;
}
.mark {
  width: min(100%, 60svh);
  aspect-ratio: 1;
  justify-self: center;
  position: relative;
  cursor: grab;
  touch-action: pan-y;
}
.mark::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 50%;
  background: radial-gradient(ellipse, #007bff15, transparent 68%);
  border: 1px dashed #4daafc29;
}
h2 {
  font-size: clamp(46px, 5.8vw, 94px);
  letter-spacing: -0.06em;
}
.links {
  display: flex;
  gap: 22px;
  margin-top: 32px;
  font-weight: 700;
  font-size: 15px;
  flex-wrap: wrap;
}
a:hover {
  text-decoration: underline;
  text-underline-offset: 5px;
}
.platforms,
.controls,
.arch,
.platforms button {
  display: flex;
  align-items: center;
}
.platforms {
  gap: 6px;
  border-bottom: 1px solid var(--line);
}
.platforms button {
  flex: 1;
  gap: 10px;
  padding-block: 24px;
  justify-content: center;
  font-size: clamp(15px, 1.35vw, 22px);
  border-bottom: 3px solid transparent;
  margin-bottom: -1px;
  font-weight: 800;
  color: var(--muted);
  transition: 0.25s;
}
.platforms button[aria-pressed='true'] {
  color: var(--accent);
}
.platforms button:hover {
  color: white;
}
.platforms :deep(svg) {
  width: 1.2em;
  height: 1.2em;
}
.controls {
  padding-top: 26px;
  justify-content: space-between;
  font-weight: 700;
}
.arch {
  border-radius: 50px;
  border: 1px solid var(--line);
  padding: 4px;
  gap: 3px;
}
.arch button {
  border-radius: 50px;
  padding: 9px 15px;
  font: 600 14px var(--mono);
  transition: 0.25s;
}
.arch button:hover {
  background: #fff1;
}
.arch button[aria-pressed='true'] {
  color: #fff;
  background: #373638;
}
.btn {
  overflow: hidden;
  padding-inline: 25px;
  border-color: transparent;
}
.btn svg {
  font-size: 1.3em;
}
.loading {
  animation: spin 0.7s linear infinite;
}
@keyframes spin {
  to {
    transform: rotate(1turn);
  }
}
p {
  margin-top: 18px;
  font-weight: 600;
  font-size: 14px;
}
p a {
  text-decoration: underline;
}
:focus-visible {
  outline-color: white;
}
@media (max-width: 1000px) and (min-width: 741px) {
  .wrap {
    grid-template-columns: 51% 45%;
    gap: 4%;
  }
  .arch button {
    padding-inline: 10px;
  }
  .btn {
    padding-inline: 14px;
  }
}
@media (max-width: 740px) {
  .wrap {
    grid-template-columns: 100%;
    max-width: 650px;
    gap: 28px;
  }
  .mark {
    grid-row: 1;
    width: min(76vw, 39svh);
  }
  .links {
    margin-top: 22px;
  }
}
@media (max-width: 540px) {
  .links {
    font-size: 13px;
    gap: 12px;
  }
  .platforms button {
    font-size: 14px;
    gap: 7px;
  }
  .controls {
    flex-wrap: wrap;
    gap: 16px;
    font-size: 14px;
  }
  .btn {
    font-size: 14px;
    padding-inline: 15px;
    gap: 6px;
  }
  .arch button {
    font-size: 12px;
    padding: 8px 10px;
  }
}

.platforms {
  position: relative;
}
.platforms::after {
  content: '';
  position: absolute;
  left: 0;
  bottom: -1px;
  height: 3px;
  width: calc((100% - 12px) / 3);
  background: var(--accent);
  transform: translateX(calc(var(--system) * (100% + 6px)));
  transition: transform 0.45s var(--ease);
}
.platforms button[aria-pressed='true'] :deep(svg) {
  animation: materialize 0.5s var(--ease);
}
@keyframes materialize {
  from {
    transform: rotateY(120deg) scale(0.5);
  }
}
.btn:hover svg {
  animation: download 0.62s var(--ease);
}
@keyframes download {
  48% {
    transform: translateY(24px);
    opacity: 0;
  }
  49% {
    transform: translateY(-24px);
    opacity: 0;
  }
}
.mark::after {
  content: '';
  inset: 0;
  position: absolute;
  border-radius: 50%;
  border: 1px solid #4daafc30;
  transform: rotate(-20deg) scaleY(0.28);
  transition: 0.6s var(--ease);
}
.mark:hover::after {
  transform: rotate(20deg) scaleY(0.5);
}
@media (min-width: 741px) {
  .chapter {
    padding-block: clamp(65px, 10svh, 155px);
  }
}
</style>
