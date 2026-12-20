import { createApp } from 'vue'
import '@fontsource-variable/roboto-flex/index.css'
import './style.css'
import App from './App.vue'
import { router } from './router'
import { boot, watchConnectivity } from './lib/store'
import { ui, type InstallPrompt } from './lib/ui'

// Браузер предлагает установку, только если сайт отвечает требованиям PWA.
// Запоминаем событие, чтобы показать свою кнопку «Установить приложение».
window.addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault()
  ui.installPrompt = e as InstallPrompt
})

createApp(App).use(router).mount('#app')
watchConnectivity()
void boot()
