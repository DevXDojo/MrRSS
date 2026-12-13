/**
 * Composable for settings management
 */
import { ref, type Ref, onMounted, onUnmounted } from 'vue';
import { useI18n } from 'vue-i18n';
import type { SettingsData } from '@/types/settings';
import type { ThemePreference } from '@/stores/app';
import { parseShortcutSettings } from '@/composables/ui/shortcutBindings';
import { generateInitialSettings, parseSettingsData } from './useSettings.generated';

const sharedSettings: Ref<SettingsData> = ref(generateInitialSettings());
let latestFetch = 0;

export function setSettingsFromRawData(data: Record<string, string>) {
  sharedSettings.value = parseSettingsData(data);
}

export function useSettings() {
  const { locale } = useI18n();

  const settings = sharedSettings;

  /**
   * Fetch settings from backend
   */
  async function fetchSettings(): Promise<SettingsData> {
    const request = ++latestFetch;
    const initial = settings.value;
    try {
      const res = await fetch('/api/settings');
      const data = await res.json();

      // The modal replaces the shared object on edit, before debounced autosave runs.
      // Neither a late refresh nor an older concurrent request should reset its controls.
      if (request === latestFetch && settings.value === initial) {
        setSettingsFromRawData(data);
      }

      return settings.value;
    } catch (e) {
      console.error('Error fetching settings:', e);
      throw e;
    }
  }

  /**
   * Apply fetched settings to the app
   */

  function applySettings(data: SettingsData, setTheme: (preference: ThemePreference) => void) {
    // Apply the saved language
    if (data.language) {
      locale.value = data.language;
    }

    // Apply the saved theme
    if (data.theme) {
      setTheme(data.theme as ThemePreference);
    }

    window.dispatchEvent(
      new CustomEvent('shortcuts-changed', {
        detail: { shortcuts: parseShortcutSettings(data.shortcuts) },
      })
    );
  }

  /**
   * Handle settings-updated event
   * Re-fetches settings when backend updates them (e.g., after feed refresh)
   * Skips re-fetching if this is an auto-save event to prevent overwriting user input
   */
  function handleSettingsUpdated(event: Event) {
    const customEvent = event as CustomEvent<{ autoSave?: boolean }>;

    // Skip re-fetching if this is an auto-save event
    // The settings are already up-to-date since we just saved them
    if (customEvent.detail?.autoSave) {
      return;
    }

    fetchSettings().catch((e) => {
      console.error('Error re-fetching settings after update:', e);
    });
  }

  // Listen for settings-updated events
  onMounted(() => {
    window.addEventListener('settings-updated', handleSettingsUpdated);
  });

  onUnmounted(() => {
    window.removeEventListener('settings-updated', handleSettingsUpdated);
  });

  return {
    settings,
    fetchSettings,
    applySettings,
  };
}
