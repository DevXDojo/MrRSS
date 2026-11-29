<template>
  <div class="nested-settings-container">
    <slot />
  </div>
</template>

<style scoped>
@reference "../../../style.css";
.nested-settings-container {
  --setting-child-inset: 3rem;
  @apply min-w-0 border-t border-border bg-bg-secondary py-0.5;
}

.nested-settings-container > :deep(.nested-settings-container) {
  @apply mx-3 bg-bg-primary;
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
    --setting-child-inset: 2.5rem;
  }
}
</style>
