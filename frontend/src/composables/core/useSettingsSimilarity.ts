import { ref, watch, type Ref } from 'vue';
import type { SettingsSimilarityRequest } from '@/utils/settingsSearch';

export function useSettingsSimilarity(request: Readonly<Ref<SettingsSimilarityRequest | null>>) {
  const matchId = ref<string>();
  const searching = ref(false);

  watch(
    request,
    (payload, _previous, onCleanup) => {
      matchId.value = undefined;
      searching.value = Boolean(payload);
      if (!payload) return;

      const controller = new AbortController();
      let disposed = false;
      const debounce = setTimeout(async () => {
        const timeout = setTimeout(() => controller.abort(), 1600);
        try {
          const response = await fetch('/api/settings/search/similarity', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
            signal: controller.signal,
          });
          if (!response.ok) return;
          const data: unknown = await response.json();
          if (
            !controller.signal.aborted &&
            data &&
            typeof data === 'object' &&
            'match' in data &&
            typeof data.match === 'string' &&
            payload.candidates.some(({ id }) => id === data.match)
          ) {
            matchId.value = data.match;
          }
        } catch {
          // A missing or unavailable model leaves the local text results in place.
        } finally {
          clearTimeout(timeout);
          if (!disposed) searching.value = false;
        }
      }, 180);

      onCleanup(() => {
        disposed = true;
        clearTimeout(debounce);
        controller.abort();
      });
    },
    { immediate: true }
  );

  return { matchId, searching };
}
