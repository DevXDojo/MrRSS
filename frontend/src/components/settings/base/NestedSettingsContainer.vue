<template>
  <div class="nested-settings-container">
    <slot />
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.nested-settings-container {
  --setting-child-inset: calc(var(--settings-row-inline, 0.75rem) + 1.5rem);
  @apply relative min-w-0 py-0.5;
  background-color: color-mix(in srgb, var(--bg-tertiary) 32%, var(--bg-primary));
  border-top: 1px solid var(--ui-line);
}

.nested-settings-container > :deep(.nested-settings-container) {
  margin-inline-start: 0.75rem;
  background: transparent;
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
