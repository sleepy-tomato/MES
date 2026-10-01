<template>
  <router-view v-slot="{ Component, route }">
    <transition name="fade-slide" mode="out-in">
      <!-- 只在 Login/Layout 两层之间重挂载，页面切换不再销毁整个布局 -->
      <component :is="Component" :key="route.path === '/login' ? 'login' : 'app'" />
    </transition>
  </router-view>
</template>

<script setup lang="ts">
</script>
