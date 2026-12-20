<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { isStarosta, state, toast, unreadCount } from './lib/store'
import { openEditor, ui, type EditorKind } from './lib/ui'
import { addDays, mondayOf, parityOf, weekNumber } from './lib/week'
import { avatarColor, initials, monthTitle, rangeTitle } from './lib/format'
import AppIcon from './components/AppIcon.vue'
import AppLogo from './components/AppLogo.vue'
import SyncChip from './components/SyncChip.vue'
import MiniCalendar from './components/MiniCalendar.vue'
import EditorHost from './components/EditorHost.vue'
import LoginPage from './pages/LoginPage.vue'
import JoinPage from './pages/JoinPage.vue'
import type { IconName } from './lib/icons'

const route = useRoute()

// На телефоне заголовок короче: «пт, 18 дек.» вместо «Пятница, 18 декабря».
const phoneQuery = window.matchMedia('(max-width: 600px)')
const phone = ref(phoneQuery.matches)
phoneQuery.addEventListener('change', (e) => (phone.value = e.matches))
const isSchedule = computed(() => route.name === 'schedule')
const collapsed = ref(false)
const createOpen = ref(false)

const upcoming = computed(() => {
  const now = Date.now()
  return state.deadlines.filter((d) => !state.marks.get(d.id) && new Date(d.due_at).getTime() >= now).length
})

const nav = computed<{ to: string; label: string; icon: IconName; badge?: number }[]>(() => [
  { to: '/', label: 'Расписание', icon: 'calendar_month' },
  { to: '/announcements', label: 'Объявления', icon: 'campaign', badge: unreadCount.value },
  { to: '/deadlines', label: 'Дедлайны', icon: 'assignment', badge: upcoming.value },
  { to: '/group', label: 'Группа', icon: 'group' },
])

function isActive(to: string) {
  return to === '/' ? route.path === '/' : route.path.startsWith(to)
}

const periodTitle = computed(() => {
  if (ui.mode === 'day') return ui.date.toLocaleDateString('ru-RU', phone.value ? { weekday: 'short', day: 'numeric', month: 'short' } : { weekday: 'long', day: 'numeric', month: 'long' })
  const m = mondayOf(ui.date)
  return phone.value ? monthTitle(ui.date) : rangeTitle(m, addDays(m, 5))
})

const weekLabel = computed(() => {
  if (!state.group) return ''
  const n = weekNumber(state.group.term_start, ui.date)
  if (n < 1) return 'до начала семестра'
  return `${n}-я неделя, ${parityOf(state.group.term_start, ui.date) === 'odd' ? 'нечётная' : 'чётная'}`
})

function shift(dir: number) {
  ui.date = addDays(ui.date, dir * (ui.mode === 'week' ? 7 : 1))
}

function goToday() {
  ui.date = new Date()
}

function create(kind: EditorKind) {
  createOpen.value = false
  ui.drawerOpen = false
  openEditor(kind)
}

function toggleDrawer() {
  if (window.matchMedia('(max-width: 840px)').matches) ui.drawerOpen = !ui.drawerOpen
  else collapsed.value = !collapsed.value
}

// После перехода по ссылке в выдвижной панели на телефоне панель закрывается.
watch(
  () => route.fullPath,
  () => {
    ui.drawerOpen = false
    createOpen.value = false
  },
)

const pageTitle = computed(() => (route.meta.title as string | undefined) ?? '')
</script>

<template>
  <div v-if="!state.ready" class="splash" aria-busy="true"><AppLogo :size="64" /></div>
  <LoginPage v-else-if="!state.user" />
  <JoinPage v-else-if="!state.gid" />
  <div v-else class="app" :class="{ collapsed, 'drawer-open': ui.drawerOpen }">
    <header class="topbar">
      <button type="button" class="icon-btn" aria-label="Меню" @click="toggleDrawer">
        <AppIcon name="menu" />
      </button>
      <RouterLink to="/" class="brand" aria-label="Пара: на главную">
        <AppLogo :size="36" />
        <span class="brand-name">Пара</span>
      </RouterLink>

      <template v-if="isSchedule">
        <button type="button" class="btn btn-outlined today-btn" @click="goToday">Сегодня</button>
        <div class="arrows">
          <button type="button" class="icon-btn" :aria-label="ui.mode === 'week' ? 'Предыдущая неделя' : 'Предыдущий день'" @click="shift(-1)">
            <AppIcon name="chevron_left" />
          </button>
          <button type="button" class="icon-btn" :aria-label="ui.mode === 'week' ? 'Следующая неделя' : 'Следующий день'" @click="shift(1)">
            <AppIcon name="chevron_right" />
          </button>
        </div>
        <div class="period">
          <h1>{{ periodTitle }}</h1>
          <span class="week-label">{{ weekLabel }}</span>
        </div>
      </template>
      <h1 v-else class="page-title">{{ pageTitle }}</h1>

      <span class="spacer" />
      <SyncChip class="sync-wide" />
      <SyncChip class="sync-narrow" compact />
      <div v-if="isSchedule" class="segmented view-switch" role="group" aria-label="Вид">
        <button type="button" :aria-pressed="ui.mode === 'day'" @click="ui.mode = 'day'">День</button>
        <button type="button" :aria-pressed="ui.mode === 'week'" @click="ui.mode = 'week'">Неделя</button>
      </div>
      <RouterLink to="/group" class="avatar-link" :aria-label="`Аккаунт: ${state.user?.name}`">
        <span class="avatar" :style="{ background: avatarColor(state.user?.name ?? '') }">{{ initials(state.user?.name ?? '') }}</span>
      </RouterLink>
    </header>

    <aside class="drawer" aria-label="Навигация">
      <div v-if="isStarosta" class="create">
        <button type="button" class="create-btn" :aria-expanded="createOpen" aria-haspopup="menu" @click="createOpen = !createOpen">
          <AppIcon name="add" :size="28" />
          <span>Создать</span>
          <AppIcon name="keyboard_arrow_down" :size="20" />
        </button>
        <div v-if="createOpen" class="menu" role="menu">
          <button type="button" role="menuitem" @click="create('lesson')"><AppIcon name="calendar_month" :size="20" />Пару в расписании</button>
          <button type="button" role="menuitem" @click="create('announcement')"><AppIcon name="campaign" :size="20" />Объявление</button>
          <button type="button" role="menuitem" @click="create('deadline')"><AppIcon name="assignment" :size="20" />Дедлайн</button>
        </div>
      </div>

      <MiniCalendar v-if="isSchedule" class="mini" />

      <nav class="nav">
        <RouterLink v-for="n in nav" :key="n.to" :to="n.to" class="nav-item" :class="{ active: isActive(n.to) }" :aria-current="isActive(n.to) ? 'page' : undefined">
          <AppIcon :name="n.icon" />
          <span class="nav-label">{{ n.label }}</span>
          <span v-if="n.badge" class="badge" :aria-label="`${n.badge} новых`">{{ n.badge }}</span>
        </RouterLink>
      </nav>

      <p class="group-name">
        <AppIcon name="group" :size="18" />
        {{ state.group?.name }} · {{ isStarosta ? 'староста' : 'студент' }}
      </p>
    </aside>
    <div v-if="ui.drawerOpen" class="scrim" @click="ui.drawerOpen = false" />

    <main class="main">
      <RouterView />
    </main>

    <nav class="bottom-nav" aria-label="Разделы">
      <RouterLink v-for="n in nav" :key="n.to" :to="n.to" class="bn-item" :class="{ active: isActive(n.to) }" :aria-current="isActive(n.to) ? 'page' : undefined">
        <span class="bn-icon">
          <AppIcon :name="n.icon" />
          <span v-if="n.badge" class="badge small">{{ n.badge }}</span>
        </span>
        <span class="bn-label">{{ n.label }}</span>
      </RouterLink>
    </nav>

    <button v-if="isStarosta" type="button" class="fab" aria-label="Создать" :aria-expanded="createOpen" @click="createOpen = !createOpen">
      <AppIcon name="add" :size="28" />
    </button>
    <div v-if="createOpen" class="menu fab-menu" role="menu">
      <button type="button" role="menuitem" @click="create('lesson')"><AppIcon name="calendar_month" :size="20" />Пару</button>
      <button type="button" role="menuitem" @click="create('announcement')"><AppIcon name="campaign" :size="20" />Объявление</button>
      <button type="button" role="menuitem" @click="create('deadline')"><AppIcon name="assignment" :size="20" />Дедлайн</button>
    </div>

    <EditorHost v-if="ui.editor" :key="`${ui.editor.kind}-${ui.editor.id}`" />
  </div>

  <div class="toast" role="status" aria-live="polite">
    <Transition name="toast">
      <p v-if="toast.text" :key="toast.id">{{ toast.text }}</p>
    </Transition>
  </div>
</template>

<style scoped>
.splash {
  display: grid;
  place-items: center;
  height: 100dvh;
}

.app {
  display: grid;
  grid-template-columns: var(--drawer) minmax(0, 1fr);
  grid-template-rows: var(--topbar) minmax(0, 1fr);
  grid-template-areas:
    'top top'
    'drawer main';
  height: 100dvh;
}

.app.collapsed {
  grid-template-columns: 0 minmax(0, 1fr);
}

.topbar {
  grid-area: top;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 16px 0 8px;
  min-width: 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-right: 28px;
  color: var(--on-surface);
  text-decoration: none;
}

.brand-name {
  font-size: 22px;
  line-height: 28px;
  color: var(--on-surface-variant);
}

.today-btn {
  min-height: 36px;
  padding: 0 20px;
  margin-right: 4px;
}

.arrows {
  display: flex;
}

.period {
  display: flex;
  align-items: baseline;
  gap: 12px;
  min-width: 0;
  margin-left: 8px;
}

.period h1,
.page-title {
  font-size: 22px;
  line-height: 28px;
  font-weight: 400;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.period h1::first-letter {
  text-transform: uppercase;
}

.week-label {
  font-size: 14px;
  color: var(--on-surface-variant);
  white-space: nowrap;
}

.spacer {
  flex: 1;
}

.sync-narrow {
  display: none;
}

.view-switch {
  margin-left: 8px;
}

.avatar-link {
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  border-radius: 50%;
  margin-left: 4px;
  text-decoration: none;
}

.avatar-link:hover {
  background: rgb(27 27 33 / 0.08);
}

.avatar {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
}

.drawer {
  grid-area: drawer;
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 8px 0 16px;
  overflow: hidden auto;
}

.collapsed .drawer {
  visibility: hidden;
}

.create {
  position: relative;
  padding: 0 16px 0 8px;
}

.create-btn {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  height: 56px;
  padding: 0 16px;
  border: 0;
  border-radius: var(--radius-l);
  background: var(--surface);
  color: var(--on-surface);
  font-weight: 500;
  font-size: 14px;
  box-shadow: var(--elev-1);
  transition: box-shadow 150ms var(--ease);
}

.create-btn:hover {
  box-shadow: var(--elev-2);
}

.create-btn :deep(.icon:first-child) {
  color: var(--primary);
}

.menu {
  position: absolute;
  z-index: 20;
  top: 60px;
  left: 8px;
  display: grid;
  min-width: 220px;
  padding: 8px 0;
  border-radius: var(--radius-s);
  background: var(--surface);
  box-shadow: var(--elev-2);
}

.menu button {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 48px;
  padding: 0 16px;
  border: 0;
  background: transparent;
  text-align: left;
}

.menu button:hover {
  background: var(--surface-container);
}

.menu :deep(.icon) {
  color: var(--on-surface-variant);
}

.nav {
  display: grid;
  gap: 2px;
  padding-right: 12px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 48px;
  padding: 0 16px 0 24px;
  border-radius: 0 24px 24px 0;
  color: var(--on-surface-variant);
  font-weight: 500;
  text-decoration: none;
}

.nav-item:hover {
  background: rgb(27 27 33 / 0.06);
}

.nav-item.active {
  background: var(--secondary-container);
  color: var(--on-secondary-container);
}

.nav-label {
  flex: 1;
}

.badge {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: 10px;
  background: var(--primary);
  color: var(--on-primary);
  font-size: 12px;
  line-height: 20px;
  font-weight: 600;
  text-align: center;
}

.group-name {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: auto;
  padding: 0 24px;
  font-size: 13px;
  color: var(--on-surface-variant);
}

.main {
  grid-area: main;
  margin: 0 16px 16px 0;
  border-radius: var(--radius-xl);
  background: var(--surface);
  overflow: auto;
}

.collapsed .main {
  margin-left: 16px;
}

.bottom-nav,
.fab,
.fab-menu,
.scrim {
  display: none;
}

.toast {
  position: fixed;
  left: 50%;
  bottom: 24px;
  z-index: 50;
  transform: translateX(-50%);
  pointer-events: none;
}

.toast p {
  padding: 14px 16px;
  border-radius: 4px;
  background: #303036;
  color: #f2f0f7;
  box-shadow: var(--elev-3);
  white-space: nowrap;
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 200ms var(--ease), transform 200ms var(--ease);
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}

@media (max-width: 1180px) {
  .week-label {
    display: none;
  }
}

@media (max-width: 1000px) {
  .sync-wide {
    display: none;
  }

  .sync-narrow {
    display: inline-flex;
  }

  .brand {
    margin-right: 8px;
  }
}

/* Телефон и узкий планшет: панель выезжает поверх, снизу — навигация. */
@media (max-width: 840px) {
  .app,
  .app.collapsed {
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: var(--topbar) minmax(0, 1fr) auto;
    grid-template-areas:
      'top'
      'main'
      'bottom';
  }

  .topbar {
    gap: 4px;
    padding: 0 8px 0 4px;
  }

  .brand-name,
  .today-btn,
  .arrows {
    display: none;
  }

  .brand {
    margin-right: 0;
  }

  .period {
    margin-left: 4px;
  }

  .period h1,
  .page-title {
    font-size: 18px;
  }

  .drawer {
    position: fixed;
    z-index: 40;
    top: 0;
    bottom: 0;
    left: 0;
    width: min(320px, 85vw);
    padding-top: 16px;
    background: var(--bg);
    border-radius: 0 var(--radius-l) var(--radius-l) 0;
    box-shadow: var(--elev-3);
    transform: translateX(-105%);
    visibility: hidden;
    transition: transform 250ms var(--ease), visibility 0s 250ms;
  }

  .drawer-open .drawer {
    transform: none;
    visibility: visible;
    transition: transform 250ms var(--ease);
  }

  .drawer .create {
    display: none;
  }

  .scrim {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 30;
    background: rgb(27 27 33 / 0.4);
  }

  .main,
  .collapsed .main {
    margin: 0;
    border-radius: var(--radius-l) var(--radius-l) 0 0;
  }

  .bottom-nav {
    grid-area: bottom;
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    height: calc(80px + env(safe-area-inset-bottom));
    padding-bottom: env(safe-area-inset-bottom);
    background: var(--surface-container);
  }

  .bn-item {
    display: grid;
    justify-items: center;
    align-content: center;
    gap: 4px;
    color: var(--on-surface-variant);
    font-size: 12px;
    font-weight: 500;
    text-decoration: none;
  }

  .bn-icon {
    position: relative;
    display: grid;
    place-items: center;
    width: 64px;
    height: 32px;
    border-radius: 16px;
    transition: background-color 150ms var(--ease);
  }

  .bn-item.active .bn-icon {
    background: var(--secondary-container);
    color: var(--on-secondary-container);
  }

  .bn-item.active {
    color: var(--on-surface);
  }

  .badge.small {
    position: absolute;
    top: -2px;
    right: 8px;
    min-width: 16px;
    height: 16px;
    padding: 0 4px;
    font-size: 11px;
    line-height: 16px;
  }

  .fab {
    display: grid;
    place-items: center;
    position: fixed;
    right: 16px;
    bottom: calc(96px + env(safe-area-inset-bottom));
    z-index: 20;
    width: 56px;
    height: 56px;
    border: 0;
    border-radius: var(--radius-l);
    background: var(--primary-container);
    color: var(--on-primary-container);
    box-shadow: var(--elev-3);
  }

  .fab-menu {
    display: grid;
    position: fixed;
    top: auto;
    left: auto;
    right: 16px;
    bottom: calc(160px + env(safe-area-inset-bottom));
  }

  .toast {
    bottom: calc(96px + env(safe-area-inset-bottom));
  }
}

@media (max-width: 600px) {
  .brand {
    display: none;
  }

  .view-switch {
    margin-left: 0;
  }

  .view-switch button {
    min-height: 32px;
    padding: 0 10px;
    font-size: 13px;
  }

  .avatar-link {
    width: 40px;
    height: 40px;
    margin-left: 0;
  }
}
</style>
