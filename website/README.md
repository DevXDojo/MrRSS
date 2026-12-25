# MrRSS website

The bilingual landing page runs on Vue and Vite. The build uses the app’s local plugin icons from [the frontend](../frontend/public/assets/plugin_icons) and the desktop icon from [the build directory](../build/appicon.png), copied to `public/mrrss.png`.

## Local development

Run these commands in `website/` with the Node.js version used in the [deployment workflow](../.github/workflows/deploy-site.yml).

```sh
npm ci
npm run dev -- --host 127.0.0.1
```

Open [Chinese](http://127.0.0.1:3000/) or [English](http://127.0.0.1:3000/en/). Both pages use the same components. The examples are local, and no model credentials are needed.

## Verification

```sh
npm run build
node --test tests/scrollScenes.test.mjs tests/pages.test.mjs
npx --no-install eslint .
npm run preview
```

The page tests read the production files in `dist/`. The animation tests cover transitions, pause behavior and the bounds of the procedural models.

## Content and motion

- [Feature content](src/featureContent.ts) supplies the five chapters for the interactive page and the static HTML. [SEO rendering](seo.js) adds localized metadata, alternate language links, structured data and a reading view for browsers without JavaScript. If the domain changes, update [CNAME](CNAME), [robots.txt](public/robots.txt) and [sitemap.xml](public/sitemap.xml) together.
- [Scroll scenes](src/scrollScenes.ts) connects the hero, chapters and download area. [Particle models](src/particleModels.ts) defines the shapes rendered by [the canvas renderer](src/signal.ts).
- [Download controls](src/components/DownloadSection.vue) check GitHub release assets on request. Match the filenames in the [release packaging script](../scripts/release-packages.mjs).
- The project is licensed under [GPL-3.0](../LICENSE). Font licenses are included with the [local font files](public/fonts).
