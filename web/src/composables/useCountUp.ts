/**
 * 数字滚动动画 composable
 * 使用 requestAnimationFrame + easeOutCubic 缓动
 * startCount 可传入新的目标值（异步数据加载完成后调用），避免动画终点停留在初始捕获值
 */
import { ref, onUnmounted } from 'vue'

function easeOutCubic(t: number): number {
  return 1 - Math.pow(1 - t, 3)
}

export function useCountUp(end: number, duration = 1500, start = 0) {
  const value = ref(start)
  let rafId: number | null = null
  let startTime: number | null = null
  let target = end

  function animate(timestamp: number) {
    if (!startTime) startTime = timestamp
    const elapsed = timestamp - startTime
    const progress = Math.min(elapsed / duration, 1)
    const eased = easeOutCubic(progress)
    value.value = Math.round(start + (target - start) * eased)

    if (progress < 1) {
      rafId = requestAnimationFrame(animate)
    } else {
      value.value = target
    }
  }

  function startCount(newEnd?: number) {
    if (newEnd !== undefined) target = newEnd
    if (rafId) cancelAnimationFrame(rafId)
    startTime = null
    value.value = start
    rafId = requestAnimationFrame(animate)
  }

  onUnmounted(() => {
    if (rafId) cancelAnimationFrame(rafId)
  })

  return { value, startCount }
}
