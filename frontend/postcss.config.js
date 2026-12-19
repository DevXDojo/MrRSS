import tailwind from '@tailwindcss/postcss';
import autoprefixer from 'autoprefixer';

// A touchscreen laptop can match (hover: hover) while a tap leaves :hover
// latched. Gate the pseudo-class itself, keeping focus and active alternatives
// in the same selector intact. Skip escaped utility names and scrollbar pseudos.
const pointerHover = {
  postcssPlugin: 'mrrss-pointer-hover',
  OnceExit(root) {
    root.walkRules((rule) => {
      if (!rule.selector.includes(':hover') || rule.selector.includes('::-webkit-scrollbar')) return;
      rule.selector = rule.selector.replace(
        /(?<!\\):hover\b/g,
        ':hover:where(:not([data-touch-input] *))'
      );
    });
  },
};

export default {
  plugins: [
    tailwind(),
    autoprefixer({
      cascade: true,
      grid: 'autoplace',
    }),
    pointerHover,
  ],
};
