import { afterEach, describe, expect, it, vi } from 'vitest';
import { useSettingsUsage } from './useSettingsUsage';

const theme = 'general:setting.general.theme';
const proxy = 'network:setting.network.enableProxy';
const known = new Set([theme, proxy]);
const minute = 60 * 1000;

afterEach(() => {
  vi.useRealTimers();
  localStorage.clear();
});

describe('local settings suggestions', () => {
  it('persists only known controls and coalesces repeated edits', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T12:00:00Z'));
    const usage = useSettingsUsage(known);
    usage.record([theme, theme, 'private query or credential']);
    usage.record([theme]);
    expect(usage.usageScore(theme, Date.now())).toBe(1);
    vi.advanceTimersByTime(3000);
    usage.record([theme, proxy]);

    const reopened = useSettingsUsage(known);
    expect(reopened.usageScore(theme, Date.now())).toBeGreaterThan(
      reopened.usageScore(proxy, Date.now())
    );
    expect(JSON.stringify(localStorage)).not.toContain('private query or credential');
  });

  it('ignores corrupted history and weights recent usage', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T12:00:00Z'));
    localStorage.setItem('mrrss.settingsUsage.v1', '{');
    const usage = useSettingsUsage(known);
    expect(usage.usageScore(theme, Date.now())).toBe(0);
    usage.record([theme]);
    vi.advanceTimersByTime(30 * 24 * 60 * 60 * 1000);
    usage.record([proxy]);
    expect(usage.usageScore(theme, Date.now())).toBeCloseTo(0.5);
    expect(usage.usageScore(proxy, Date.now())).toBe(1);
  });

  it('uses separate visits, rather than repeated edits or quick reopenings, for suggestions', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T12:00:00Z'));
    const firstVisit = useSettingsUsage(known);
    firstVisit.record([theme]);
    vi.advanceTimersByTime(40 * minute);
    firstVisit.record([theme]);
    expect(firstVisit.frequentIds(Date.now())).toEqual([]);

    const laterVisit = useSettingsUsage(known);
    laterVisit.record([theme]);
    vi.advanceTimersByTime(minute);
    useSettingsUsage(known).record([theme]);
    expect(useSettingsUsage(known).frequentIds(Date.now())).toEqual([]);

    vi.advanceTimersByTime(40 * minute);
    useSettingsUsage(known).record([theme]);
    expect(useSettingsUsage(known).frequentIds(Date.now())).toEqual([theme]);

    vi.advanceTimersByTime(61 * 24 * 60 * minute);
    const afterBreak = useSettingsUsage(known);
    afterBreak.record([theme]);
    expect(afterBreak.frequentIds(Date.now())).toEqual([]);
  });

  it('preserves the search ranking from older records without treating edit counts as visits', () => {
    const now = Date.now();
    localStorage.setItem(
      'mrrss.settingsUsage.v1',
      JSON.stringify({ [theme]: { count: 20, lastUsed: now } })
    );
    const usage = useSettingsUsage(known);
    expect(usage.usageScore(theme, now)).toBe(20);
    expect(usage.frequentIds(now)).toEqual([]);
  });
});
