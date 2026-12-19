/// <reference lib="es2022.intl" />

import {
  settingsSearchCatalog,
  shortcutSearchLabels,
  type SettingsSearchEntry,
} from '@/config/settingsSearch';
import {
  defaultShortcuts,
  normalizeShortcut,
  type KeyboardShortcuts,
} from '@/composables/ui/shortcutBindings';
import { settingsSearchIntents } from '@/config/settingsSearchIntents';
import {
  findRelatedSettings,
  hasSettingFailure,
  hasSettingGoal,
  type SettingsSearchContext,
} from '@/config/settingsSearchRelations';
import { settingsSearchTerms } from '@/config/settingsSearchTerms';
import type { TabName } from '@/types/settings';

const languages = ['en-US', 'zh-CN'] as const;
const exactNameScore = 170;
const clauseMatchScore = 108;
const sentenceSeparators = /[;；。!?！？\n]+|\.(?=\s|$)|\bbut\b|但是|不过|但(?=我|还|也|想)/iu;
const conjunctions =
  /[,、，]+|\b(?:and|or|also)\b|以及|并且|另外|同时|然后|和|或者|或(?!许)|[再并](?=把|切|调|开|关|导入|导出|设置)/iu;
const toggleCommand =
  /^(?:启用|开启|打开|停用|禁用|关闭|关掉|(?:enable|disable|turn on|turn off)\b)\s*/u;
const locationPrompt =
  /^(?:(?:我)?(?:在?(?:哪里|哪儿)|怎么(?:才能)?找到)|where (?:can|do) i(?: find)?\b)\s*/u;
const shortcutActions = new Set<string>(Object.keys(shortcutSearchLabels));
type Translate = (key: string, locale?: string, params?: Record<string, string>) => string;

const segmenter =
  typeof Intl.Segmenter === 'function' ? new Intl.Segmenter('zh', { granularity: 'word' }) : null;
const han = /\p{Script=Han}/u;
const hanPhrase = /^\p{Script=Han}+$/u;
const fillers = new Set(
  'a an the i me my we our it its this that these those can could would should do does did how where what which is are was were be been please want need like to for of in on at with by from as use using make get set setting settings change adjust configure find turn enable disable switch some just after before when only once every more less up down not dont don t s'.split(
    ' '
  )
);
const chineseFillers =
  /(?:请问|我想要?|我要|我希望|我不想|能不能|可不可以|有没有办法|怎么办|怎么(?:才能|设置|修改|更改)?|如何(?:设置|修改|更改)?|哪里(?:可以)?|在哪(?:儿|里)?|切(?:换)?[到成]|帮我|请帮|可以|一下|能否|什么地方|找到|的操作$|的|了|吗|呢)/g;
const chineseStopwords = new Set([
  '我',
  '把',
  '将',
  '让',
  '可',
  '想',
  '改',
  '调',
  '用',
  '设置',
  '启用',
  '开启',
  '关闭',
]);

function normalize(value: string) {
  return value
    .normalize('NFKD')
    .replace(/\p{Mark}/gu, '')
    .toLowerCase()
    .replace(/[’']/g, '')
    .replace(/[^\p{Letter}\p{Number}]+/gu, ' ')
    .trim();
}

function normalizePhrase(text: string) {
  return text
    .replace(/(?<=\p{Script=Han}) (?=\p{Script=Han})/gu, '')
    .replace(/(?<=\p{Script=Han})(?=[a-z0-9])|(?<=[a-z0-9])(?=\p{Script=Han})/gu, ' ');
}

function keywordTokens(text: string): string[] {
  const parts = text.replace(chineseFillers, ' ').match(/\p{Script=Han}+|[a-z0-9]+/gu) ?? [];
  return [
    ...new Set(
      parts.flatMap((part) => {
        if (!han.test(part)) {
          return fillers.has(part) || /^\d+$/.test(part)
            ? []
            : [part.replace(/(?:ies|(?<=[a-z]{4})s)$/u, (suffix) => (suffix === 'ies' ? 'y' : ''))];
        }
        const words = segmenter
          ? Array.from(segmenter.segment(part), (segment) => segment.segment)
          : Array.from(part, (char, index) => part.slice(index, index + 2) || char);
        return words.filter((word) => !chineseStopwords.has(word));
      })
    ),
  ];
}

interface SearchText {
  text: string;
  phrase: string;
  tokens: Set<string>;
  compact: string;
}

function searchText(value: string): SearchText {
  const text = normalize(value);
  return {
    text,
    phrase: normalizePhrase(text),
    tokens: new Set(keywordTokens(text)),
    compact: text.replace(/\s/g, ''),
  };
}

interface SearchField extends SearchText {
  weight: number;
}

export interface SettingsSearchResult {
  id: string;
  tab: TabName;
  target: string | undefined;
  fallback: string[];
  label: string;
  path: string;
  shortcut?: string;
  hintKey?: string;
  entry: SettingsSearchEntry;
}

interface IndexedSetting extends SettingsSearchResult {
  fields: SearchField[];
  context: SearchText[];
  shortcutKey?: string;
}

interface RankedSetting {
  result: SettingsSearchResult;
  score: number;
  complete?: boolean;
}

function controlScope({ tab, entry }: SettingsSearchResult) {
  return entry.parent ? [tab, entry.parent, entry.option].join(':') : undefined;
}

function clearClauseScope(matches: readonly RankedSetting[]) {
  const [best] = matches;
  if (!best?.complete) return undefined;
  const scope = controlScope(best.result);
  const competingMatch = matches.some(
    ({ result, score, complete }) =>
      complete && score >= best.score - 12 && controlScope(result) !== scope
  );
  return competingMatch ? undefined : scope;
}

export function buildSettingsSearchIndex(
  tabLabels: Record<TabName, string>,
  translate: Translate,
  desktop: boolean,
  shortcuts: Readonly<KeyboardShortcuts> = defaultShortcuts,
  mobile = false
): IndexedSetting[] {
  const index: IndexedSetting[] = [];

  for (const [tab, tabLabel] of Object.entries(tabLabels) as Array<[TabName, string]>) {
    if (mobile && tab === 'shortcuts') continue;
    const catalog = settingsSearchCatalog[tab].map((entry) => {
      if (!mobile) return entry;
      if (entry.label === 'setting.typography.layoutMode') {
        return { ...entry, options: entry.options?.filter((option) => option !== 'setting.typography.layoutModeTable') };
      }
      if (entry.label === 'setting.reading.relativeTime') {
        return { ...entry, description: 'setting.reading.relativeTimeMobile' };
      }
      return entry;
    });
    const entries = catalog.some(({ label }) => label === tabLabel)
      ? catalog
      : [{ id: 'tab', label: tabLabel, indirect: true, groupOnly: true }, ...catalog];
    const byId = new Map(entries.map((entry) => [entry.id ?? entry.label, entry]));
    const title = (entry: SettingsSearchEntry, locale?: string) =>
      translate(entry.label, locale, {
        ...entry.params,
        ...Object.fromEntries(
          Object.entries(entry.paramLabels ?? {}).map(([name, key]) => [
            name,
            translate(key, locale),
          ])
        ),
      });

    for (const entry of entries) {
      const id = entry.id ?? entry.label;
      const parents: SettingsSearchEntry[] = [];
      let parent = entry.parent ? byId.get(entry.parent) : undefined;
      while (parent && parent !== entry && !parents.includes(parent)) {
        parents.push(parent);
        parent = parent.parent ? byId.get(parent.parent) : undefined;
      }
      if ([entry, ...parents].some((item) =>
        (item.desktop && (!desktop || mobile)) || (mobile && item.hideOnMobile)
      )) continue;
      const rootToParent = [...parents].reverse();
      const path = (locale?: string) =>
        [
          translate(tabLabel, locale),
          ...rootToParent.flatMap((item) =>
            item.option
              ? [translate(item.option, locale), title(item, locale)]
              : [title(item, locale)]
          ),
          ...(entry.option ? [translate(entry.option, locale)] : []),
        ].filter((label, i, labels) => i === 0 || label !== labels[i - 1]);

      const localized = (key: string) => languages.map((language) => translate(key, language));
      const field = (value: string, weight: number): SearchField => ({
        ...searchText(value),
        weight,
      });
      const settingKeys =
        typeof entry.setting === 'string' ? [entry.setting] : (entry.setting ?? []);
      const terms = settingsSearchTerms[id] ?? [];
      const action = id.startsWith('shortcut.') ? id.slice('shortcut.'.length) : '';
      const shortcut = shortcutActions.has(action)
        ? shortcuts[action as keyof typeof shortcutSearchLabels]
        : undefined;

      index.push({
        id: tab + ':' + id,
        tab,
        target: entry.indirect ? undefined : id,
        fallback: parents.filter((item) => !item.indirect).map((item) => item.id ?? item.label),
        label: title(entry),
        path: path().join(' › '),
        shortcut: shortcut || undefined,
        shortcutKey: shortcut ? normalizeShortcut(shortcut) : undefined,
        entry,
        fields: [
          ...languages.map((language) => field(title(entry, language), 100)),
          ...terms.map((term) => field(term, 96)),
          ...settingKeys.map((key) => field(key, 94)),
          ...(entry.options ?? []).flatMap((key) =>
            localized(key).map((value) => field(value, 82))
          ),
          ...(entry.literals ?? []).map((term) => field(term, 78)),
          ...(entry.description
            ? localized(entry.description).map((value) => field(value, 56))
            : []),
        ],
        context: [
          ...languages.flatMap((language) => path(language).map(searchText)),
          ...parents.flatMap((item) => (item.literals ?? []).map(searchText)),
        ],
      });
    }
  }

  return index;
}

function nearWord(first: string, second: string, minLength = 4): boolean {
  if (first.length < minLength || second.length < 4 || Math.abs(first.length - second.length) > 1)
    return false;
  const mismatch = Array.from(first).findIndex((letter, index) => letter !== second[index]);
  if (mismatch < 0) return second.length === first.length + 1;
  const left = first.slice(mismatch);
  const right = second.slice(mismatch);
  if (first.length !== second.length) {
    return (
      left.slice(Number(left.length > right.length)) ===
      right.slice(Number(right.length > left.length))
    );
  }
  return (
    left.slice(1) === right.slice(1) ||
    (left[0] === right[1] && left[1] === right[0] && left.slice(2) === right.slice(2))
  );
}

function includesToken(text: SearchText, token: string): boolean {
  return text.tokens.has(token) || (han.test(token) && text.compact.includes(token));
}

function boundedPhrase(phrase: string): string {
  return (/^[a-z0-9]/u.test(phrase) ? ' ' : '') + phrase + (/[a-z0-9]$/u.test(phrase) ? ' ' : '');
}

// A short query can name a control in one language and qualify it in another,
// or combine a control name with a description, option, or breadcrumb.
function combinedKeywordRank(
  tokens: readonly string[],
  candidate: IndexedSetting,
  contextMatches: ReadonlySet<string>
): number {
  if (tokens.length < 2 || tokens.length > 5) return 0;

  let hasLabelMatch = false;
  let quality = 0;
  for (const token of tokens) {
    const field = candidate.fields.find((item) => includesToken(item, token));
    if (field && field.weight >= 78) {
      hasLabelMatch ||= field.weight === 100;
      quality += field.weight;
    } else if (contextMatches.has(token)) {
      quality += 68;
    } else if (field) {
      quality += field.weight;
    } else {
      return 0;
    }
  }
  if (!hasLabelMatch) return 0;

  // Keep whole phrases ahead of tokens collected across fields.
  return 80 + Math.round((quality / tokens.length) * 0.6);
}

function rank(query: SearchText, tokens: readonly string[], candidate: IndexedSetting) {
  const phrase = boundedPhrase(query.phrase);
  const fuzzyChineseQuery = hanPhrase.test(query.compact);
  const contextMatches = new Set(
    tokens.filter((token) => candidate.context.some((item) => includesToken(item, token)))
  );
  let best = combinedKeywordRank(tokens, candidate, contextMatches);
  let complete = best > 0;

  for (const field of candidate.fields) {
    if (field.text === query.text) {
      best = Math.max(best, 80 + field.weight);
      complete = true;
      continue;
    }
    if (field.weight >= 78 && ` ${field.phrase} `.includes(phrase)) {
      best = Math.max(best, 48 + field.weight + Math.min(query.compact.length, 12));
      complete = true;
    }
    if (
      field.weight >= 90 &&
      fuzzyChineseQuery &&
      hanPhrase.test(field.compact) &&
      nearWord(query.compact, field.compact)
    ) {
      best = Math.max(best, 34 + field.weight);
    }

    if (tokens.length === 0) continue;
    let matched = 0;
    let fromContext = 0;
    let approximate = 0;
    for (const token of tokens) {
      if (includesToken(field, token)) matched++;
      else if (contextMatches.has(token)) fromContext++;
      else if (
        !han.test(token) &&
        field.weight >= 90 &&
        [...field.tokens].some(
          (word) =>
            (token.length >= 3 && word.startsWith(token)) ||
            nearWord(token, word, tokens.length > 1 ? 3 : 4)
        )
      )
        approximate++;
    }
    if (matched + approximate === 0) continue;
    const direct = matched + approximate * 0.72;
    const coverage = (direct + fromContext * 0.75) / tokens.length;
    if (coverage < 0.54 || (field.weight < 78 && matched < Math.min(2, tokens.length))) continue;

    const specificity = direct / Math.max(field.tokens.size, direct);
    const score = field.weight * 0.52 + coverage * 45 + specificity * 20 + Math.min(direct, 6) * 4;
    best = Math.max(best, Math.round(score));
  }
  return { score: best, complete };
}

export function findSettings(
  index: readonly IndexedSetting[],
  input: string,
  usageScore: (id: string) => number = () => 0,
  context?: SettingsSearchContext
): SettingsSearchResult[] {
  const query = input.slice(0, 240);
  const key = normalizeShortcut(query);
  if (key) {
    const shortcuts = index.filter((item) => item.shortcutKey === key);
    if (shortcuts.length) return shortcuts;
  }

  const rankFor = (value: string, inheritToggle = false): RankedSetting[] => {
    const query = searchText(value);
    if (!query.text) return [];
    const name = query.text
      .replace(locationPrompt, '')
      .replace(/的操作$/u, '')
      .trim();
    const lexicalQuery = name && name !== query.text ? searchText(name) : query;
    const diagnosisClauses = value
      .split(sentenceSeparators)
      .flatMap((part) => part.split(/[,、，]+|\band\b/iu))
      .map(normalize);
    const intentScores = new Map<string, number>();
    for (const { id, all, exclude } of settingsSearchIntents) {
      if (!exclude?.test(query.text) && all.every((pattern) => pattern.test(query.text))) {
        intentScores.set(id, Math.max(intentScores.get(id) ?? 0, 145 + all.length));
      }
    }
    const tokens = [...lexicalQuery.tokens];
    const mixedKeywords =
      tokens.some((token) => han.test(token)) && tokens.some((token) => !han.test(token));
    const matches = index.map((result) => {
      const { score, complete } = rank(lexicalQuery, tokens, result);
      const intent = intentScores.get(result.id) ?? 0;
      const lexicalScore = lexicalQuery === query ? score : Math.min(score, exactNameScore - 1);
      return { result, score: Math.max(lexicalScore, intent), complete, intent };
    });
    // Keep partial matches as a fallback when no setting accounts for both languages.
    const requireComplete = mixedKeywords && matches.some(({ complete }) => complete);
    const ranked = matches
      .filter(
        ({ score, complete, intent }) => score >= 83 && (!requireComplete || complete || intent)
      )
      .sort(
        (a, b) =>
          b.score - a.score ||
          usageScore(b.result.id) - usageScore(a.result.id) ||
          a.result.label.length - b.result.label.length
      );
    const exact = (ranked[0]?.score ?? 0) >= exactNameScore;
    if (exact && (!inheritToggle || !ranked[0].result.entry.groupOnly)) return ranked;

    // When a command names a section, favor its one enable/disable control.
    // This also handles a shared command in "enable translation and summary".
    if (inheritToggle || toggleCommand.test(query.text)) {
      const subject = query.text.replace(toggleCommand, '');
      const section = index.find(
        ({ entry, fields }) =>
          entry.groupOnly && fields.some(({ weight, text }) => weight === 100 && text === subject)
      );
      if (section) {
        const controls = index.filter(
          ({ tab, entry }) =>
            tab === section.tab &&
            entry.parent === (section.entry.id ?? section.entry.label) &&
            typeof entry.setting === 'string' &&
            entry.setting.endsWith('_enabled')
        );
        if (controls.length === 1) {
          const [result] = controls;
          return [
            { result, score: exactNameScore - 1, complete: true },
            ...ranked.filter(
              (item) => item.result.id !== result.id && item.result.id !== section.id
            ),
          ];
        }
      }
    }
    if (exact) return ranked;

    const related = findRelatedSettings(diagnosisClauses, context);
    if (related.length) {
      return related.flatMap(({ id, hintKey }, position) => {
        const result = index.find((item) => item.id === id);
        return result ? [{ result: { ...result, hintKey }, score: 169 - position }] : [];
      });
    }
    // Any named control can use the catalog's dependency path, including
    // settings without a dedicated workflow or troubleshooting entry.
    const hasFailure = diagnosisClauses.some(hasSettingFailure);
    const taskClauses = diagnosisClauses
      .filter((clause) => hasSettingFailure(clause) || hasSettingGoal(clause))
      .map((clause) => ` ${normalizePhrase(clause)} `);
    const named = ranked.find(
      ({ result }) =>
        !result.entry.groupOnly &&
        result.fields.some(
          ({ phrase, text, weight }) =>
            weight === 100 &&
            text.length >= 3 &&
            taskClauses.some((clause) => clause.includes(boundedPhrase(phrase)))
        )
    );
    if (!named || (!hasFailure && named !== ranked[0])) return ranked;
    const expanded: RankedSetting[] = [{ ...named, score: 169 }];
    for (const [offset, target] of named.result.fallback.entries()) {
      const parent = index.find(
        (entry) => entry.target === target && entry.tab === named.result.tab
      );
      if (parent && (hasFailure || !parent.entry.groupOnly)) {
        expanded.push({ result: parent, score: 168 - offset });
      }
    }
    const expandedIds = new Set(expanded.map(({ result }) => result.id));
    return [...expanded, ...ranked.filter(({ result }) => !expandedIds.has(result.id))];
  };

  const full = rankFor(query);
  const clauses = query
    .split(sentenceSeparators)
    .flatMap((sentence) => {
      const parts = sentence.split(conjunctions).filter((part) => part.trim());
      const inheritToggle = toggleCommand.test(normalize(parts[0] ?? ''));
      return parts.map((value) => ({ value, inheritToggle }));
    })
    .slice(0, 5);
  if (clauses.length < 2 || (full[0]?.score ?? 0) >= exactNameScore)
    return full.map(({ result }) => result);
  const matches = clauses
    .map(({ value, inheritToggle }) => rankFor(value, inheritToggle))
    .filter((results) => (results[0]?.score ?? 0) >= clauseMatchScore);
  if (matches.length < 2) return full.map(({ result }) => result);

  // A qualified clause can disambiguate a neighboring control in the same section,
  // such as the password in "Miniflux username and password".
  const scopes = matches.map(clearClauseScope);
  const explicitScopes = new Set(scopes.filter((scope) => scope !== undefined));
  const primary = matches.map((results, index) => {
    const [best] = results;
    if (scopes[index] || !explicitScopes.size) return best;
    const compatible = results.filter(({ result, score, complete }) => {
      const scope = controlScope(result);
      return complete && score >= best.score - 30 && scope && explicitScopes.has(scope);
    });
    const [first] = compatible;
    if (!first) return best;
    return compatible.every(({ result }) => controlScope(result) === controlScope(first.result))
      ? first
      : best;
  });
  const sharedScope = explicitScopes.size === 1 ? controlScope(primary[0].result) : undefined;
  const scopedQuery =
    sharedScope &&
    primary.every(({ result, complete }) => complete && controlScope(result) === sharedScope);
  const confirmed = matches.length === clauses.length && primary.every(({ complete }) => complete);
  const ordered = [
    ...primary,
    ...full.filter(({ result }) => !confirmed || result.hintKey),
    ...matches.flatMap((results, index) => {
      if (!confirmed) return results;
      const chosen = primary[index];
      const scope = controlScope(chosen.result);
      return results.filter(
        ({ result, score, complete }) =>
          complete && score >= chosen.score - 12 && (!scope || controlScope(result) === scope)
      );
    }),
  ];
  const unique = new Map<string, SettingsSearchResult>();
  for (const { result } of ordered) {
    if (scopedQuery && !result.hintKey && controlScope(result) !== sharedScope) continue;
    const existing = unique.get(result.id);
    if (!existing || (!existing.hintKey && result.hintKey)) unique.set(result.id, result);
  }
  return [...unique.values()];
}

export interface SettingsSimilarityRequest {
  query: string;
  candidates: { id: string; phrases: string[]; context: string[] }[];
}

/** Only ask the model about settings for which the query supplies some evidence. */
export function buildSettingsSimilarityRequest(
  index: readonly IndexedSetting[],
  input: string
): SettingsSimilarityRequest | null {
  const query = input.trim().slice(0, 240);
  const normalized = searchText(query);
  if (normalized.compact.length < 6 || normalized.tokens.size < 2) return null;

  const candidates = settingsSearchIntents
    .filter(({ all, exclude, semanticFallback }) => {
      if (exclude?.test(normalized.text) || (all.length < 3 && !semanticFallback)) return false;
      if (semanticFallback instanceof RegExp && !semanticFallback.test(normalized.text))
        return false;
      return all.filter((pattern) => pattern.test(normalized.text)).length === all.length - 1;
    })
    .sort((a, b) => b.all.length - a.all.length)
    .flatMap(({ id }) => {
      const setting = index.find((entry) => entry.id === id);
      if (!setting) return [];
      const fields = setting.fields
        .filter(({ text, weight }) => text.length > 0 && weight !== 94)
        .slice(0, 24);
      return [
        {
          id,
          phrases: fields
            .filter(({ weight }) => weight >= 90)
            .map(({ text }) => text.slice(0, 240)),
          context: fields.filter(({ weight }) => weight < 90).map(({ text }) => text.slice(0, 240)),
        },
      ];
    })
    .slice(0, 8);

  return candidates.length ? { query, candidates } : null;
}
