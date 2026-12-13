<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue';
import SiteHeader from './components/SiteHeader.vue';
import HeroSection from './components/HeroSection.vue';
import FeatureSection from './components/FeatureSection.vue';
import DownloadSection from './components/DownloadSection.vue';
import Footer from './components/Footer.vue';
import { reducedMotion, t, paused } from './site';

const media = window.matchMedia('(prefers-reduced-motion: reduce)');
const syncMotion = () => {
  reducedMotion.value = media.matches;
};
let observer: IntersectionObserver;

onMounted(() => {
  media.addEventListener('change', syncMotion);
  observer = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (entry.isIntersecting) {
        entry.target.classList.add('visible');
        observer.unobserve(entry.target);
      }
    }
  });
  document.querySelectorAll('.reveal').forEach((el) => observer.observe(el));
});

onUnmounted(() => {
  observer.disconnect();
  media.removeEventListener('change', syncMotion);
});
</script>

<template>
  <a class="skip" href="#features">{{ t('跳至功能介绍', 'Skip to features') }}</a>
  <SiteHeader />
  <main :class="{ paused }">
    <HeroSection />
    <div data-signal="wave" aria-hidden="true"></div>

    <FeatureSection />
    <DownloadSection />
  </main>
  <Footer />
</template>

<style>
[data-signal='wave'] {
  height: clamp(110px, 20svh, 245px);
}
:root:has(main.paused) {
  scroll-behavior: auto;
}
#app:has(main.paused) *,
#app:has(main.paused) *::before,
#app:has(main.paused) *::after {
  animation: none !important;
  transition: none !important;
}
#app:has(main.paused) header::after {
  display: none;
}
</style>
