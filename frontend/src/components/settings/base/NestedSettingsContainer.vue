<template>
  <div class="nested-settings-container">
    <slot />
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.nested-settings-container {
  --setting-child-inset: 2.25rem;
  @apply relative min-w-0 py-0.5;
  background: var(--settings-inset, var(--bg-secondary));
  border-block-start: 1px solid var(--settings-divider, var(--border-color));
}

.nested-settings-container::before {
  content: '';
  position: absolute;
  inset-inline-start: var(--settings-row-inline, 0.75rem);
  inset-block: 0.25rem;
  width: 2px;
  border-radius: 2px;
  background: color-mix(in srgb, var(--accent-color) 35%, var(--border-color));
  pointer-events: none;
}

.nested-settings-container > :deep(.nested-settings-container) {
  margin-inline-start: 0.75rem;
  background: color-mix(in srgb, var(--settings-inset, var(--bg-secondary)) 80%, var(--bg-primary));
}

.nested-settings-container > :deep(:is(.setting-item, .sub-setting-item) + :is(.setting-item, .sub-setting-item)) {
  border-block-start: 1px solid var(--settings-divider, var(--border-color));
}

.nested-settings-container :deep(.input-field) {
  @apply bg-bg-primary;
}

.nested-settings-container > :deep(.setting-item) {
  padding-inline-start: var(--setting-child-inset);
}

.nested-settings-container > :deep(.setting-item > .setting-item-copy > svg) {
  display: none;
}

@media (max-width: 639px) {
  .nested-settings-container {
    --setting-child-inset: 1.5rem;
  }
}
</style>
