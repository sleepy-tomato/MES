<template>
  <el-breadcrumb v-if="items.length > 0" separator="/" class="app-breadcrumb">
    <el-breadcrumb-item v-for="(item, i) in items" :key="i" :to="i < items.length - 1 ? item.path : undefined">
      {{ item.title }}
    </el-breadcrumb-item>
  </el-breadcrumb>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

interface BreadcrumbItem {
  title: string
  path: string
}

const items = computed<BreadcrumbItem[]>(() => {
  const crumbs: BreadcrumbItem[] = []
  const matched = route.matched

  for (const record of matched) {
    // Skip hidden routes unless they are the last one
    const meta = record.meta as { title?: string; hidden?: boolean }
    if (meta.hidden && record.path !== matched[matched.length - 1].path) continue

    if (meta.title) {
      crumbs.push({
        title: meta.title,
        path: record.path === '' ? '/' : record.path,
      })
    }
  }

  return crumbs
})
</script>

<style scoped>
.app-breadcrumb {
  font-size: var(--font-size-sm);
  line-height: 1;
}

.app-breadcrumb :deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner) {
  color: var(--shell-active-soft);
  font-weight: var(--font-weight-medium);
  cursor: default;
}

.app-breadcrumb :deep(.el-breadcrumb__inner) {
  color: var(--shell-text);
  transition: color var(--transition-fast);
}

.app-breadcrumb :deep(.el-breadcrumb__inner:hover) {
  color: var(--shell-active-soft);
}

.app-breadcrumb :deep(.el-breadcrumb__separator) {
  color: var(--shell-text);
}

.app-breadcrumb :deep(.el-breadcrumb__separator) {
  color: var(--color-text-tertiary);
  margin: 0 6px;
}
</style>
