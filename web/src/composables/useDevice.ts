import { ref, onMounted, onUnmounted } from 'vue'

const mobileQuery = window.matchMedia('(max-width: 768px)')

const isMobile = ref(mobileQuery.matches)

function onChange(e: MediaQueryListEvent) {
  isMobile.value = e.matches
}

export function useDevice() {
  onMounted(() => mobileQuery.addEventListener('change', onChange))
  onUnmounted(() => mobileQuery.removeEventListener('change', onChange))

  return { isMobile }
}
