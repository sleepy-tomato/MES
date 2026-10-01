import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import zhCn from 'element-plus/es/locale/lang/zh-cn'

import App from './App.vue'
import router from './router'

/* Design system — import order matters */
import './style/variables.css'
import './style/element-overrides.css'
import './style/animations.css'
import './style/global.css'
import './style/mobile.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(ElementPlus, { locale: zhCn })

// 全局错误兜底：组件渲染错误不至于白屏无痕，落地到 localStorage 便于排查
function recordError(kind: string, msg: string, stack?: string) {
  try {
    const log = JSON.parse(localStorage.getItem("app_err_log") || "[]")
    log.push({ t: new Date().toISOString(), kind, msg: String(msg).slice(0, 300), stack: String(stack || "").slice(0, 600) })
    localStorage.setItem("app_err_log", JSON.stringify(log.slice(-10)))
  } catch { /* ignore */ }
}
app.config.errorHandler = (err, _instance, info) => {
  recordError("vue", (err as Error)?.message || String(err), (err as Error)?.stack)
  console.error("[vue]", info, err)
}
window.addEventListener("error", (e) => recordError("window", e.message, e.error?.stack))
window.addEventListener("unhandledrejection", (e) => recordError("promise", String((e.reason as Error)?.message || e.reason)))

app.mount('#app')
