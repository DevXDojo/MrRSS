# Changelog

All notable changes to MrRSS will be documented in this file.

中文更新日志见 [CHANGELOG.zh-CN.md](CHANGELOG.zh-CN.md)。Release announcements include both English and Chinese.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.4.8] - 2027-01-02

### Security

- **Before upgrading Docker or a network server**, set a strong `MRRSS_SERVER_PASSWORD`. Sign in as `mrrss` in the browser or use the password as a Bearer token. The server now listens on loopback by default. Use HTTPS for network access. [Deployment guide](https://github.com/DevXDojo/MrRSS/blob/v1.4.8/docs/SERVER_MODE/README.md)
- Set `MRRSS_OBSIDIAN_VAULT` on the server to enable exports to an existing vault. Exports now keep existing notes and number new files with the same title.
- Limit server custom translation requests to public web endpoints. Use the final URL directly for custom translators.
- Update `glob`, `minimatch` and `ws` in the frontend development tools.

### Fixed

- Refresh each feed at its calculated interval in intelligent mode. A single scheduler handles automatic refreshes across open readers and applies mode changes without a restart. (#1371)
- Decode legacy Chinese pages before preparing the in-app webpage preview. (#1368)
- Honor the documented `favorite` and `read_later` article filters and reject unknown filters with HTTP 400. (#1366, #1367) (@FilipNowakowicz)
- Restore Microsoft Edge translation after the authorization endpoint was removed. (#1370) (@Claniel)
- Decode HTML entities and count Unicode characters when generating titles for untitled posts. (#1376) (@juno-kyojin)
- Fix Linux ARM64 AppImage packaging, authenticate Task setup and offer Intel build machines for macOS and iOS when Apple Silicon capacity is limited. (#1365)

## [1.4.7] - 2026-12-25

### Added

- Read desktop article chat replies as they arrive from compatible OpenAI Chat Completions and DeepSeek endpoints. (#1361) (@shouzhuoshouzhuo)
- Send individual local subscriptions to FreshRSS or Miniflux, or choose one server to receive newly added public feeds on sync. Confirm server unsubscriptions from the feed menu and keep the local articles. (#1355)

### Changed

- Remember the reading voice on each device. Online and Windows SAPI voices still require confirmation for each reading session. (#1347, #1354)

### Fixed

- Reduce FreshRSS timeouts on large libraries by saving smaller pages as they arrive, fetching up to three feeds at once and reusing read and favorite state within a sync. (#1359)

### Security

- Restrict custom stylesheet storage to the managed CSS file.
- Limit media, webpage and XPath previews to public web destinations, including redirects. XPath previews can use the application proxy only.
- Update `domutils` in the Cypress test toolchain to address excessive CPU and memory use and stack overflows when parsing complex documents.

## [1.4.6] - 2026-12-19

### Added

- Android release APKs and iOS packages for compatible jailbroken devices.

### Changed

- Redesigned mobile navigation, reading, settings and dialogs for touch.

## [1.4.5] - 2026-12-18

### Added

- Back up the desktop database to a folder, including a synced drive or mounted WebDAV share. The snapshot includes subscriptions, articles and settings. You may need to re-enter credentials on another device. (#1344)
- Choose Windows SAPI voices or online voices offered by the browser when reading aloud. Automatic selection stays local, and MrRSS asks before using an additional engine. (#1347)

### Fixed

- Prevent repeated refreshes of CNKI journal feeds from adding the same paper when its abstract link changes. Existing copies are kept. (#1337)
- Keep Miniflux entries with the same URL independent, including their content, read status and stars. Sync only sends explicit local changes back to Miniflux. (#1345)
- Keep the voice picker and reading position available when a voice fails. (#1346)
- Select and copy text from original and translated article titles in the reading pane. (#1349)
- Request administrator approval for Windows installer updates and wait for the running app to exit before replacing it, including when close-to-tray is enabled.

### Security

- Update `go-openapi/swag/yamlutils` to address excessive resource use when expanding YAML aliases. ([GHSA-hwp8-w8pv-xq8f](https://github.com/advisories/GHSA-hwp8-w8pv-xq8f))
- Update `semver` in the frontend development tools to fix a denial of service when parsing version ranges. ([GHSA-rfgr-cjwv-66j6](https://github.com/advisories/GHSA-rfgr-cjwv-66j6))

## [1.4.4] - 2026-12-13

### Changed

- Introduced a new visual design across MrRSS.

## [1.4.3] - 2026-12-12

### Added

- Turn off **Show related articles** in Reading settings to hide recommendations and skip the local search at the end of each article. The option is on by default. (#1333)
- Read the article body aloud with a local voice on supported devices. The current sentence is highlighted. Click another sentence to jump to it, or use the reading controls to pause, resume, stop, and adjust the voice or speed. (#1334)

### Changed

- Show articles as read immediately when marking a feed, folder, or the entire library as read. If saving fails, the affected rows return to their previous state. (#1335) (@lfscqk67)

### Fixed

- Keep existing subscriptions and their articles when FreshRSS changes stream IDs. Sync read status using the reading list and retry timed-out downloads with smaller pages. (#1336) (@arch3rPro)
- Correct endpoint paths in the server Swagger documentation and the assistant API reference, including article summaries, translation, chat, and statistics. (#1341, #1342) (@kkkpc)

### Security

- Update the website build toolchain’s `minimatch` dependency to address [GHSA-3924-r96c-gp9w](https://github.com/advisories/GHSA-3924-r96c-gp9w).
- Update `css-what` in the Cypress test toolchain to fix [selector serialization](https://github.com/advisories/GHSA-4x64-245j-54h4) and stack overflows when [parsing](https://github.com/advisories/GHSA-2xp8-p559-r942) or [serializing](https://github.com/advisories/GHSA-9j36-46c5-8qff) deeply nested selectors.

## [1.4.2] - 2026-12-04

### Added

- Select a range of articles with Shift-click and toggle individual selections with Ctrl-click or Command-click. Use Batch actions to mark the selection as read or unread, add or remove favorites, or manage Read Later. (#1323)
- Edit an article's source subscription directly from the article list context menu. (#1325)
- Show excerpts from feed descriptions in the article card layout when available.

### Changed

- Open the article contents from the reading pane and jump to headings, including translated headings. Enable **Keep the contents visible** to dock it beside the text when the pane is wide enough.
- Refresh the article header, summary controls, related articles, media players, and image viewer. The full-text action shows the source site, and audio articles can display their cover art.
- Group AND conditions together in article filters and rules so you can see which groups are joined by OR.
- Improve subscription previews and discovery progress, adapt subscription management to narrow panes, and put reading totals above the trend chart.
- Search saved articles as you type, entirely on your device. Locally ranked matches appear first, followed by additional literal text matches with duplicates removed.

### Fixed

- Show Microsoft Edge translation help alongside the translation provider setting. (#1319)
- Reuse a previously downloaded macOS installer after checking it against the official release checksum. Expired installers are cleaned up the next time an update is downloaded. (#1320)
- Keep the feed's article when automatic full-text fetching returns a shorter page or loses embedded media or tables. (#1321)

### Removed

- Remove AI-assisted article search and its settings. API clients can search saved articles with `GET /api/articles/search?q=…` in place of `POST /api/ai/search`.

### Security

- Update the transitive `glob` development dependency to address [GHSA-qxr8-q827-836c](https://github.com/advisories/GHSA-qxr8-q827-836c).
- Update `cross-spawn` in the app and website toolchains, and `ws` and `minimatch` in the app's test tooling. [cross-spawn advisories](https://github.com/advisories/GHSA-ghv9-86vm-4v8m) · [Windows argument handling](https://github.com/advisories/GHSA-m6qr-m48x-3xhh) · [ws advisory](https://github.com/advisories/GHSA-37g9-w4hg-h9qr) · [minimatch advisory](https://github.com/advisories/GHSA-c859-jr93-m5j4)

## [1.4.1] - 2026-11-30

### Added

- Search saved articles offline with keywords or natural-language queries, and find related articles from your subscriptions while reading.
- Find settings by name or by describing what you want to do. Search results open the matching controls, and the search page surfaces frequently used settings.
- Choose from five accent colors in both light and dark modes.
- Discover feeds from links in recent articles, preview recent posts, and rank candidates by topic similarity. MrRSS can suggest an existing category when you subscribe.
- Choose the articles for an AI reading report, preview the source passages, and follow citations with quotes checked against the source text.

### Changed

- Reorganize Settings with more compact controls and a horizontal tab bar on narrow screens. AI profile and rule editors ask before discarding changes, and the data directory controls show pending moves in place.
- Show a reading activity chart in Statistics and group version, update, and feedback actions on the About page.
- Use consistent layouts and keyboard focus across dialogs and menus. Organize subscription, AI profile, and rule forms into tabs and highlight incomplete conditions before saving.
- Align the feed and article search bars, preview and reorder article toolbar actions, and show the affected list before marking articles as read in bulk.
- Rank AI-assisted search results locally and fall back to local results when the AI service is unavailable or over quota. Use more context for translations, article chat, and long summaries, and use provider-reported token counts when available.

### Fixed

- Keep distinct RSS articles that share a page address. Refreshing an affected feed restores articles still in the feed. (#1315)
- Require a new API key to test an AI endpoint on a different origin from the saved profile.

## [1.4.1-beta.2] - 2026-11-29

### Changed

- Edit AI profiles and filter rules in dialogs over Settings. Closing a dialog with unsaved changes asks for confirmation, and a failed save leaves the form open to retry.
- Update the suggested questions in Settings search and keep feed bulk actions accessible on narrow screens.
- Show reading activity over time in Statistics using counts of articles marked as read. The All Time view shows totals.
- Show the installed version and update actions together on the About page, alongside links for feedback and sponsorship.
- Use a consistent layout for dialogs, menus, and pickers. Dialogs open with focus on the container, and keyboard navigation shows a thin outline around the focused control. Tab stays in the active dialog, and closing it returns focus to the opener when available.
- Apply article-list sorting and grouping immediately, preview and reorder article toolbar actions, and show which list will be affected before marking articles as read in bulk.
- Group subscription editing, AI profile settings, and rule editing into tabs. Highlight incomplete filter or rule conditions, keep a subscription address after a failed preview, and keep a failed tag edit open for retry.

### Fixed

- Keep distinct RSS reports, such as those from Agent Radar, when they share a page address. Refreshing an affected feed restores reports still in the feed. (#1315)

## [1.4.1-beta.1] - 2026-11-29

### Changed

- Reorganize the Settings window with denser rows, more consistent controls, and clearer group actions. Narrow windows use a horizontal tab bar.
- Open longer setting descriptions from the help icon by hovering, tapping, or focusing it with the keyboard. Previews stay visible next to their controls.
- Show the current data directory alongside a Change button. Browse or enter a new location when needed, and review or cancel a pending move from the same section.
- Group related controls for AI profiles, translation, feed management, shortcuts, and integrations so actions appear alongside the settings they affect.
- Apply most numeric settings after you finish editing the field.

## [1.4.0-beta.1] - 2026-11-29

### Added

- Search saved articles locally with keywords or natural-language queries. The article reader also suggests related articles from your subscriptions. Both features work offline.
- Find settings by name or by describing what you want to do. Results open the matching controls, and the search page surfaces frequently used settings.
- Choose from five accent colors for buttons, links, and selected items in both light and dark modes.
- Discover feeds from links in recent articles, rank candidates by topic similarity, and preview their recent posts. When adding a subscription, apply a suggestion from your existing categories.
- Select the articles to include in an AI reading report, preview the passages it will use, and follow citations with quotes checked against the source text.

### Changed

- Use AI to expand article search queries and rank the results locally. If AI search is disabled, unavailable, or over quota, show local matches when available.
- Keep more context in AI translations by translating neighboring passages together. Use relevant passages for article chat and preserve evidence from across long articles when generating summaries.
- Count tokens using usage data returned by AI providers when available, and estimate usage for providers that omit it.

### Fixed

- Require a new API key when testing an AI profile against a different origin, so a key saved for one provider stays with that provider.

## [1.3.45] - 2026-11-27

### Added

- Temporarily hide or show the desktop news ticker from the tray or with a customizable in-app shortcut (`Shift+T` by default). The ticker resumes from the previous headline when available and shows how many new headlines arrived while hidden. (#1304)

### Fixed

- Update the open article list and sidebar counts immediately after marking a folder as read from its context menu. (#1301)
- Show a pointer over links that open article sources from the AI reading report. (#1302)
- Remove the extra dot from article list options. Active filters still highlight the button, and the selected sort and grouping are shown inside the menu. (#1303)
- Keep article thumbnails and inline HDR images at a consistent brightness on hover. (#1305)
- Load the Bilibili player on demand and suppress duplicate embeds and automatic playback in article content. (#1306)

## [1.3.44] - 2026-11-22

### Added

- Keep original article titles while translating the body, switch the open article to translations-only in the toolbar, and translate an entire article on demand. (#1294)
- Let the desktop news ticker follow the system’s light or dark appearance, and hold the right mouse button over the headlines to scroll faster. (#1292)

### Fixed

- Use the app’s language and date format for statistics date ranges and rule conditions. (#1293) (@heibaige123)
- Remove the Windows frame border and rounded corners from docked news tickers. (#1292)
- Show the custom day-count field when selecting Custom for unread article retention. (#1296)

## [1.3.43] - 2026-11-14

### Added

- Select multiple subscriptions for the desktop news ticker and hover over a headline to preview its description. (#1281)
- On Windows, reserve space for the news ticker above the taskbar or keep it on the desktop when using Win+D. (#1281)

### Fixed

- Hide Windows console windows when refreshing script feeds and changing the launch-at-login setting. (#1282) (@ClutchBear)
- Resolve Windows data directory junctions used by Scoop before opening app storage. (#1286)
- Report failed FreshRSS and Miniflux syncs, preserve the last successful sync time, and give queued edits a separate push deadline. (#1287)
- Isolate original webpage previews from MrRSS settings and data while preserving styles, images, and outbound links. (GHSA-w922-2r33-vcx4) (@orshih6)

## [1.3.42] - 2026-11-08

### Added

- Add a single-line desktop news ticker, enabled and floating by default, with a persistent enable switch, hover controls, smooth pause and headline navigation, source and unread filters, nested settings in the main window, preset palettes, and remembered floating position and drag-resized width. Open headlines in MrRSS or a browser. Docking does not reserve other applications’ work area. (#832)
- Schedule independent FreshRSS and Miniflux synchronization, including optional startup sync and settings controls. Manual refresh also syncs readers when a feed or category is selected. (#1278)

### Fixed

- Keep desktop development pages and dynamically imported modules on the Wails frontend proxy, and align the development server and readiness probe on IPv4 loopback to prevent blank or failed previews.
- Keep background translation failures quiet while preserving manual error feedback; translate generated summaries, retain the open article beside its neighbours during unread refreshes, and restore proxied webpage styles and stylesheet-relative resources. (#1259)
- Reduce the initial web bundle by importing only used Phosphor icons, and gzip frontend text assets in server mode while preserving API and media responses. (#1270) (@marcomarcogd)
- Fit the article reader and settings on narrow screens, restore normal article image sizing, and close dialogs and the reader in order when using the mobile browser Back button. (#1273)
- Keep distinct same-title articles using provider item IDs or article URLs, and migrate existing identities without losing reading state, favorites, cached content, or chat history. (#1276)
- Prevent stale SQLite write snapshots during parallel refreshes and apply bounded backoff to repeatedly failing automatic feed refreshes; manual refresh can retry immediately. (#1277)
- Keep toast notifications above nested modal overlays. (#1279)
- Require native desktop authorization for update download and installation, validate official release assets and SHA-256 integrity, and prevent unsafe archive extraction. Server mode uses manual updates. (GHSA-4m74-8q96-mp63) (@haveadooday)

### Changed

- Update reviewed backend, frontend, and website dependencies, and align the Wails build CLI with the backend module. (#1267, #1268, #1274, #1275)

## [1.3.41] - 2026-10-25

### Added

- View multimedia images in fullscreen with a toolbar button or `F`; press `Esc` to leave fullscreen before closing the viewer. (#1264)

### Fixed

- Automatically keep DMA-BUF rendering enabled on Wayland systems using AMD/Intel integrated graphics alongside an NVIDIA GPU, while retaining NVIDIA compatibility handling. No launch arguments are needed. (#1256)
- Prevent stored XSS and HTML parser mutation attacks; sanitize article, preview, translation, summary, and chat HTML, including older cached content. (GHSA-8q87-xm7v-xv7q) (@kah-ja) (GHSA-fvgp-h89h-v273) (@tonghuaroot)
- Fix Docker server builds omitting shared startup configuration, and add a server package build check to CI. (#1264)

### Changed

- Update backend, frontend, and website dependencies; adapt browser feed loading to the new chromedp API and keep the Wails build CLI aligned with the backend. (#1253, #1257, #1258, #1262, #1263)

## [1.3.40] - 2026-10-08

### Added

- Add a complete Chinese changelog and bilingual GitHub release notes. (#1250)
- Prepare for future versions.

### Fixed

- Fix short Chinese title detection and handle pure Chinese script conversion locally with Google selected, avoiding unnecessary translation failures. (#1248)
- Fix OPML import compatibility with Feedbro and other readers while preserving XPath metadata. (#1249)
- Make GHCR images publicly accessible. (#1251)

## [1.3.39] - 2026-10-07

### Added

- Toggle the feed list with a customizable shortcut (`B` by default); automatically dismiss it when unpinned and focus moves outside. (#1235, #1236)
- Play feed and article videos in the multimedia gallery, including YouTube and Bilibili embeds. (#1244)
- Drag article images to the desktop or file manager where supported by the platform WebView.

### Fixed

- Avoid Windows file-lock errors during backend development rebuilds.
- Update articles and unread counts after background refreshes without losing the current article. (#1229)
- Refresh the interface after Miniflux or FreshRSS synchronization. (#1242) (@HernandoR)
- Fix empty reader content after refresh; preserve title translations, AI summaries, cached content, and chat history.
- Reduce duplicate translations, retry rate-limited requests, prioritize the current article, and keep local content available during outages. Avoid caching incomplete translations as successful results.
- Switch between built-in Google translation endpoints when rate-limited, while respecting proxy settings and custom endpoints.
- Improve responsive images, lead images, and Discuz attachments; retry HTTP 403 media requests without Referer and avoid caching failed downloads. (#1230, #1231, #1239)

### Changed

- Keep the article list stable during bulk refresh and display new articles on completion. (#1229)
- Reduce CPU and memory use during feed refresh.
- Update dependencies and security fixes, including gofeed 1.5.0 and Wails beta.27. (#1232, #1233, #1234, #1245, #1246, #1247)

## [1.3.38] - 2026-09-27

### Added

- Swipe horizontally to navigate articles in the reader and card dialog. (#1224)
- Add a customizable Reading Mode button to extract article text from the original webpage, with feed content as fallback. (#1225)

### Fixed

- Remember normal and compact list widths, improve resizing in medium-sized windows, and widen scrollbars. (#1222, #1228)
- Improve Chinese font detection and allow manually entering installed font names. (#1223)
- Show localized feedback for external links and blocked popups. (@huiinyg-rusting)
- Make folder headers draggable and align footer mark-as-read actions with the toolbar. (#1228)
- Reset scrolling when changing feeds or filters and prevent unintended scroll-based read marking. (#1228)

## [1.3.37] - 2026-09-21

### Added

- Select articles in normal, card, and table layouts and batch-mark them read or unread. (#1210)
- Optionally start in the system tray when launching with the operating system. (#1215)
- Show unread badges on multimedia cards. (#1214)

### Changed

- Improve settings layouts and icons.
- Align Wails development tooling with the runtime, use locked dependencies, and wait for Vite before launch.

### Fixed

- Exclude AI chat icons from the card article image viewer. (#1212)
- Close article context menus when clicking overlays or other content. (#1213)
- Exclude hidden and unreachable entries from settings search. (#1216)

## [1.3.36] - 2026-09-20

### Added

- Choose a data directory in Settings and migrate on the next launch, retaining the original data and falling back if migration fails. (#673, #1204)
- Select and calibrate XPath fields visually in an isolated page preview, with suggested article lists and highlighted matches. (#1205)

### Changed

- Reduce memory use with bounded caches, streamed media, lazy images, and limited browser parsing. (#771) (@expoli)
- Virtualize long ungrouped normal and compact article lists. (#90) (@expoli)

### Fixed

- Correct Linux AppImage replacement and restart during updates, preserving the installed image on failure. (#1201)
- Provide a Python feed and configuration guidance for the government latest-policy page. (#1203)
- Fix content-cache expiration, capacity limits, and invalidation. (@expoli)

## [1.3.35] - 2026-09-16

### Added

- Generate an AI reading report from 1–20 articles, with a chosen focus/model, source references, and recommended reading order. (#829; manual-report portion of #658)
- Add a bilingual chat prompt to check supporting excerpts and unsupported conclusions.

### Changed

- Improve built-in AI summaries with a concise takeaway and grounded key points, while preserving custom prompts.

### Fixed

- Prevent reader images from sending the desktop WebView referrer. (#1200)
- Fix Linux AppImage autostart paths and prevent duplicate instances using the same data directory. (#1198, #1199)
- Preserve article context and credentials in AI chats; improve error handling and reject empty answers.
- Sanitize AI chat answers and article summaries before rendering.

## [1.3.34] -2026-09-12

### Added

- Configure FreshRSS and Miniflux independently and synchronize both at once.
- Add key-free Microsoft Edge translation alongside Azure Translator. (#1190)
- Add Linux `--software-rendering` for graphics-related blank windows. (Related to #852; the reported hardware-specific failure remains unverified.)
- Add a resizable table layout with selectable columns. (#945)
- Group articles by date or feed. (#565)
- Preview feed articles before subscribing, including RSSHub feeds. (#564)
- Clip articles to SiYuan as Markdown. (#688)
- Customize date formats, 12/24-hour time, and relative timestamps. (#563)
- Customize article toolbar visibility and order. (#1150)

### Fixed

- Improve article filters, sidebar controls, SiYuan icons, and toolbar customization.
- Fix read-later/AI summary regression tests and frontend CI test execution.
- Improve video covers and lazy-loaded feed images. (Related to #546; Xiaohongshu compatibility and the requested video view still need a feed example and scope.)
- Fix multi-condition rules and filters, and recover missing feed icons. (#335)
- Keep the previous article list visible while switching feeds, without triggering read actions. (#435)
- Preserve read-later articles until explicitly removed and keep reading state intact when toggling them. (#580)
- Clarify database startup errors. (Related to #800; the reported environment-specific failure remains under investigation.)
- Apply AI profile and translation credential changes without restarting, preserving legacy settings. (#767)
- Keep settings dropdowns visible and prevent search focus from shifting the form. (#447)
- Respect the configured retry budget for slow or large feed downloads. (#603)
- Apply AI profile headers to summaries and keep failed or cancelled requests retryable. (#772)
- Honor translation proxy settings and configured Google/Microsoft endpoints. (#767, #918)
- Show and update macOS menu-bar unread counts. (#544)
- Fix Miniflux article synchronization while preserving folders, read state, and favorites. (#1191) (@HernandoR)
- Preserve image referrer policies and apply the configured proxy to media downloads. (#1189)

## [1.3.33] - 2026-09-10

### Added

- Add Miniflux synchronization. (#1187) (@HernandoR)
- Filter gallery images/videos and mark all read from either end. (#1165)
- Automatically mark old or scrolled-past articles as read. (#1176, #1180)
- Optionally keep AI chats transient and hide unread counters. (#1181, #1182)
- Sort article views newest or oldest first. (#1185)

### Changed

- Improve AI chat, gallery controls, and image viewer feedback. (#1163, #1164, #1169, #1177)
- Show loading feedback when adding feeds. (#1166)
- Simplify discovery/settings dialog actions and sharpen activity-bar icons. (#1172, #1174, #1175, #1178)
- Remove the duplicate network-test loading indicator. (#1184)

### Fixed

- Fix card context menus, image viewer contents, and return highlights. (#1167, #1168, #1170)
- Target exact settings search results and keep feed editing above Settings. (#1173, #1179)
- Correct completed feed discovery feedback. (#1171)
- Distinguish AI token limits from request-rate limits. (#1183)

## [1.3.32] - 2026-09-09

### Added

- Share AI chat response preferences across models. (#1112)
- Show linked articles, continue chats across article switches, and stop generation. (#1117, #1118, #1119)
- Accept OpenRouter base endpoints and full Chat Completions URLs. (#1148)
- Add multimedia gallery refresh. (#1159)

### Changed

- Improve unread-list and Favorites empty states. (#1099, #1160)
- Remember chat panel size and improve titles, answer layout, and history controls. (#1100, #1101, #1102, #1103, #1104, #1105, #1106, #1107, #1108)
- Avoid duplicate blank chats, localize rule connectors, and clarify model support. (#1109, #1110, #1111)
- Improve list headings, gallery labels, hover feedback, and theme-aware icons. (#1113, #1114, #1115, #1116, #1149, #1152, #1153)
- Unify sidebar collapse behavior and enlarge category controls. (#1120, #1157)
- Clarify translation-only mode and apply it to manual title/paragraph translations. (#1151)
- Make “Reload Feed” restore visible articles to their initial unread state. (#1162)
- Synchronize release version metadata. (#1147)

### Fixed

- Fix Chinese feed title decoding. (#1145)
- Keep the image viewer responsive when reselecting a thumbnail. (#1156)
- Show selected-text search actions in card article menus. (#1158)
- Apply and repair start-on-system-boot settings. (#1161)

### Maintenance

- Update dependencies, Cypress integration, regression coverage, and release packaging checks.
- Consolidate repository agent guidance.

## [1.3.31] - 2026-09-06

### Added

- Add a copy-title action to the article toolbar. (#1088)
- Add an option to disable restoring the last reading position for each article. (#1089)
- Add AI chat profile switching, a shortcut to AI settings, and per-message copy actions. (#1092)
- Add a reload action to the feed editing dialog. (#1093)
- Add built-in summary and question suggestions to AI chat, plus user-managed custom prompts. (#1096)

### Changed

- Size toast notifications to their content while preserving a responsive maximum width. (#1074)
- Center the settings search field independently of the surrounding header controls. (#1075)
- Add clear hover feedback to selected dropdown options. (#1076)
- Soften filled accent backgrounds in dark mode without muting accent-colored text. (#1079)
- Align feed extraction options with the spacing used by other advanced settings. (#1081)
- Use the shared dropdown control in statistics settings. (#1082)
- Unify settings dropdown backgrounds. (#1087)
- Widen AI profile selectors so profile names remain readable. (#1090)
- Align article body content with its title and summary. (#1094)
- Use consistent toolbar colors and pointer feedback in the multimedia gallery. (#1086, #1095)

### Fixed

- Preserve the AI settings scroll position when dependent controls expand or collapse. (#1072)
- Use distinct, meaningful icons for article context-menu actions. (#1073)
- Keep the selected article visible when returning to its feed and when closing card view. (#1077, #1078)
- Refresh system-tray labels after changing the application language. (#1080)
- Remove the duplicate native clear control from settings search. (#1083)
- Remove duplicate discovery progress states and actions, correct selected-feed counts, and restore tertiary text styling. (#1084)
- Open a feed's website homepage instead of its subscription document when metadata is available. (#1085)
- Keep the settings modal above the floating AI chat panel. (#1091)

## [1.3.30] - 2026-09-06

### Added

- Add bilingual settings search with ranked, keyboard-accessible results that open the exact setting without hiding navigation. (#1067)
- Add an opt-out confirmation setting for bulk mark-as-read actions across article and sidebar menus. (#1063)
- Add a floating back-to-top button for long articles. (#1057)
- Show a live reading-progress bar while scrolling through an article. (#1058)

### Changed

- Replace the sidebar's boxed native sort field with a lightweight menu aligned with the surrounding navigation controls. (#1071)
- Unify shared button, form-control, dropdown, settings-card and keyboard-focus styling. (#1071)
- Standardize read and unread controls on hollow and filled circle icons across article views. (#1070)
- Show publication timestamps to minute precision when hovering article dates. (#1066)
- Let the up-to-date status card shrink to its content when no download action is present. (#1065)
- Replace the misleading empty unread-list error copy with a clear all-caught-up state. (#1064)
- Center article bodies at a readable 68-character line width with more consistent paragraph and list spacing. (#1059)

### Fixed

- Localize AI chat failures and feed update-status tooltips instead of exposing English backend values. (#1062)
- Keep AI feature toggles anchored while their dependent settings expand or collapse. (#1061)
- Use the theme's neutral primary text color consistently in AI profile forms and article chat. (#1060)
- Keep the article-summary heading stationary when generated content and action buttons appear. (#1068)
- Let collapsed article-summary cards shrink to their header instead of leaving a large blank area. (#1056)
- Keep the article list anchored at the selected item after marking newer or older articles as read. (#1055)

## [1.3.29] - 2026-09-05

### Added

- Configure per-subscription full-text CSS selection and removal, including local extraction settings for FreshRSS feeds. (#908)
- Save and replace encrypted Cookies scoped to an exact website origin for feed and article requests. (#828)
- Render Markdown feed bodies, tables and code fences while preserving language and math markers. (#799)
- Pin categories and subscriptions within their level, and sort the sidebar by name, count, latest article or saved custom order. (#548)
- Export versioned JSON automation-rule backups and import validated rules without replacing existing rules or immediately applying them to old articles. (#455)
- Add confirmed category dissolution and bulk unsubscribe actions, with atomic updates and protection for FreshRSS-managed subscriptions. (#508)
- Drag sibling categories, including nested folders, into a persistent custom order in sidebar edit mode. (#757, #587)
- Added on-demand translation with a title button and Ctrl/Command-click paragraph translation, while retaining automatic translation by default (#736).
- Add selected-text search with Google, Bing, Baidu, and DuckDuckGo in the article reader, preserving native menus outside plain text selections. (#358)

### Changed

- Document the existing browser reader, frontend/server build sequence, local URL, and server data directory in English and Chinese (#421).
- Keep custom CSS active across the whole application, including startup and views without an open article; support replacement and deletion without stale requests restoring old styles (#672).
- Show current, customizable keyboard shortcuts in navigation, article, search, and toolbar hints; hide shortcut hints when shortcuts are disabled. (#567)
- Update website dependencies, goquery, and Wails to beta.15 with a matching frontend runtime. (#1047, #1048)

### Fixed

- Distinguish native Gemini from its compatible Chat Completions API, use the selected model in native URLs, preserve system instructions and multipart answers, and document provider setup in both languages (#542).
- Complete native Claude Messages integration: detect custom `/messages` routes, normalize official base URLs, separate chat system instructions, and preserve native protocol errors (#656).
- Close macOS windows to the tray on the first click; fullscreen windows hide after the native exit event, and reopening cancels a pending hide and focuses the reader (#796).
- Preserve maximized windows when restoring from the tray, tray menu, or a second instance; avoid replaying window bounds and accidentally unmaximizing via Restore (#320).
- Remove blocking external font and icon requests during startup; the interface can render on restricted or offline networks (#626).
- Recover empty or expired article caches, invalidate both cache layers on reload, and preserve saved reading content during automatic age cleanup. (#795)
- Schedule size cleanup after refresh tasks; remove eligible content oldest-first while retaining fresh, favorite and read-later content. (#805)
- Recover older articles that have left the RSS window and discard stale reader requests, retaining saved descriptions when the source is unavailable. (#948)
- Automatically fetch full text once per selected article, including empty RSS entries, with manual retry and isolation from late responses. (#982)
- Decode article page encodings, resolve images against redirect destinations, retain common lazy images, and support semantic-container extraction fallback. (#601)
- Balance gallery columns using decoded image dimensions, reserve lazy-image space, preserve visible scroll anchors, and deduplicate paginated entries. (#605)
- Stabilize feed drag indicators over icons, row gaps and empty categories, and keep drag auto-scrolling tied to the pointer. (#501)
- Show favorite counts for subscriptions and nested categories, and keep read favorites visible regardless of the unread-only preference. (#653)
- Image gallery articles now honor per-feed and global external-browser preferences, including video feeds (#779).
- Support browser clipboard access with native fallback and report failures from the article toolbar copy-link action. (#427)
- Return from favorites, read later, or search to an article's feed without stale filters or losing articles outside the first page; add a feed navigation context-menu action. (#561)
- Keep button hover hints consistent when the pointer is over a decorative icon. (#696)
- Prevent automatic refresh loops when the configured interval exceeds the browser timer limit. (#1046, #1051)
- Keep the selected article visible during background refreshes, discard stale navigation responses, and avoid duplicate articles when paging. (#874, #1052)
- Use consistent proxy-aware HTTP transport for AI profile tests, translation, summaries, and chat, preserving custom configuration and escaped proxy credentials. (#1044, #1050)
- Translate mixed text and media article content while retaining inline links and emphasis, supporting retries, and ignoring stale translation results. (#909, #1053)
- Report real update download progress, retry interrupted transfers, isolate concurrent downloads, reject invalid partial responses, and provide a manual download fallback. (#1043, #1049)

## [1.3.28] - 2026-08-29

### Added

- Persist article AI chat exchanges in the existing chat session tables so conversations remain accessible after creating a new conversation, switching sessions, or restarting the app. (#1038) (@marcomarcogd)

### Changed

- Makes AI search results explainable and navigable. (#1027) (@marcomarcogd)
- Updates the AI usage card immediately while the user edits the token limit and refreshes actual usage while the AI settings page remains visible. (#1028) (@marcomarcogd)
- Classifies AI provider and transport failures into stable, user-facing error codes and short localized messages. (#1034) (@marcomarcogd)

### Fixed

- Makes SaveArticles atomic under SQLite write contention. (#1029) (@marcomarcogd)
- Keep toast notifications inside narrow application windows even when messages contain long continuous text. (#1036) (@marcomarcogd)
- Restore a stable, aligned feed-management table in Settings and keep row interaction inside the settings workflow. (#1023) (@marcomarcogd)

## [1.3.27] - 2026-08-22

### Added

- Exposed the desktop REST API to local integrations on `127.0.0.1:1234`, with loopback and cross-origin request protections. (#1022)

### Changed

- Changed the icon and banner for the desktop application to reflect the new branding.
- Updated go version to 1.27.

### Fixed

- Flush a pending debounced settings save when a settings tab unmounts. (#1011) (@marcomarcogd)
- Render the download progress value already tracked by the update flow and passed to `UpdateAvailableDialog`. (#1010) (@marcomarcogd)
- Keep the scrollable activity-bar navigation aligned with the fixed logo and bottom actions in macOS WKWebView. (#1008) (@marcomarcogd)
- Sign and strictly verify the completed macOS app bundle before creating a DMG. (#1009) (@marcomarcogd)
- Fixed the Manage Tags dialog when the tag database is empty. (#1016) (@marcomarcogd)
- Preserve protected articles during manual cleanup. (#1006) (@marcomarcogd)

## [1.3.26] - 2026-08-16

### Added

- Added configurable interface typography settings for application fonts and sizes while preserving article content typography. (@marcomarcogd)
- Supported translation of article summarys. (#983)

### Changed

- Updated backend and frontend dependencies, including Wails v3 beta and Tailwind CSS 4.
- Standardized article and image gallery icons for favorites, copy link, and opening articles in the browser. (#980)

### Fixed

- Fixed the first-fetched timestamp for articles without a publication date. (@cos-y)
- Fixed switching away from card article layout without redundant per-article settings requests. (#974, #987, #988) (@marcomarcogd)
- Fixed article content mismatches for feed entries without links. (#999) (@marcomarcogd)
- Fixed activity bar icons not being centered consistently. (#975)
- Fixed Windows shortcut modifier labels and replaced the unset shortcut dash with a clear placeholder. (#976, #977)
- Fixed the mark-all-as-read shortcut so it respects the current feed/category, uses the same confirmation dialog as the toolbar, and handles uncategorized feeds correctly. (#978)
- Fixed article context menu ordering and renamed the original-content action to "View Original". (#979)

## [1.3.25] - 2026-07-19

### Added

- Added a downloadable Codex skill package for operating MrRSS through the local API.

### Fixed

- Fixed Linux release builds by upgrading Wails v3 to the latest alpha and installing GTK4/WebKitGTK 6.0 build dependencies.
- Fixed sidebar scrollbars so they stay hidden until the sidebar is hovered or focused. (#465)
- Fixed summary card layout jumps by reserving space before automatic summary generation starts. (#654)
- Fixed the image gallery "view article" action so it opens the selected article in the regular reader. (#572)
- Fixed image-mode feeds and categories switching regular article views into the image gallery. (#568)
- Added a shortcut from the article feed name back to that feed in the regular article list. (#561)
- Added per-article reading position restoration when reopening articles. (#445)

### Changed

- Updated release automation to publish `MrRSS-<version>-skills.zip` as a release asset.

## [1.3.24] - 2026-07-19

### Added

- Added targeted refresh actions for the current article, feed, and category. (#555, #594)
- Added keyboard shortcuts for toggling unread, favorites, and read-later article filters. (#590)
- Added support for using RSS-provided summaries directly. (#910)
- Added per-feed refresh interval support and Turkish translation options. (#695, #902)
- Added controls to disable update notifications and open article links in the system browser. (#801, #903)

### Changed

- Updated Go, frontend, website, and GitHub Actions dependencies for the release branch.

### Fixed

- Fixed database cleanup and refresh regressions that caused existing articles to be fetched again, lose cached data, or reappear after cleanup. (#802, #904, #946) (@rogeryk)
- Fixed repeated feed refresh behavior, unread filtering, bulk selection, and duplicate feed handling. (#562, #619, #669, #826, #873, #896, #917)
- Fixed FreshRSS-synced feeds remaining after the FreshRSS integration is disabled. (#797)
- Fixed lazy-loaded article images, XML encoding detection, proxy usage during full-text fetching, and content loading states for article rendering. (#655, #804, #853, #875, #876)
- Fixed RSSHub route query preservation and subscription failures for some feeds. (#631, #894)
- Fixed AI and translation provider compatibility issues, including Tencent, LibreTranslate, DeepSeek, Ollama, and newsletter sender handling. (#750, #911, #912, #919, #920, #942) (@atoz03)
- Fixed window state and close behavior issues on macOS. (#643, #716, #770, #913)
- Fixed compact/card layout visual jumps during initial settings load. (#663)

## [1.3.23] - 2026-03-26

### Fixed

- Resolved OPML import failure for self-exported feedURL attributes. (#781) (@kv-chiu)

## [1.3.22] - 2026-03-07

**BREAKING**: The logic operator precedence for filter conditions and rules has been standardized to `NOT` > `AND` > `OR`. This means that `NOT` conditions will be evaluated first, followed by `AND`, and then `OR`. Please review your existing filters and rules to ensure they behave as expected with this precedence.

### Added

- Supported floating TOC feature for articles. (@MidnightCrowing)
- Supported Miniflux format OPML import. (#768)
- Supported displaying Youtube and Bilibili video in multimedia gallery view.

### Changed

- Optimized RSSHub connection handling to improve performance and reliability.
- Changed evaluation methods for filter conditions and added logic precedence tips in filter and rule modals. (#756)

### Fixed

- Fixed an issue where the advanced settings for a RSSHub feed can not be saved correctly.
- Enhanced FetchAll to skip feeds with custom refresh intervals. (#774)
- Resolved multiple minor styling inconsistencies. (#751, #752, #753, #755)

## [1.3.21] - 2026-02-27

### Added

- Added support for additional translation providers. (#690)
- Enabled exporting to Zotero. (#735)
- Enhanced error messages for feed refresh failures in the settings page. (#518)
- Introduced an option to mark all articles as read from the bottom of the article list. (#667)

### Changed

- Refactored the dropdown input component to improve usability and added search functionality. (#697)

### Fixed

- Removed leaked thinking content from AI translation results. (@MidnightCrowing)
- Fixed a bug where rules might not apply correctly in certain scenarios. (#698)
- Resolved multiple minor styling inconsistencies. (#510, #648, #650, #697)

## [1.3.20] - 2026-02-13

### Changed

- Disabled closing the pop-up window by clicking on the background to prevent accidental closures.

### Fixed

- Fixed multiple minor styling inconsistencies. (#402, #407, #428, #646, #648, #649, #651, #665, #666, #668) (@RUBisco0211)
- Fixed an issue where the rule addition/editing modal could not be closed. (#647)
- Fixed an issue where some input fields would revert to their previous values after being cleared. (#689)
- Fixed an issue where the "Read Later" feature did not function correctly in the card layout. (#662)
- Fixed an issue where the image gallery could not adjust the number of columns based on the window width. (#652)

## [1.3.19] - 2026-02-07

**NOTE:** After the update, AI-related settings may require reconfiguration due to conflicts introduced by new features.

### Refactored

- Enhanced the tip box and image gallery components for improved consistency and maintainability.

### Added

- Introduced support for multiple AI profiles and configuration management. (#439)
- Implemented Notion integration for direct article export to Notion pages. (#625)
- Added the ability to hide and show the activity bar. (#588)
- Introduced a "show only unread" filter for the image gallery. (#559)
- Added additional filter conditions for article lists and automatic rules. (#642)

### Changed

- Enabled auto-refresh upon feed updates. (#639)
- Enforced caching for cover images in the image gallery. (#500)

### Fixed

- Ensured summary generation awaits full content when applicable. (#629)
- Prevented layout overflow caused by lengthy content. (#574)
- Resolved styling issues in the image gallery view. (#573)
- Fixed multiple minor styling inconsistencies. (#578, #585, #624, #645)

### Removed

- Removed path auto‑completion in the AI handler. (#640)

## [1.3.18] - 2026-01-29

### Refactored

- Refactored all popup windows and context menus for improved consistency and maintainability. (#582)

### Added

- Added AI-powered article search functionality. (#248)
- Added support for saving custom filters. (#223)
- Implemented feed tagging for better organization. (#545)
- Added batch operations to the feed list for efficient management. (#593)
- Added card layout view option for the article list. (#592)

### Changed

- Added confirmation dialog when bulk-marking articles as read to prevent accidental actions. (#560)
- Thumbnail previews now display in compact mode when enabled. (#589)
- Update checks detect firewall-related connectivity issues for users in mainland China. (#621)

### Fixed

- Fixed missing default title assignment when articles lack a title. (#566)
- Fixed multiple minor styling inconsistencies. (#569, #584, #579)
- Fixed styling issues in the image gallery view. (#571, #581)
- Fixed layout shift in list width after navigating to the settings page. (#575)
- Fixed HTTP headers being blocked by Cloudflare for some requests. (#620)
- Fixed broken images in article content caused by incorrect referrer headers. (#597)
- Fixed issue preventing the article summary from being closed. (#591)
- Fixed synchronization errors with FreshRSS. (#598, #600)
- Fixed HTML character encoding issues in the image gallery view. (#596)
- Improved filter-by-category performance by adding a missing database index. (#570)
- Implemented IMAP ID command support for enhanced client identification. (#602)

## [1.3.17] - 2026-01-24

### Refactored

- Refactored the settings page and i18n system for improved maintainability and extensibility.
- Upgraded the Wails version and corresponding Go dependencies.

### Added

- Added support for thumbnail images in the gallery view for easier navigation. (#495)
- Added the ability to filter images by category in the gallery view. (#487, #490)
- Added support for translation between Traditional and Simplified Chinese. (#511)
- Added the ability to copy images to the clipboard. (#515)
- Enhanced the styling and user experience of the gallery mode. (#520)
- Added support for customizing typography styles. (#488)
- Added the ability to mark items above or below as read. (#390, #524)
- Changed the default behavior to open links in an external browser. (#551)
- Added the ability to jump to a specific feed by clicking on it in the settings page. (#548)
- Added support for displaying multiple authors in a single feed. (#554)

### Changed

- Changed the checkbox checked indicator from an asterisk to a checkmark. (#507)
- Improved the feed list in the settings page for better usability. (#498)
- Made the protocol optional when adding or editing feeds. (#502)
- Improved the performance of article content search. (#509)
- Optimized the styling of compact mode. (#488, #504)

### Fixed

- Fixed multiple minor styling issues. (#492, #493, #494, #496, #503, #505, #506, #510, #516, #517, #519, #521, #522, #523, #550)
- Fixed an issue where plain text could not be translated correctly. (#511, #514)
- Fixed an issue where the reading status did not update correctly in gallery mode.
- Fixed an issue where translation occurred even when the feature was disabled. (#541)
- Fixed an issue where custom headers could accept non-ASCII characters. (#549)

## [1.3.16] - 2026-01-15

### Added

- Added compact mode for article list to reduce visual clutter. (#403)
- Enhanced image gallery with multi‑image support and improved navigation. (#457)
- Added support for Anthropic and DeepSeek AI services.
- Added option to hide text overlay in image gallery view. (#486)
- Added indication for feeds using image gallery mode in feed list. (#485)
- Added ability to customize translation service endpoint. (#383)
- Added option to disable automatic feed refresh. (#448)
- Added option to display translated text only (hide original). (#464)

### Changed

- Documents now open in the default browser with added multi‑language support. (#458)
- Import/export no longer shows error messages when no file is selected. (#483)
- Articles with >60% target language content are no longer translated to reduce API usage.

### Fixed

- Fixed conflict between left/right arrow shortcuts and input fields. (#454)
- Fixed article list not scrolling automatically when switching articles. (#451)
- Fixed minor styling issues. (#452, #456, #453, #484)
- Fixed display of future publish times for some articles.
- Fixed summary generation not respecting language settings. (#480)
- Fixed Gemini API integration. (#459)
- Fixed automatic application updates occurring without user confirmation. (#479)
- Fixed intermittent FreshRSS synchronization failures. (#460)
- Fixed view mode reset when switching between articles and images. (#432)
- Fixed XPath feed parsing in certain cases. (#479)

### Refactored

- Refactored sidebar, settings, and summary components for improved maintainability and performance. (#461, #466)

## [1.3.15] - 2026-01-11

### Changed

- Reduced the size of binary files by optimizing lingua-go import. (#450)

### Fixed

- Fixed an issue where the old database can not be migrated correctly in some cases.

## [1.3.14] - 2026-01-10

### Added

- Supported better reverse proxy for website display. (#414)
- Supported RSSHub feed type for better integration with RSSHub instances. (#176, #302) (@cry0404)
- Supported a statistics tab in the settings modal to view usage statistics over time.
- Supported manually sorting rules for advanced users. (#398)
- Supported Gemini service API. (#437)
- Supported language detection to reduce unnecessary translation requests. (#410)
- Added error messages for feeds that fail to refresh. (#429)
- Supported buttons to switch to previous/next articles in the article detail view. (#357)
- Supported -10s and +10s skip buttons in the audio player. (#395)

### Changed

- Cached thumbnail images in the article list to avoid disappearing after restarting the application. (#423)
- Improved the performance of article list rendering.
- Prevented the article content viewer from closing when clicking the same article again. (#434)

### Fixed

- Fixed an issue where URLs were not trimmed correctly when adding or editing feeds. (#413)
- Fixed an issue where the summary could not be regenerated after the article content changed. (#412)
- Fixed some minor style issues. (#396, #397, #402, #407, #425, #428, #430, #443, #449)
- Fixed an issue where the image gallery view showed only 2 columns. (#399)
- Fixed an issue where left and right click actions did not work correctly in the feeds list. (#394)
- Fixed an issue where feeds could not be dragged into collapsed categories. (#394)
- Fixed an issue where links could not be opened in the default browser after extracting the full article content. (#409)
- Fixed an issue where duplicate feeds could be added. (#401)
- Fixed an issue where the article list got stuck in some cases. (#422)
- Fixed an issue where the sidebar width would shrink when feed titles were short. (#433)
- Fixed an issue where the image viewer could not be closed automatically after switching articles or feeds. (#431)
- Fixed an issue where AI summaries were always regenerated in English or were not accurate enough. (#424, #438)
- Fixed an issue where FreshRSS synchronization failed for feeds in some cases. (#440)
- Fixed an issue where translation failures caused many toast notifications. (#436)
- Fixed an issue where FreshRSS articles could not display thumbnail images correctly. (#446)

**Special Thanks** to @EnterMan123 for carefully testing and reporting many of these issues!

## [1.3.13] - 2026-01-03

**BREAKING**: The FreshRSS synchronization feature has been significantly enhanced, offering more options and improved reliability. You may need to remove and re-add your FreshRSS feeds after upgrading.

### Added

- Enhanced FreshRSS synchronization with additional configuration options. (#333, #376)
- Added support for building and publishing multi-architecture Docker images to GHCR. (#349) (@czyt)
- Added support for email newsletter feeds via IMAP. (#313)
- Added more filter conditions, including title regex, FreshRSS feed status, image gallery status, and feed mode. (#372)
- Added display and sorting by last updated time, refresh status, and update frequency in the feed list. (#374)
- Added playback speed and volume controls for audio in article content rendering mode. (#354)

### Changed

- Increased default concurrency and timeout settings for feed fetching based on network speed detection. (#375)
- Disabled auto-close when clicking the background of popup windows to prevent accidental closures. (#355)
- Optimized the display of article publish times in the article list. (#373)
- Applied consistent scrollbar styling across all scrollable areas. (#389)

### Fixed

- Fixed "python command not found" error. (#364)
- Fixed broken links in article content rendering mode that failed to open in the default browser. (#330)
- Fixed incorrect rendering of some images in article content rendering mode. (#327)
- Fixed incorrect translation application in nested structures.
- Fixed search result highlight styling in article content. (#361)
- Fixed incorrect application name display (`{{.info.ProductName}}`) on Windows. (#351)
- Fixed repeated macOS privacy permission dialogs when opening articles. (#337)
- Fixed white screen flash when opening or closing windows. (#384)
- Fixed visual glitches caused by scrollbar thumb and article item borders. (#387, #388)
- Fixed inconsistent height in date input fields. (#391)
- Fixed image gallery not loading more images correctly on scroll. (#385)

### Removed

- Removed HTTPS requirement for feed URLs and API endpoints. (#251)
- Removed automatic article translation during feed refresh.
- Disabled hiding of image feeds in the "All Articles" view. (#386)

## [1.3.12] - 2025-12-29

**BREAKING**: The core system (including the feed fetcher, scheduler, and database cleaner) has been re-architected to improve performance and maintainability. (#350, #366)

The following changes may affect existing configurations:

- *Feeds that are not set to "Use global refresh settings" may no longer be refreshed when fetching all feeds.*
- *All article contents are now cached; enabling "Auto Cleanup" is recommended to prevent excessive database growth.*
- *The maximum refresh interval for intelligent scheduling has been increased from 3 hours to 24 hours.*
- *Feed refresh operations now time out after 5 seconds, followed by one retry with a 10-second timeout.*

### Added

- Added visual indicators for feeds that are currently refreshing or queued to refresh in the feed list.
- Added support for creating new chat sessions and viewing chat history in the AI Chat feature. (#340)
- Added support for rendering chat messages in Markdown format in the AI Chat feature. (#338, #346)
- Added the ability to search within article content. (#361)

### Changed

- Added a user setting to enable or disable automatic installation of updates after download. (#336)
- Keyboard shortcuts can now be enabled or disabled via settings.
- All article contents are now cached to improve loading speed when switching between articles. (#344)
- Improved error messages when adding or editing feeds in XPath mode for better user experience. (#345, #364)

### Fixed

- Fixed repeated macOS privacy permission dialogs when opening articles. (#337)
- Fixed high GPU usage when opening the settings page. (#339)
- Fixed feed refresh failures caused by certain invalid feeds. (#341)
- Fixed incorrect rendering of some images in article content. (#327)
- Fixed server startup failure due to the newly added custom CSS file upload feature. (#343)
- Fixed translation issues in confirmation pop-up windows.
- Fixed keyboard shortcut conflicts when the settings page is open. (#355)
- Fixed the "Mark all as read" button in the article list not working correctly. (#318, #353, #363)
- Fixed articles disappearing from the article list when opened while a filter is applied. (#318, #353, #362)
- Fixed incorrect application name display (`{{.info.ProductName}}`) on Windows. (#351)
- Fixed removal of advanced settings when moving a feed. (#356)
- Fixed incorrect summary display when switching articles before summary generation completes. (#365)
- Fixed error messages caused by NULL DATETIME values. (#347)
- Fixed inability to cancel text selection by clicking on blank areas in articles. (#360)

## [1.3.11] - 2025-12-26

### Fixed

- Fixed the issue of some incorrect styles in settings page.
- Fixed the issue where sidebar disappears.
- Fixed the issue drag-and-drop will not work correctly in some cases.

## [1.3.10] - 2025-12-26

### Added

- Supported import and export feeds in JSON format. (#317)
- Supported choosing auto expand content for each feed. (#306)
- Supported uploading CSS files for customized styling of articles. (#324)
- Supported showing only unread articles in article list. (#318)

### Changed

- Improved I18n translations, icons, and descriptions in settings page for better clarity and user experience.
- Improved UX of feed adding/editing modal. (#317)
- Expand status of categories in sidebar is now persisted across application restarts. (#315)

### Fixed

- Fixed the issue where length limit for AI-generated summaries was not applied correctly. (#323)
- Fixed the issue where the last time of network detect displays 739609 days ago if never detected before. (#314)
- Fixed the issue where multi-layer categories in sidebar do not display correctly. (#322)
- Fixed the issue of incorrect folder path in server mode. (#321)

## [1.3.9] - 2025-12-25

### Added

- Supported customized request headers for AI services. (#301)
- Supported enable automatically extracting full article content from original website. (#306)
- Supported choosing article view mode for each feed. (#309)

### Changed

- Reorganized settings page layout for better user experience.

### Fixed

- Fixed the issue where some articles failed to open when filter is applied. (#304)
- Fixed the issue where folders are not synchronized correctly and articles are duplicated when syncing with FreshRSS. (#305)

## [1.3.8] - 2025-12-24

### Added

- Supported AI setting tests in settings page to verify connectivity and credentials. (#297)
- Supported fetching feeds which require JavaScript rendering using headless browser. (#298)

### Changed

- AI generated summaries are now stored in the database to avoid redundant requests and improve performance. (#295)
- Reduce the frequency of automatic record of window status to improve performance.
- Improved the conversion from HTML to Markdown when exporting articles to Obsidian. (#299)

### Fixed

- Fixed the issue where docker image failed to access local files due to permission issues. (#296)
- Fixed the issue where articles failed to open in default browser. (#294)
- Fixed the issue where importing and exporting OPML files did not work correctly. (#271)
- Fixed the issue of CSP blocking some external resources.

## [1.3.7] - 2025-12-23

### Added

- Supported server mode for self-hosted web application deployment. (#267) (@caoli5288)
- Supported drag-and-drop to reorder feeds or change feed categories. (#288)
- Supported AI Chat on article content. And of course **it's disabled by default**! (#286)
- Supported exporting articles to Obsidian. (#289)
- Supported extracting full article content from original website when RSS feed only provides summary. (#266)

### Changed

- AI summarization is now triggered manually on default to avoid excessive API usage. Users can enable automatic summarization in settings if desired. (#287)
- Added Plugin setting tab in settings page and moved FreshRSS synchronization settings there.
- Improved icons and translations for better user experience.
- Enhanced the conversion from HTML to Markdown when exporting articles to Obsidian. (#299)

### Fixed

- Fixed the issue where concurrent feed refreshes exceed network capacity limit. (#262)

## [1.3.6] - 2025-12-22

### Added

- Supported importing feeds with HTML+XPath / XML+XPath type from OPML files. (#264)
- Supported FreshRSS synchronization. (#245)

### Changed

- Improved error display for customized scripts when adding/editing feeds. (#264)
- Network connection test now supports proxy settings. (#256)

### Fixed

- Fixed the issue where different articles display the same content due to incorrect URL matching. (#257)
- Fixed the issue where import and export of OPML files did not work correctly on macOS. (#263)
- Fixed the issue where localhost cannot be processed correctly. (#257)

### Removed

- Removed single instance lock on Linux platform to avoid D-Bus related issues. (#246)

## [1.3.5] - 2025-12-20

**BREAKING**: AI-based summarization and translation now need a full path instead of just endpoint URL.

> e.g. for OpenAI services, use `https://api.openai.com/v1/chat/completions`. for Ollama, use `http://localhost:11434/api/generate`.

### Added

- Supported ollama and other local LLMs for AI-based translation and summarization. (#251)
- Supported limits and quotas for AI services to control usage and costs. (#252)
- Supported hover to mark articles as read in article list. (#250)
- Supported deelpx translation service. (#247)

### Changed

- Improved AI settings UI/UX for better user experience.
- Refactored docs and workflows to improve maintainability and clarity.
- AI translation and summarization are now cached to reduce redundant requests and improve performance.
- Recent articles are now cached to improve loading speed.
- When AI functionality gets errors, fallback to local summarization/translation automatically.

### Fixed

- Fixed the issue where some opml files cannot be imported and outported correctly. (#249)
- Fixed the issue where proxy settings were not applied correctly for feed fetching. (#256)
- Fixed the issue where software print too much debug logs in production builds.
- Fixed the issue where network connection test fails when some test endpoints are unreachable. (#256)
- Fixed the issue where summarization failures will affect article content rendering. (#242)
- Fixed the issue where article content fetching blocked by feed refreshes.
- Fixed the issue of dark mode styles on Linux platform.

## [1.3.4] - 2025-12-18

### Fixed

- Fixed the issue where window title bar buttons on MacOS overlapping with content area.
- Fixed the issue where window cannot be dragged on MacOS. (#242)

## [1.3.3] - 2025-12-18

### Added

- Supported copying article link and title to clipboard from article actions menu. (#155)

### Changed

- Replace the following functionality with a native implementation using wails3 (#242)
  - Open link in default browser
  - Window events handling (minimize, maximize, close) and management
  - Native window context menu and title bar on MacOS

### Fixed

- Fixed the issue where super loooooooong article titles causing layout breaking in article list.
- Fixed the issue where cutting long article titles in chinese does not work correctly.

## [1.3.2] - 2025-12-17

### Fixed

- Fixed the issue where MacOS window cannot be closed correctly after maximizing. (#221)
- Fixed the issue where images in article content rendering mode cannot be displayed correctly. (#222)
- Fixed the issue where windows app cannot be packaged correctly due to wrong version number format.

## [1.3.0] - 2025-12-17

### Changed

- **BREAKING**: Upgraded from Wails v2 to Wails v3 (alpha) framework (#234)
  - Migrated to new API
  - Replaced external systray library with Wails v3 built-in system tray
  - Updated single instance handling to use v3 API
  - Updated event handling to use v3 hooks
  - Updated build system to use Taskfile and Wails v3 CLI
  - Updated dependencies to work with WebKit2GTK 4.1 and libsoup 3.0
- Changed GitHub Actions workflows compatibility with Wails v3

## [1.2.20] - 2025-12-16

### Changed

- Added more tests for backend and frontend components to improve code reliability.
- Updated dependencies to latest versions for security and performance improvements.

### Fixed

- Fixed issues related to MacOS platform (#212)
  - Updated icons for better appearance.
  - Added more white space on top of the main window for better visual balance.
  - Disabled icon name on tray.
  - Fixed the issue where window cannot be dragged.
  - Fixed the issue where application not closing correctly after maximizing.

## [1.2.19] - 2025-12-15

### Fixed

- Fixed the issue where some settings were not saved and applied correctly. (#201)
- Fixed the issue where macOS application failing to launch after installation.

## [1.2.18] - 2025-12-14

### Added

- Supported image gallery for browsing all images in articles. (#190)
- Supported network latency and bandwidth testing in settings. (#194)

### Changed

- Added number of concurrent feed refreshes according to network situation.

### Fixed

- Fixed the issue where software can open multiple instances. (#198)
- Fixed the issue where number of feeds left to refresh is not accurately displayed during feed refresh. (#194)

## [1.2.17] - 2025-12-13

### Added

- Supported upgrade in portable mode. (#191)

### Fixed

- Fixed the issue where settings cannot be saved and applied by downgrade TailwindCSS version.

## [1.2.16] - 2025-12-13

### Added

- Add toggle button to hide/show article content translations. (#186)

### Changed

- Updated all dependencies to latest versions for security and performance improvements.

### Fixed

- Fixed the issue where MacOS cannot complile correctly for system tray support. (#181)
- Fixed the issue where Linux-ARM64 AppImage cannot run correctly.

## [1.2.15] - 2025-12-13

### Changed

- Supported alpha, beta, and pre-release version tags. (#182)
- Enhanced credential encryption mechanism to improve security during database migration and storage. (#160)

## [1.2.14] - 2025-12-12

### Added

- Supported portable mode for running MrRSS from USB drives with all data stored in a single folder. (#167)
- Supported minimizing to system tray on close action.
- Supported hiding preview images in article list for a more compact view. (#157)

### Fixed

- Fixed the issue where some images wrapped in links cannot be operated correctly.
- Fixed the issue where single-line link cannot be translated correctly.
- Fixed the issue where some links cannot be opened in the default browser.
- Fixed the issue where icons on MacOS were not displayed correctly. (#173)
- Fixed the issue where the window size and position were not restored correctly. (#173)

## [1.2.13] - 2025-12-11

### Added

- Supported media cache system to bypass anti-hotlinking restrictions and cache images/videos locally. (#152)
- Supported proxy settings for network requests.
- Supported intelligent refresh scheduling based on feed update frequency. (#151)
- Supported customizing proxy and refresh settings per feed. (#151)
- Supported read all articles for a specific feed or category. (#156)

### Changed

- Google Translate endpoint is now customizable in settings. (#158)

### Fixed

- Fixed the issue where title and summary cannot be selected and copied in article content rendering mode. (#155)
- Fixed the issue where some articles are rendered with incorrect formatting in article content rendering mode.

## [1.2.12] - 2025-12-10

### Changed

- Settings now support validation and show error messages for invalid inputs. (#147)

### Fixed

- Links in article content rendering mode can now be translated correctly. (#148)
- Fixed the issue where some images were not displayed in article content rendering mode. (#148)

## [1.2.11] - 2025-12-08

### Added

- Supported selecting existing categories when adding or editing a new feed.
- When playing audio or video in article content rendering mode, playback controls are now available.
- Supported customizing the AI prompt for article summarization and translation.

### Changed

- Improved styles for article content rendering mode.

### Fixed

- Fixed the issue where some feeds cannot be handled due to invalid styles in RSS XML.
- Fixed the issue where inline elements (e.g. code, formulas) were not handled correctly in translation.
- Fixed the issue where toast notifications not supporting dark mode caused visibility problems.
- Fixed the issue related to importing OPML files.

## [1.2.10] - 2025-12-07

### Added

- Supported audio and video embedding in article content rendering mode.

### Changed

- Enhanced styling of article content for better readability.

## [1.2.9] - 2025-12-05

### Added

- Supported Baidu Translation and AI-based translation.
- Supported AI-based article summarization using OpenAI-compatible APIs.

### Changed

- Errors from translation services are now logged and displayed to users for better troubleshooting.

### Fixed

- Fixed the issue where the default settings were not applied correctly on first launch.
- Fixed the issue where `PubMed` feed parsing failed.

## [1.2.8] - 2025-12-04

### Added

- Implemented Read Later functionality, articles marked for read later are automatically set to unread.

### Changed

- Last update time now displayed as inline sub-text instead of separate row.
- Added toggle filter shortcut (default: `f`).
- Nav icons use fill style when active for stronger visual feedback.
- Category headers are now sticky for scroll context retention.
- Feed refresh now skipped on startup if last article update interval is within set threshold.
- After each article refresh completes, the app now checks for updates. If a new version is detected, it automatically downloads and installs in the background.
- Changed some default settings.

### Fixed

- Fixed styling issues, including incorrect icon colors in dark mode, inconsistent font sizes, and misaligned elements.

## [1.2.7] - 2025-12-03

### Added

- Supported hiding feeds from timeline.

### Fixed

- Fixed initialization problem by adding progress tracking for single feed and OPML import.

## [1.2.6] - 2025-12-02

### Added

- Added TF-IDF and TextRank algorithms for generating article summaries.
- Added auto-translation support for summary, title, and content in rendering.
- Enhanced multimedia support in content rendering mode.

### Changed

- Improved image viewer with drag support and better zooming.
- Refactored both frontend and backend code for better maintainability.

### Fixed

- Fixed the issue where searching box scrolls with the feed list.

## [1.2.5] - 2025-11-27

### Added

- Supported for user-defined scripts to fetch and parse non-standard RSS feeds.
- Improved shortcuts for popup window actions.
- Supported sorting articles list in settings by various criteria.
- Supported for refreshing individual feeds via right-click context menu.
- Supported for searching feeds in the feed list.

### Changed

- Article list will not refresh during feed refresh, fixing a bug causing the article list to occasionally crash.
- Generate article titles from content when RSS feed items are missing titles.

### Fixed

- Fixed issue where some UI elements did not scale properly.
- Fixed bug causing view mode performe incorrectly when switching articles rapidly.

### Removed

- Removed search box for article list because the filter function covers the same use case.

## [1.2.4] - 2025-11-27

### Changed

- Refactored frontend codebase and landing page for better maintainability and user experience.
- Added tests for critical components to improve code reliability.
- Updated dependencies to latest versions for security and performance improvements.
- Better documentation for developers and contributors.
- Improved CI/CD pipeline for faster and more reliable builds and deployments.

## [1.2.2] - 2025-11-26

### Added

- Added keyboard shortcuts for common actions and corresponding settings in the Settings tab.
- Supported customizing rules with "If [condition], then [action]" format for advanced users.

### Changed

- Improved landing page UI/UX for better user engagement.
- Improved documentation for new users.

## [1.2.1] - 2025-11-26

### Added

- Adds advanced article filtering via a modal accessible from a filter button next to the search box.

## [1.2.0] - 2025-11-25

### Added

- Implements automated feed discovery from friend links with intelligent batch scanning, comprehensive deduplication, real-time progress tracking

### Changed

- Major restructuring of backend code for improved maintainability

## [1.1.8] - 2025-11-24

### Added

- Feed icons now display in the Settings > Feeds tab feed list for better visual identification
- Website homepage link stored for each feed (from RSS feed metadata)

### Changed

- "Open Website" context menu action now opens the feed's website homepage (if available) instead of RSS feed URL, with fallback to RSS URL
- All hardcoded strings now properly use i18n translations for better internationalization support

### Fixed

- Replaced native `prompt()` with custom `showInput()` dialog for consistent UI

## [1.1.7] - 2025-11-24

### Added

- Unread count badge displayed on each feed in the sidebar and "All Articles" button
- "Mark All as Read" button next to the refresh button in article list and feed context menu
- When feeds fail to load, display error message in feed list instead of silently failing
- Implemented input dialog for moving feeds to a new category

### Changed

- Fixed unfavorite icon for better visibility

## [1.1.6] - 2025-11-23

### Added

- "Open Website" option in feed right-click menu
- Startup on boot setting in General settings tab (default off)

### Changed

- "Hide Article" context menu item now shows as a danger button
- Improved settings tab switching style with hover effects and animations
- Fixed unfavorite icon visibility in article detail view

### Fixed

- Fixed software update installation process - updates can now be properly installed

## [1.1.5] - 2025-11-23

### Added

- Switch between viewing the original webpage and RSS content within the app
- Article hiding functionality
- Last article update time display in settings

### Changed

- Improved UI text and image selection prevention

### Fixed

- Fixed issue where translation settings changes didn't clear existing translations

## [1.1.4] - 2025-11-23

### Added

- Auto cleanup sub-settings:
  - Max cache size setting (default 20MB) - controls maximum database size before cleanup
  - Max article age setting (default 30 days) - automatically delete articles older than specified days (except favorites)
- Download progress bar during update download
- App automatically closes after starting installer to prevent conflicts during update
- Automatic cleanup of installation packages after update installation

### Changed

- Settings now auto-save immediately when changed (no need to click save button)

### Removed

- "Save Settings" button at bottom of settings page (replaced with auto-save)

## [1.1.3] - 2025-11-22

### Added

- Automatically detects user's operating system and CPU architecture and downloads appropriate installer from GitHub releases. Then launches installer and prepares for update
- Multi-Platform Support:
  - Windows: x64 (amd64), ARM64
  - Linux: x64 (amd64), ARM64 (aarch64)
  - macOS: Universal (Intel & Apple Silicon)
- Visual feedback during update download and installation

## [1.1.2] - 2025-11-22

### Added

- Initial release preparation
- OPML import/export functionality
- Feed category organization
- Automatically detect and apply system theme preference
- Better defaults for translation settings
- Version check functionality in Settings → About tab

### Changed

- Simplified update check UI
- Improved theme switching mechanism
- Better handling of translation provider selection

### Fixed

- Various bug fixes and stability improvements
- UI refinements for better user experience
- Theme switching issues between light and dark modes
- Translation default language selection
- Update notification display

## [1.1.0] - 2025-11-20

### Added

- **Initial Public Release** of MrRSS
- **Cross-Platform Support**: Native desktop app for Windows, macOS, and Linux
- **RSS Feed Management**: Add, edit, and delete RSS feeds
- **Article Reading**: Clean, distraction-free reading interface
- **Smart Organization**: Organize feeds into categories
- **Favorites & Reading Tracking**: Save articles and track read/unread status
- **Modern UI**: Clean, responsive interface with dark mode support
- **Auto-Translation**: Translate article titles using translation services or AI-based translation
- **OPML Support**: Import and export feed subscriptions
- **Auto-Update**: Configurable interval for fetching new articles
- **Database Cleanup**: Automatic removal of old articles
- **Multi-Language Support**: English and Chinese interface
- **Theme Support**: Light, dark, and auto (system) themes

---

## Release Notes

### Version Numbering

MrRSS follows [Semantic Versioning](https://semver.org/):

- **MAJOR** version for incompatible API changes
- **MINOR** version for backwards-compatible functionality additions
- **PATCH** version for backwards-compatible bug fixes

### Download

Downloads for all platforms are available on the [GitHub Releases](https://github.com/DevXDojo/MrRSS/releases) page.

### Upgrade Notes

When upgrading from a previous version:

1. Your data (feeds, articles, settings) is preserved in platform-specific directories
2. Database migrations are applied automatically on first launch
3. For major version upgrades, please review the changelog for breaking changes

### Support

- Report bugs: [GitHub Issues](https://github.com/DevXDojo/MrRSS/issues)
- Feature requests: [GitHub Issues](https://github.com/DevXDojo/MrRSS/issues)
- Documentation: [README](README.md)
