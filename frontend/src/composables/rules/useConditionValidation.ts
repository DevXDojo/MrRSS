import { nextTick, ref, useId, type Ref } from 'vue';
import { isMultiSelectField, type Condition } from './useRuleOptions';

function hasValue(condition: Condition): boolean {
  return (
    Boolean(condition.value?.trim()) ||
    (isMultiSelectField(condition.field) && Boolean(condition.values?.length))
  );
}

export function useConditionValidation(conditions: Ref<Condition[]>, containerId = useId()) {
  const attempted = ref(false);

  function focusValue(index: number) {
    void nextTick(() => {
      document
        .getElementById(containerId)
        ?.querySelector<HTMLElement>(
          `[data-condition-index="${index}"] [data-condition-value] :is(input, button)`
        )
        ?.focus();
    });
  }

  function validate(reveal?: () => void): boolean {
    attempted.value = true;
    const index = conditions.value.findIndex((condition) => !hasValue(condition));
    if (index === -1) return true;
    reveal?.();
    focusValue(index);
    return false;
  }

  return {
    containerId,
    focusValue,
    validate,
    isIncomplete: (condition: Condition) => attempted.value && !hasValue(condition),
    resetValidation: () => {
      attempted.value = false;
    },
  };
}
