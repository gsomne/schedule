// Состояние приложения и действия над ним.
//
// Порядок работы: при запуске данные сразу читаются из IndexedDB и
// показываются, затем в фоне идёт разностная синхронизация с сервером.
// Отметки «прочитано» и «сдано» сначала меняют локальную копию и кладутся
// в очередь, а на сервер уходят, когда появится сеть.

import { computed, reactive } from 'vue'
import { ApiError, NetworkError, api, request } from './api'
import * as local from './db'
import type { Announcement, Change, Deadline, GroupInfo, Lesson, Member, Membership, SyncResponse, User } from './types'

export type SyncState = 'idle' | 'syncing' | 'offline' | 'error'

export const state = reactive({
  ready: false,
  user: null as User | null,
  groups: [] as Membership[],
  gid: null as number | null,
  group: null as GroupInfo | null,
  members: [] as Member[],
  lessons: [] as Lesson[],
  changes: [] as Change[],
  announcements: [] as Announcement[],
  deadlines: [] as Deadline[],
  reads: new Set<number>(),
  marks: new Map<number, boolean>(),
  online: navigator.onLine,
  sync: 'idle' as SyncState,
  syncedAt: 0,
  pending: 0,
  /** Сколько байт пришло при последней синхронизации (для отладки и замеров). */
  lastSyncBytes: 0,
})

export const isStarosta = computed(() => state.group?.role === 'starosta')
export const unreadCount = computed(() => state.announcements.filter((a) => !state.reads.has(a.id)).length)

// --- уведомления ---

export const toast = reactive({ text: '', id: 0 })
let toastTimer = 0
export function notify(text: string) {
  toast.text = text
  toast.id++
  clearTimeout(toastTimer)
  toastTimer = window.setTimeout(() => (toast.text = ''), 4000)
}

export function errorText(e: unknown): string {
  if (e instanceof ApiError || e instanceof NetworkError) return e.message
  return 'Что-то пошло не так'
}

// --- загрузка ---

async function loadLocal(gid: number) {
  const g = await local.loadGroup(gid)
  if (state.gid !== gid) return
  state.group = g.meta?.group ?? state.group
  state.syncedAt = g.meta?.syncedAt ?? 0
  state.members = g.members.sort((a, b) => a.name.localeCompare(b.name, 'ru'))
  state.lessons = g.lessons
  state.changes = g.changes
  state.announcements = g.announcements
  state.deadlines = g.deadlines
  state.reads = new Set(g.reads)
  state.marks = new Map(g.marks.map((m) => [m.deadline_id, m.done]))
  state.pending = (await local.outboxItems()).length
}

/** Запуск приложения: сначала локальная сессия, потом проверка на сервере. */
export async function boot() {
  const saved = await local.readSession()
  if (saved) {
    state.user = saved.user
    state.groups = saved.groups
    state.gid = saved.current ?? saved.groups[0]?.group_id ?? null
    if (state.gid) await loadLocal(state.gid)
  }
  state.ready = true

  try {
    const me = await api<{ user: User; groups: Membership[] }>('GET', '/api/me')
    await setSession(me.user, me.groups)
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) {
      await resetLocal()
      return
    }
    // Нет сети: работаем с тем, что есть локально.
  }
  if (state.gid) void syncNow()
}

async function setSession(user: User, groups: Membership[], prefer?: number) {
  state.user = user
  state.groups = groups
  const keep = prefer ?? state.gid
  const gid = groups.find((g) => g.group_id === keep)?.group_id ?? groups[0]?.group_id ?? null
  if (gid !== state.gid) {
    state.gid = gid
    clearGroupState()
    if (gid) await loadLocal(gid)
  }
  await local.saveSession(user, groups, gid)
}

function clearGroupState() {
  state.group = null
  state.members = []
  state.lessons = []
  state.changes = []
  state.announcements = []
  state.deadlines = []
  state.reads = new Set()
  state.marks = new Map()
  state.syncedAt = 0
}

async function resetLocal() {
  await local.clearAll()
  state.user = null
  state.groups = []
  state.gid = null
  state.pending = 0
  clearGroupState()
}

// --- вход и группы ---

export async function login(loginName: string, password: string) {
  const r = await api<{ user: User; groups: Membership[] }>('POST', '/api/auth/login', { login: loginName, password })
  await setSession(r.user, r.groups)
  if (state.gid) await syncNow()
}

export async function register(loginName: string, name: string, password: string) {
  const r = await api<{ user: User; groups: Membership[] }>('POST', '/api/auth/register', { login: loginName, name, password })
  await setSession(r.user, r.groups)
}

export async function logout() {
  try {
    await api('POST', '/api/auth/logout', {})
  } catch {
    // Даже без сети стираем локальные данные: пользователь просил выйти.
  }
  await resetLocal()
}

async function refreshMe(prefer?: number) {
  const me = await api<{ user: User; groups: Membership[] }>('GET', '/api/me')
  await setSession(me.user, me.groups, prefer)
}

export async function joinGroup(code: string) {
  const m = await api<Membership>('POST', '/api/groups/join', { code })
  await refreshMe(m.group_id)
  await syncNow()
}

export async function createGroup(name: string, termStart: string) {
  const m = await api<Membership>('POST', '/api/groups', { name, term_start: termStart })
  await refreshMe(m.group_id)
  await syncNow()
}

// --- синхронизация ---

let syncing: Promise<void> | null = null
let again = false

/** Запускает синхронизацию; если она уже идёт, повторит её после окончания. */
export function syncNow(): Promise<void> {
  if (syncing) {
    again = true
    return syncing
  }
  syncing = (async () => {
    do {
      again = false
      await syncOnce()
    } while (again)
  })().finally(() => (syncing = null))
  return syncing
}

async function syncOnce() {
  const gid = state.gid
  if (!gid) return
  state.sync = 'syncing'
  try {
    await flushOutbox()
    const meta = (await local.loadGroup(gid)).meta
    const since = meta?.cursor ?? 0
    const headers: Record<string, string> = meta?.etag ? { 'If-None-Match': meta.etag } : {}
    const res = await request('GET', `/api/groups/${gid}/sync?since=${since}`, undefined, headers)
    if (res.status === 304) {
      await local.touchSynced(gid)
      state.lastSyncBytes = 0
    } else {
      const body = res.body as SyncResponse
      state.lastSyncBytes = JSON.stringify(body).length
      await local.applySync(gid, body, res.headers.get('ETag') ?? '')
    }
    await loadLocal(gid)
    state.sync = 'idle'
    state.online = true
  } catch (e) {
    if (e instanceof NetworkError) {
      state.sync = 'offline'
      state.online = false
    } else if (e instanceof ApiError && e.status === 401) {
      await resetLocal()
      state.sync = 'idle'
    } else if (e instanceof ApiError && e.status === 403) {
      // Пользователя исключили из группы или группа удалена.
      await refreshMe().catch(() => undefined)
      state.sync = 'idle'
    } else {
      state.sync = 'error'
    }
  }
}

/**
 * Отправляет накопленные отметки по порядку. Ошибка сети прерывает отправку,
 * и очередь дождётся следующей попытки. Ответ 4xx означает, что объект уже
 * удалён на сервере: такую отметку выбрасываем, повторять её бессмысленно.
 */
async function flushOutbox() {
  const items = await local.outboxItems()
  for (const item of items) {
    try {
      await request(item.method, item.path, item.body)
    } catch (e) {
      const stale = e instanceof ApiError && e.status !== 401 && e.status < 500
      if (!stale) throw e
    }
    await local.dropOutbox(item.id!)
  }
  state.pending = 0
}

// --- личные отметки (работают офлайн) ---

export async function markRead(id: number) {
  const gid = state.gid
  if (!gid || state.reads.has(id)) return
  state.reads = new Set(state.reads).add(id)
  await local.putRead(gid, id)
  await local.enqueue({ gid, method: 'PUT', path: `/api/groups/${gid}/announcements/${id}/read`, body: {} })
  state.pending = (await local.outboxItems()).length
  void syncNow()
}

export async function setDone(id: number, done: boolean) {
  const gid = state.gid
  if (!gid) return
  state.marks = new Map(state.marks).set(id, done)
  await local.putMark(gid, id, done)
  await local.enqueue({ gid, method: 'PUT', path: `/api/groups/${gid}/deadlines/${id}/done`, body: { done } })
  state.pending = (await local.outboxItems()).length
  void syncNow()
}

// --- изменения старосты (нужна сеть) ---

/** Выполняет запрос старосты и сразу подтягивает изменения. */
export async function edit<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  const gid = state.gid
  if (!gid) throw new Error('нет группы')
  const res = await api<T>(method, `/api/groups/${gid}${path}`, body ?? (method === 'DELETE' ? undefined : {}))
  await syncNow()
  return res
}

// --- события браузера ---

export function watchConnectivity() {
  window.addEventListener('online', () => {
    state.online = true
    void syncNow()
  })
  window.addEventListener('offline', () => {
    state.online = false
    state.sync = 'offline'
  })
  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') void syncNow()
  })
  // Пока вкладка открыта, проверяем изменения раз в минуту. Если их нет,
  // сервер отвечает 304 без тела, так что опрос почти ничего не стоит.
  window.setInterval(() => {
    if (document.visibilityState === 'visible' && state.gid) void syncNow()
  }, 60_000)
}
