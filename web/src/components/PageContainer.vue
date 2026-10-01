<template>
  <div class="page-container">
    <slot />
  </div>
</template>

<style scoped>
.page-container {
  max-width: var(--max-content-width);
  margin: 0 auto;
}

@media (max-width: 768px) {
  .page-container {
    padding-bottom: calc(var(--mobile-tab-bar-height) + var(--spacing-2xl) + env(safe-area-inset-bottom, 8px));
  }
}
</style>
