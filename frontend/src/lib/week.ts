// Календарная логика: номер недели, чётность и пары на конкретные даты.

import type { Change, Deadline, Lesson } from './types'

/** Время пар по звонкам (часы и минуты от полуночи). */
export const PAIRS: { start: number; end: number }[] = [
  { start: 9 * 60, end: 10 * 60 + 30 },
  { start: 10 * 60 + 40, end: 12 * 60 + 10 },
  { start: 12 * 60 + 40, end: 14 * 60 + 10 },
  { start: 14 * 60 + 20, end: 15 * 60 + 50 },
  { start: 16 * 60 + 20, end: 17 * 60 + 50 },
  { start: 18 * 60, end: 19 * 60 + 30 },
  { start: 19 * 60 + 40, end: 21 * 60 + 10 },
]

export const DAY_START = 9 * 60
export const DAY_END = 21 * 60 + 10

export function hm(minutes: number): string {
  return `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}`
}

export function pairTime(pair: number): string {
  const p = PAIRS[pair - 1]
  return p ? `${hm(p.start)}–${hm(p.end)}` : ''
}

/** Дата без времени в формате ГГГГ-ММ-ДД по местному времени. */
export function iso(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

export function parseISO(s: string): Date {
  const [y, m, d] = s.split('-').map(Number)
  return new Date(y, m - 1, d)
}

export function addDays(d: Date, n: number): Date {
  const r = new Date(d)
  r.setDate(r.getDate() + n)
  return r
}

/** 1 — понедельник … 7 — воскресенье. */
export function weekday(d: Date): number {
  return ((d.getDay() + 6) % 7) + 1
}

export function mondayOf(d: Date): Date {
  const r = new Date(d.getFullYear(), d.getMonth(), d.getDate())
  return addDays(r, 1 - weekday(r))
}

export function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}

/** Номер учебной недели: неделя, в которую попадает начало семестра, — первая. */
export function weekNumber(termStart: string, d: Date): number {
  const first = mondayOf(parseISO(termStart))
  const days = Math.round((mondayOf(d).getTime() - first.getTime()) / 86_400_000)
  return Math.floor(days / 7) + 1
}

export function parityOf(termStart: string, d: Date): 'odd' | 'even' {
  return weekNumber(termStart, d) % 2 === 1 ? 'odd' : 'even'
}

/** Занятие в конкретный день с учётом разовых изменений. */
export interface Occurrence {
  key: string
  lesson: Lesson
  date: string
  pair: number
  room: string
  status: 'normal' | 'cancelled' | 'room' | 'moved-out' | 'moved-in'
  change?: Change
}

/**
 * Собирает занятия на день. Постоянное расписание фильтруется по чётности
 * недели, затем поверх него накладываются изменения: отмена, смена
 * аудитории, перенос (исходная пара помечается, на новом месте появляется копия).
 */
export function dayOccurrences(day: Date, termStart: string, lessons: Lesson[], changes: Change[]): Occurrence[] {
  const date = iso(day)
  const wd = weekday(day)
  const parity = parityOf(termStart, day)
  const byLesson = new Map<number, Change>()
  for (const c of changes) if (c.date === date) byLesson.set(c.lesson_id, c)

  const out: Occurrence[] = []
  for (const l of lessons) {
    if (l.weekday !== wd || (l.parity !== 'all' && l.parity !== parity)) continue
    const c = byLesson.get(l.id)
    const occ: Occurrence = { key: `${l.id}@${date}`, lesson: l, date, pair: l.pair, room: l.room, status: 'normal', change: c }
    if (c?.action === 'cancel') occ.status = 'cancelled'
    if (c?.action === 'room') {
      occ.status = 'room'
      occ.room = c.new_room
    }
    if (c?.action === 'move') occ.status = 'moved-out'
    out.push(occ)
  }
  const ids = new Map(lessons.map((l) => [l.id, l]))
  for (const c of changes) {
    if (c.action !== 'move' || c.new_date !== date || !c.new_pair) continue
    const l = ids.get(c.lesson_id)
    if (!l) continue
    out.push({ key: `${l.id}@${date}#${c.id}`, lesson: l, date, pair: c.new_pair, room: c.new_room || l.room, status: 'moved-in', change: c })
  }
  return out.sort((a, b) => a.pair - b.pair || a.lesson.subject.localeCompare(b.lesson.subject, 'ru'))
}

export function deadlinesOn(day: Date, deadlines: Deadline[]): Deadline[] {
  return deadlines.filter((d) => sameDay(new Date(d.due_at), day))
}
