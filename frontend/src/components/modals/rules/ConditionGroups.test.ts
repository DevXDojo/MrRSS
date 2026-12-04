import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { expect, it } from 'vitest';
import en from '@/i18n/locales/en';
import type { FilterCondition } from '@/types/filter';
import ConditionGroups from './ConditionGroups.vue';

it('folds AND conditions into groups and updates the original row when the connector changes', async () => {
  const condition = (id: number, logic: FilterCondition['logic']): FilterCondition => ({
    id,
    logic,
    negate: false,
    field: 'article_title',
    value: String(id),
    values: [],
  });
  const conditions = [condition(1, null), condition(2, null), condition(3, 'and')];
  const wrapper = mount(ConditionGroups, {
    props: { conditions },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })] },
  });

  expect(wrapper.findAll('.group-label')).toHaveLength(1);
  expect(wrapper.findAll('.group-join')).toHaveLength(1);
  const connector = wrapper.get('.group-join button');
  await connector.trigger('click');
  expect(wrapper.emitted('update:logic')).toEqual([[1, 'and']]);

  await wrapper.setProps({ conditions: [conditions[0], condition(2, 'and'), conditions[2]] });
  expect(wrapper.findAll('.group-join')).toHaveLength(0);
  expect(wrapper.findAll('.condition-join')).toHaveLength(2);
  expect(wrapper.get('.condition-join button').element).toBe(connector.element);
});
