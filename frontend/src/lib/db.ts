// Локальная база в IndexedDB. Здесь лежит копия данных группы, поэтому
// приложение открывается и без сети, а с сервера догружаются только изменения.

import { openDB, type DBSchema, type IDBPDatabase } from 'idb'
import type { Announcement, Change, Deadline, GroupInfo, Lesson, Member, Membership, SyncResponse, User } from './types'

/** Строка в хранилище: запись с сервера плюс id группы для индекса. */
type Row<T> = T & { gid: number }

export interface GroupMeta {
  gid: number
  cursor: number
  etag: string
  syncedAt: number
  group: GroupInfo
}

export interface OutboxItem {
  id?: number
  gid: number
  method: 'PUT'
  path: string
  body: unknown
  createdAt: number
}

interface ParaDB extends DBSchema {
  session: { key: string; value: { user: User; groups: Membership[]; current: number | null } }
  meta: { key: number; value: GroupMeta }
  members: { key: [number, number]; value: Row<Member>; indexes: { gid: number } }
  lessons: { key: number; value: Row<Lesson>; indexes: { gid: number } }
  changes: { key: number; value: Row<Change>; indexes: { gid: number } }
  announcements: { key: number; value: Row<Announcement>; indexes: { gid: number } }
  deadlines: { key: number; value: Row<Deadline>; indexes: { gid: number } }
  reads: { key: [number, number]; value: { gid: number; id: number }; indexes: { gid: number } }
  marks: { key: [number, number]; value: { gid: number; deadline_id: number; done: boolean }; indexes: { gid: number } }
  outbox: { key: number; value: OutboxItem }
}

const STORES = ['members', 'lessons', 'changes', 'announcements', 'deadlines', 'reads', 'marks'] as const
type DataStore = (typeof STORES)[number]

let dbPromise: Promise<IDBPDatabase<ParaDB>> | null = null

export function db(): Promise<IDBPDatabase<ParaDB>> {
  dbPromise ??= openDB<ParaDB>('para', 1, {
    upgrade(d) {
      d.createObjectStore('session')
      d.createObjectStore('meta', { keyPath: 'gid' })
      d.createObjectStore('members', { keyPath: ['gid', 'user_id'] }).createIndex('gid', 'gid')
      for (const name of ['lessons', 'changes', 'announcements', 'deadlines'] as const) {
        d.createObjectStore(name, { keyPath: 'id' }).createIndex('gid', 'gid')
      }
      d.createObjectStore('reads', { keyPath: ['gid', 'id'] }).createIndex('gid', 'gid')
      d.createObjectStore('marks', { keyPath: ['gid', 'deadline_id'] }).createIndex('gid', 'gid')
      d.createObjectStore('outbox', { keyPath: 'id', autoIncrement: true })
    },
  })
  return dbPromise
}

export interface LocalGroup {
  meta: GroupMeta | undefined
  members: Member[]
  lessons: Lesson[]
  changes: Change[]
  announcements: Announcement[]
  deadlines: Deadline[]
  reads: number[]
  marks: { deadline_id: number; done: boolean }[]
}

/** Читает все данные группы одной транзакцией. */
export async function loadGroup(gid: number): Promise<LocalGroup> {
  const d = await db()
  const tx = d.transaction(['meta', ...STORES], 'readonly')
  const [meta, members, lessons, changes, announcements, deadlines, reads, marks] = await Promise.all([
    tx.objectStore('meta').get(gid),
    tx.objectStore('members').index('gid').getAll(gid),
    tx.objectStore('lessons').index('gid').getAll(gid),
    tx.objectStore('changes').index('gid').getAll(gid),
    tx.objectStore('announcements').index('gid').getAll(gid),
    tx.objectStore('deadlines').index('gid').getAll(gid),
    tx.objectStore('reads').index('gid').getAll(gid),
    tx.objectStore('marks').index('gid').getAll(gid),
  ])
  await tx.done
  return { meta, members, lessons, changes, announcements, deadlines, reads: reads.map((r) => r.id), marks }
}

/**
 * Применяет ответ синхронизации атомарно: либо в базе окажутся все
 * изменения вместе с новым курсором, либо ничего. Иначе обрыв посередине
 * оставил бы курсор впереди данных, и часть изменений потерялась бы.
 */
export async function applySync(gid: number, s: SyncResponse, etag: string): Promise<void> {
  const d = await db()
  const tx = d.transaction(['meta', ...STORES], 'readwrite')
  const put = <S extends DataStore>(name: S, rows: ParaDB[S]['value'][]) => rows.map((r) => tx.objectStore(name).put(r))
  const ops: Promise<unknown>[] = []

  if (s.full) {
    for (const name of STORES) {
      const store = tx.objectStore(name)
      const keys = await store.index('gid').getAllKeys(gid)
      for (const k of keys) ops.push(store.delete(k))
    }
  }
  ops.push(
    ...put('members', s.members.map((m) => ({ ...m, gid }))),
    ...put('lessons', s.lessons.map((x) => ({ ...x, gid }))),
    ...put('changes', s.changes.map((x) => ({ ...x, gid }))),
    ...put('announcements', s.announcements.map((x) => ({ ...x, gid }))),
    ...put('deadlines', s.deadlines.map((x) => ({ ...x, gid }))),
    ...put('reads', s.reads.map((id) => ({ gid, id }))),
    ...put('marks', s.marks.map((m) => ({ ...m, gid }))),
  )
  for (const id of s.deleted.lessons) ops.push(tx.objectStore('lessons').delete(id))
  for (const id of s.deleted.changes) ops.push(tx.objectStore('changes').delete(id))
  for (const id of s.deleted.announcements) ops.push(tx.objectStore('announcements').delete(id))
  for (const id of s.deleted.deadlines) ops.push(tx.objectStore('deadlines').delete(id))

  ops.push(tx.objectStore('meta').put({ gid, cursor: s.cursor, etag, syncedAt: Date.now(), group: s.group }))
  await Promise.all([...ops, tx.done])
}

export async function touchSynced(gid: number): Promise<void> {
  const d = await db()
  const meta = await d.get('meta', gid)
  if (meta) await d.put('meta', { ...meta, syncedAt: Date.now() })
}

// --- сессия ---

export async function saveSession(user: User, groups: Membership[], current: number | null): Promise<void> {
  await (await db()).put('session', { user, groups, current }, 'me')
}

export async function readSession() {
  return (await db()).get('session', 'me')
}

/** При выходе стираем всё: на общем компьютере данные группы не должны остаться. */
export async function clearAll(): Promise<void> {
  const d = await db()
  const names = ['session', 'meta', 'outbox', ...STORES] as const
  const tx = d.transaction(names, 'readwrite')
  await Promise.all([...names.map((n) => tx.objectStore(n).clear()), tx.done])
}

// --- личные отметки и очередь отправки ---

export async function putRead(gid: number, id: number): Promise<void> {
  await (await db()).put('reads', { gid, id })
}

export async function putMark(gid: number, deadline_id: number, done: boolean): Promise<void> {
  await (await db()).put('marks', { gid, deadline_id, done })
}

export async function enqueue(item: Omit<OutboxItem, 'id' | 'createdAt'>): Promise<void> {
  const d = await db()
  const tx = d.transaction('outbox', 'readwrite')
  // Повторная отметка того же объекта заменяет предыдущую: на сервер уйдёт
  // только последнее состояние.
  let cursor = await tx.store.openCursor()
  while (cursor) {
    if (cursor.value.path === item.path) await cursor.delete()
    cursor = await cursor.continue()
  }
  await tx.store.add({ ...item, createdAt: Date.now() })
  await tx.done
}

export async function outboxItems(): Promise<OutboxItem[]> {
  return (await db()).getAll('outbox')
}

export async function dropOutbox(id: number): Promise<void> {
  await (await db()).delete('outbox', id)
}
