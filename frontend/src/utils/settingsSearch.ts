/// <reference lib="es2022.intl" />

import { settingsSearchCatalog, type SettingsSearchEntry } from '@/config/settingsSearch';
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
  /(?:请问|我想要?|我要|我希望|我不想|能不能|可不可以|有没有办法|怎么办|怎么(?:才能|设置|修改|更改)?|如何(?:设置|修改|更改)?|哪里(?:可以)?|在哪(?:儿|里)?|切(?:换)?[到成]|帮我|请帮|可以|一下|能否|什么地方|的|了|吗|呢)/g;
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
  tokens: Set<string>;
  compact: string;
}

function searchText(value: string): SearchText {
  const text = normalize(value);
  return {
    text,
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
  hintKey?: string;
  entry: SettingsSearchEntry;
}

interface IndexedSetting extends SettingsSearchResult {
  fields: SearchField[];
  context: SearchText[];
}

export function buildSettingsSearchIndex(
  tabLabels: Record<TabName, string>,
  translate: Translate,
  desktop: boolean
): IndexedSetting[] {
  const index: IndexedSetting[] = [];

  for (const [tab, tabLabel] of Object.entries(tabLabels) as Array<[TabName, string]>) {
    const catalog = settingsSearchCatalog[tab];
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
      if (!desktop && [entry, ...parents].some((item) => item.desktop)) continue;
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

      index.push({
        id: tab + ':' + id,
        tab,
        target: entry.indirect ? undefined : id,
        fallback: parents.filter((item) => !item.indirect).map((item) => item.id ?? item.label),
        label: title(entry),
        path: path().join(' › '),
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
        context: languages.flatMap((language) => path(language).map(searchText)),
      });
    }
  }

  return index;
}

function nearWord(first: string, second: string): boolean {
  if (first.length < 4 || second.length < 4 || Math.abs(first.length - second.length) > 1)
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

function rank(query: SearchText, candidate: IndexedSetting): number {
  const tokens = [...query.tokens];
  const chineseQuery = han.test(query.text);
  const fuzzyChineseQuery = hanPhrase.test(query.compact);
  let best = 0;

  for (const field of candidate.fields) {
    if (field.text === query.text) {
      best = Math.max(best, 80 + field.weight);
      continue;
    }
    // Keep short Latin terms on word boundaries ('ai' should not match 'mail').
    const containsPhrase = chineseQuery
      ? field.compact.includes(query.compact)
      : (' ' + field.text + ' ').includes(' ' + query.text + ' ');

    if (containsPhrase && field.weight >= 78) {
      best = Math.max(best, 48 + field.weight + Math.min(query.compact.length, 12));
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
      else if (candidate.context.some((item) => includesToken(item, token))) fromContext++;
      else if (
        !han.test(token) &&
        field.weight >= 90 &&
        [...field.tokens].some(
          (word) => (token.length >= 3 && word.startsWith(token)) || nearWord(token, word)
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
  return best;
}

export function findSettings(
  index: readonly IndexedSetting[],
  input: string,
  usageScore: (id: string) => number = () => 0,
  context?: SettingsSearchContext
): SettingsSearchResult[] {
  const rankFor = (value: string) => {
    const query = searchText(value);
    if (!query.text) return [];
    const diagnosisClauses = value
      .split(/[,;，；。!?！？\n]+|\b(?:and|but)\b|但是|不过/iu)
      .map(normalize);
    const related = findRelatedSettings(diagnosisClauses, context);
    if (related.length) {
      return related.flatMap(({ id, hintKey }, position) => {
        const result = index.find((item) => item.id === id);
        return result ? [{ result: { ...result, hintKey }, score: 169 - position }] : [];
      });
    }
    const intentScores = new Map<string, number>();
    for (const { id, all, exclude } of settingsSearchIntents) {
      if (!exclude?.test(query.text) && all.every((pattern) => pattern.test(query.text))) {
        intentScores.set(id, Math.max(intentScores.get(id) ?? 0, 145 + all.length));
      }
    }
    const ranked = index
      .map((result) => ({
        result,
        score: Math.max(rank(query, result), intentScores.get(result.id) ?? 0),
      }))
      .filter(({ score }) => score >= 83)
      .sort(
        (a, b) =>
          b.score - a.score ||
          usageScore(b.result.id) - usageScore(a.result.id) ||
          a.result.label.length - b.result.label.length
      );
    // Any named control can use the catalog's dependency path, including
    // settings without a dedicated workflow or troubleshooting entry.
    const hasFailure = diagnosisClauses.some(hasSettingFailure);
    const taskClauses = diagnosisClauses.filter(
      (clause) => hasSettingFailure(clause) || hasSettingGoal(clause)
    );
    const named = ranked.find(
      ({ result }) =>
        !result.entry.groupOnly &&
        result.fields.some(
          ({ text, weight }) =>
            weight === 100 &&
            text.length >= 3 &&
            taskClauses.some(
              (clause) =>
                clause.includes(text) &&
                (han.test(text) || (' ' + clause + ' ').includes(' ' + text + ' '))
            )
        )
    );
    if (!named || (!hasFailure && named !== ranked[0])) return ranked;
    const expanded = [{ ...named, score: 169 }];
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

  const query = input.slice(0, 240);
  const full = rankFor(query);
  const clauses = query
    .split(
      /[,;、，；\n]+|\b(?:and|also)\b|以及|并且|另外|同时|然后|和|[再并](?=把|切|调|开|关|导入|导出|设置)/iu
    )
    .slice(0, 5);
  if (clauses.length < 2 || (full[0]?.score ?? 0) >= 170) return full.map(({ result }) => result);
  const matches = clauses.map(rankFor).filter((results) => (results[0]?.score ?? 0) >= 108);
  if (matches.length < 2) return full.map(({ result }) => result);
  const ordered = [
    ...matches.flatMap((results) => results.slice(0, 1)),
    ...full,
    ...matches.flatMap((results) => results.slice(1)),
  ];
  return [...new Map(ordered.map(({ result }) => [result.id, result])).values()];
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
