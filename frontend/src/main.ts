import { createApp } from 'vue'
import { createPinia } from 'pinia'
import 'virtual:uno.css'
import '@/styles/index.css'
import 'dayjs/locale/zh-cn'
import App from './App.vue'
import router from '@/router'
import { useThemeStore } from '@/store/theme'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)

// Ensure theme attributes & meta theme-color are synced before mount
useThemeStore(pinia)

app.use(router)
app.mount('#app')
