import { shallowRef } from 'vue';

const storageKey = 'mrrss.settingsUsage.v1';
const maxEntries = 96;
const repeatWindow = 2_000;
const visitGap = 30 * 60 * 1_000;
const halfLife = 30 * 24 * 60 * 60 * 1_000;
const minimumFrequentVisits = 3;
const frequentLifetime = 2 * halfLife;

interface UsageEntry {
  count: number;
  lastUsed: number;
  visits: number;
  lastVisitAt: number;
}

function score(entry: Pick<UsageEntry, 'count' | 'lastUsed'>, now: number) {
  return entry.count * Math.pow(2, -Math.max(0, now - entry.lastUsed) / halfLife);
}

function readUsage(ids: ReadonlySet<string>, now: number): Map<string, UsageEntry> {
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(storageKey) ?? '{}');
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return new Map();

    const entries = new Map<string, UsageEntry>();
    for (const [id, value] of Object.entries(raw as Record<string, unknown>)) {
      if (
        ids.has(id) &&
        value &&
        typeof value === 'object' &&
        'count' in value &&
        typeof value.count === 'number' &&
        value.count > 0 &&
        value.count <= 100 &&
        'lastUsed' in value &&
        typeof value.lastUsed === 'number' &&
        value.lastUsed > 0 &&
        value.lastUsed <= now
      ) {
        // Older records counted edits but did not distinguish settings visits.
        const visits = 'visits' in value ? value.visits : undefined;
        const lastVisitAt = 'lastVisitAt' in value ? value.lastVisitAt : undefined;
        const validVisits =
          typeof visits === 'number' &&
          Number.isInteger(visits) &&
          visits > 0 &&
          visits <= 100 &&
          typeof lastVisitAt === 'number' &&
          lastVisitAt > 0 &&
          lastVisitAt <= value.lastUsed;
        entries.set(id, {
          count: value.count,
          lastUsed: value.lastUsed,
          visits: validVisits ? visits : 0,
          lastVisitAt: validVisits ? lastVisitAt : 0,
        });
      }
    }
    return entries;
  } catch {
    return new Map();
  }
}

export function useSettingsUsage(ids: ReadonlySet<string>) {
  const history = shallowRef(readUsage(ids, Date.now()));
  const usedThisVisit = new Set<string>();

  function record(idsUsed: readonly string[]) {
    const now = Date.now();
    // Merge the latest browser-local history so a second window can contribute.
    const updated = readUsage(ids, now);
    for (const [id, previous] of history.value) {
      if (previous.lastUsed > (updated.get(id)?.lastUsed ?? 0)) updated.set(id, previous);
    }

    let changed = false;
    for (const id of new Set(idsUsed)) {
      if (!ids.has(id)) continue;
      const previous = updated.get(id);
      const previousVisitAt = previous?.lastVisitAt ?? 0;
      const previousVisits =
        now - previousVisitAt <= frequentLifetime ? (previous?.visits ?? 0) : 0;
      const lastVisitAt = previousVisits ? previousVisitAt : 0;
      const newVisit = !usedThisVisit.has(id) && (!lastVisitAt || now - lastVisitAt >= visitGap);
      usedThisVisit.add(id);
      if (previous && now - previous.lastUsed < repeatWindow) continue;
      updated.set(id, {
        count: previous ? Math.min(100, 1 + score(previous, now)) : 1,
        lastUsed: now,
        visits: Math.min(100, previousVisits + Number(newVisit)),
        lastVisitAt: newVisit ? now : lastVisitAt,
      });
      changed = true;
    }
    if (!changed) return;

    history.value = new Map(
      [...updated].sort(([, a], [, b]) => score(b, now) - score(a, now)).slice(0, maxEntries)
    );
    try {
      localStorage.setItem(storageKey, JSON.stringify(Object.fromEntries(history.value)));
    } catch {
      // Settings search and suggestions still work for the current session.
    }
  }

  function usageScore(id: string, now: number) {
    const entry = history.value.get(id);
    return entry ? score(entry, now) : 0;
  }

  function frequentIds(now: number) {
    return [...history.value]
      .filter(
        ([, entry]) =>
          entry.visits >= minimumFrequentVisits && now - entry.lastVisitAt <= frequentLifetime
      )
      .map(([id, entry]) => ({
        id,
        strength: score({ count: entry.visits, lastUsed: entry.lastVisitAt }, now),
      }))
      .sort((a, b) => b.strength - a.strength)
      .map(({ id }) => id);
  }

  return { record, usageScore, frequentIds };
}
