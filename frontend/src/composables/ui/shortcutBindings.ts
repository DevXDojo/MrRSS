import { ref } from 'vue';
import { mobileControls } from './useReaderLayout';

export interface KeyboardShortcuts {
  nextArticle: string;
  previousArticle: string;
  nextArticleArrow: string;
  previousArticleArrow: string;
  openArticle: string;
  closeArticle: string;
  toggleReadStatus: string;
  toggleFavoriteStatus: string;
  toggleReadLaterStatus: string;
  openInBrowser: string;
  toggleContentView: string;
  refreshFeeds: string;
  markAllRead: string;
  openSettings: string;
  addFeed: string;
  toggleFeedList: string;
  toggleTicker: string;
  focusSearch: string;
  toggleFilter: string;
  toggleUnreadFilter: string;
  toggleFavoritesFilter: string;
  toggleReadLaterFilter: string;
  goToAllArticles: string;
  goToUnread: string;
  goToFavorites: string;
  goToReadLater: string;
}

export const defaultShortcuts: Readonly<KeyboardShortcuts> = {
  nextArticle: 'j',
  previousArticle: 'k',
  nextArticleArrow: 'ArrowRight',
  previousArticleArrow: 'ArrowLeft',
  openArticle: 'Enter',
  closeArticle: 'Escape',
  toggleReadStatus: 'r',
  toggleFavoriteStatus: 's',
  toggleReadLaterStatus: 'l',
  openInBrowser: 'o',
  toggleContentView: 'v',
  refreshFeeds: 'Shift+r',
  markAllRead: 'Shift+a',
  openSettings: ',',
  addFeed: 'a',
  toggleFeedList: 'b',
  focusSearch: '/',
  toggleFilter: 'f',
  toggleUnreadFilter: 'Alt+r',
  toggleFavoritesFilter: 'Alt+s',
  toggleReadLaterFilter: 'Alt+l',
  goToAllArticles: '1',
  goToUnread: '2',
  goToFavorites: '3',
  goToReadLater: '4',
  toggleTicker: 'Shift+t',
};

export function parseShortcutSettings(value: unknown): KeyboardShortcuts {
  const bindings = { ...defaultShortcuts };
  let saved: unknown;
  try {
    saved = typeof value === 'string' ? JSON.parse(value || '{}') : value;
  } catch {
    return bindings;
  }
  if (!saved || typeof saved !== 'object') return bindings;

  for (const action of Object.keys(bindings) as (keyof KeyboardShortcuts)[]) {
    const binding = (saved as Partial<Record<keyof KeyboardShortcuts, unknown>>)[action];
    if (typeof binding === 'string') bindings[action] = binding;
  }
  return bindings;
}

export function splitShortcutKeys(value: string): string[] {
  if (value === '+') return [value];
  if (value.endsWith('++')) return [...value.slice(0, -2).split('+'), '+'];
  return value.split('+');
}

const shortcutAliases = new Map(
  Object.entries({
    control: 'ctrl',
    '⌃': 'ctrl',
    option: 'alt',
    '⌥': 'alt',
    '⇧': 'shift',
    cmd: 'meta',
    command: 'meta',
    win: 'meta',
    windows: 'meta',
    '⌘': 'meta',
    esc: 'escape',
    return: 'enter',
    '↵': 'enter',
    '␣': 'space',
    '←': 'arrowleft',
    '↑': 'arrowup',
    '→': 'arrowright',
    '↓': 'arrowdown',
  })
);
const shortcutModifiers = new Set(['ctrl', 'alt', 'shift', 'meta']);

export function normalizeShortcut(value: string): string | undefined {
  const text = value
    .trim()
    .normalize('NFKC')
    .toLowerCase()
    .replace(/([⌃⌥⇧⌘])(?=[^+\s])/gu, '$1+')
    .replace(/\s*\+\s*|\s+/gu, '+');
  const parts = splitShortcutKeys(text).map((part) => shortcutAliases.get(part) ?? part);
  const key = parts.pop();
  if (
    !key ||
    shortcutModifiers.has(key) ||
    new Set(parts).size !== parts.length ||
    parts.some((part) => !shortcutModifiers.has(part))
  )
    return undefined;

  return [...parts.sort(), key].join('+');
}

export const shortcutsEnabled = ref(true);
export const shortcuts = ref<KeyboardShortcuts>({ ...defaultShortcuts });

export function withShortcut(
  label: string,
  actions: keyof KeyboardShortcuts | (keyof KeyboardShortcuts)[]
): string {
  if (mobileControls.value || !shortcutsEnabled.value) return label;
  const keys = [
    ...new Set(
      (Array.isArray(actions) ? actions : [actions])
        .map((action) => shortcuts.value[action])
        .filter(Boolean)
    ),
  ];
  return keys.length ? `${label} (${keys.join(' / ')})` : label;
}
