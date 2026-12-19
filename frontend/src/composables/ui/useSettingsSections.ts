import {
  computed,
  inject,
  onBeforeUnmount,
  provide,
  ref,
  shallowReactive,
  type InjectionKey,
} from 'vue';

interface Section {
  id: string;
  title: string;
  summary?: string;
  primary: boolean;
}

const sectionsKey: InjectionKey<{
  register: (section: Section) => void;
  current: () => string;
  isDetail: () => boolean;
}> = Symbol('settingsSections');

// Keep the actual forms mounted. Switching sections must not reset drafts, trigger
// another fetch or stop autosave while the user is working through a category.
export function provideSettingsSections(enabled: () => boolean) {
  const groups = shallowReactive(new Map<string, Section>());
  const selected = ref('');
  const sections = computed(() => (enabled() && groups.size > 1 ? [...groups.values()] : []));
  const primary = computed(
    () => sections.value.find((group) => group.primary) ?? sections.value[0]
  );
  const detail = computed(() =>
    sections.value.find((group) => group.id === selected.value && group !== primary.value)
  );
  const links = computed(() => sections.value.filter((group) => group !== primary.value));
  const current = computed(() => detail.value?.id ?? primary.value?.id ?? '');

  provide(sectionsKey, {
    register(section) {
      groups.set(section.id, section);
      onBeforeUnmount(() => groups.delete(section.id));
    },
    current: () => current.value,
    isDetail: () => !!detail.value,
  });

  function reveal(target: Element | null) {
    const id = target?.closest<HTMLElement>('[data-section]')?.dataset.section;
    if (id && groups.has(id)) selected.value = id;
  }

  return { links, detail, selected, reveal };
}

export function useSettingsSection(
  id: string,
  props: { title: string; primary: boolean; summary?: string }
) {
  const owner = inject(sectionsKey, null);
  owner?.register({
    id,
    get title() {
      return props.title;
    },
    get summary() {
      return props.summary;
    },
    primary: props.primary,
  });
  return {
    visible: computed(() => !owner?.current() || owner.current() === id),
    isDetail: computed(() => owner?.isDetail() && owner.current() === id),
  };
}
