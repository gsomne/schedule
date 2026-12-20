import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'
import { VitePWA } from 'vite-plugin-pwa'

export default defineConfig({
  plugins: [
    vue(),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['favicon.svg', 'apple-touch-icon.png'],
      manifest: {
        name: 'Пара — расписание группы',
        short_name: 'Пара',
        description: 'Расписание, объявления и дедлайны учебной группы. Работает без интернета.',
        lang: 'ru',
        start_url: '/',
        scope: '/',
        display: 'standalone',
        background_color: '#f6f7fc',
        theme_color: '#f6f7fc',
        icons: [
          { src: '/icon-192.png', sizes: '192x192', type: 'image/png' },
          { src: '/icon-512.png', sizes: '512x512', type: 'image/png' },
          { src: '/icon-maskable-512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' },
        ],
      },
      workbox: {
        // Оболочка приложения кладётся в кеш при установке Service Worker.
        // Из шрифтов берём только кириллицу и базовую латиницу: остальные
        // наборы символов в интерфейсе не встречаются.
        globPatterns: ['**/*.{js,css,html,svg,png,woff2}'],
        globIgnores: ['**/*-ext-*', '**/*greek*', '**/*vietnamese*'],
        navigateFallback: '/index.html',
        navigateFallbackDenylist: [/^\/api\//],
        cleanupOutdatedCaches: true,
        // Данные API Service Worker не трогает: их хранит и обновляет
        // разностная синхронизация в IndexedDB.
        runtimeCaching: [],
      },
    }),
  ],
  server: {
    port: 5175,
    proxy: { '/api': 'http://localhost:8080' },
  },
})
