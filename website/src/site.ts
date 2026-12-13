import { ref } from 'vue';

export const project = 'DevXDojo/MrRSS';
export const repo = 'https://github.com/' + project;
export const latest = repo + '/releases/latest';

// Language-specific URLs also work for shared links and non-scripted clients.
export const english = typeof document !== 'undefined' && document.documentElement.lang === 'en';
export const t = (zh: string, en: string) => (english ? en : zh);
export const docs = () => repo + '/blob/main/' + t('README_zh.md', 'README.md');
export const changelog = () => repo + '/blob/main/' + t('CHANGELOG.zh-CN.md', 'CHANGELOG.md');

export const reducedMotion = ref(
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
);

export const paused = ref(false);
export const selectedFeature = ref(0);
export const selectedPlatform = ref(
  typeof window === 'undefined'
    ? 0
    : /Mac/i.test(navigator.platform)
      ? 1
      : /Linux/i.test(navigator.platform)
        ? 2
        : 0
);
