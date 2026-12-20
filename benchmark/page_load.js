// Замер повторного открытия приложения на медленной сети.
//
// Сравниваются три случая:
//   spa     — Service Worker отключён, локальная база очищается перед каждым
//             открытием: так ведёт себя обычное одностраничное приложение,
//             которое при каждом запуске заново скачивает данные;
//   pwa     — Service Worker и IndexedDB работают: оболочка берётся из кеша,
//             данные показываются из локальной базы, сервер отвечает 304;
//   offline — то же, но сеть выключена полностью.
//
// Сеть ограничивается через протокол DevTools. Для каждого случая берётся
// медиана по RUNS открытиям. Время считается от начала навигации до
// появления первой пары в сетке расписания.
//
// Запуск: node page_load.js [http://localhost:8080] [results_load.json]
// Нужен пакет playwright и запущенный сервер с демо-данными (para -seed).

const { chromium } = require('playwright')
const fs = require('fs')

const BASE = process.argv[2] || 'http://localhost:8080'
const OUT = process.argv[3] || 'results_load.json'
const RUNS = 7

const PROFILES = {
  'mobile-3g': { latency: 300, downloadThroughput: (1.6 * 1024 * 1024) / 8, uploadThroughput: (750 * 1024) / 8 },
  '4g': { latency: 60, downloadThroughput: (9 * 1024 * 1024) / 8, uploadThroughput: (1.5 * 1024 * 1024) / 8 },
}

const median = (xs) => {
  const s = [...xs].sort((a, b) => a - b)
  return s[Math.floor(s.length / 2)]
}

async function login(page) {
  await page.goto(BASE + '/')
  await page.fill('input[autocomplete=username]', 'student')
  await page.fill('input[type=password]', 'para2026')
  await page.click('button[type=submit]')
  await page.waitForSelector('.event')
}

/** Открывает приложение в новой вкладке и возвращает время и байты из сети. */
async function openOnce(ctx, profile, offline) {
  const page = await ctx.newPage()
  const cdp = await ctx.newCDPSession(page)
  await cdp.send('Network.enable')
  await cdp.send('Network.emulateNetworkConditions', { offline, ...profile })
  const viaSW = new Set()
  let bytes = 0
  let requests = 0
  cdp.on('Network.responseReceived', (e) => {
    if (e.response.fromServiceWorker || e.response.fromDiskCache || e.response.fromPrefetchCache) viaSW.add(e.requestId)
  })
  cdp.on('Network.loadingFinished', (e) => {
    if (viaSW.has(e.requestId)) return
    bytes += e.encodedDataLength
    requests++
  })
  await page.goto(BASE + '/', { waitUntil: 'commit' })
  await page.waitForSelector('.event', { timeout: 60_000 })
  const ms = await page.evaluate(() => performance.now())
  await page.waitForTimeout(1500) // даём фоновой синхронизации завершиться
  await page.close()
  return { ms: Math.round(ms), bytes, requests }
}

async function scenario(browser, name, profileName) {
  const profile = PROFILES[profileName]
  const ctx = await browser.newContext({
    serviceWorkers: name === 'spa' ? 'block' : 'allow',
    viewport: { width: 1280, height: 800 },
    locale: 'ru-RU',
    timezoneId: 'Europe/Moscow',
  })
  const warm = await ctx.newPage()
  await login(warm)
  if (name !== 'spa') {
    await warm.evaluate(() => navigator.serviceWorker.ready)
    await warm.reload()
    await warm.waitForSelector('.event')
  }
  // Пока открыта вкладка с приложением, базу нельзя удалить: переходим на
  // статический файл того же сайта, где соединения с базой нет.
  if (name === 'spa') await warm.goto(BASE + '/favicon.svg')
  const runs = []
  for (let i = 0; i < RUNS; i++) {
    if (name === 'spa') {
      // Стираем локальную базу: данные придётся скачать заново, как в обычном SPA.
      await warm.evaluate(
        () =>
          new Promise((resolve) => {
            const r = indexedDB.deleteDatabase('para')
            r.onsuccess = r.onerror = r.onblocked = () => resolve()
          }),
      )
    }
    runs.push(await openOnce(ctx, profile, name === 'offline'))
  }
  await ctx.close()
  const res = {
    scenario: name,
    profile: profileName,
    median_ms: median(runs.map((r) => r.ms)),
    median_kb: Math.round((median(runs.map((r) => r.bytes)) / 1024) * 10) / 10,
    median_requests: median(runs.map((r) => r.requests)),
    runs,
  }
  console.log(`${profileName.padEnd(9)} ${name.padEnd(8)} ${String(res.median_ms).padStart(6)} мс  ${String(res.median_kb).padStart(7)} КБ  ${res.median_requests} запросов`)
  return res
}

;(async () => {
  const browser = await chromium.launch()
  const results = []
  for (const profile of Object.keys(PROFILES)) {
    for (const name of ['spa', 'pwa', 'offline']) results.push(await scenario(browser, name, profile))
  }
  await browser.close()
  fs.writeFileSync(OUT, JSON.stringify({ base: BASE, runs: RUNS, profiles: PROFILES, results }, null, 2))
  console.log('Сохранено в ' + OUT)
})()
