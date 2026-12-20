// Форматирование дат, чисел и слов.

const MONTHS_GEN = ['января', 'февраля', 'марта', 'апреля', 'мая', 'июня', 'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря']
const MONTHS = ['Январь', 'Февраль', 'Март', 'Апрель', 'Май', 'Июнь', 'Июль', 'Август', 'Сентябрь', 'Октябрь', 'Ноябрь', 'Декабрь']
export const WEEKDAYS_SHORT = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']
export const WEEKDAYS = ['Понедельник', 'Вторник', 'Среда', 'Четверг', 'Пятница', 'Суббота', 'Воскресенье']
export const WEEKDAYS_ACC = ['понедельник', 'вторник', 'среду', 'четверг', 'пятницу', 'субботу', 'воскресенье']

/** Выбирает форму слова: plural(5, 'пара', 'пары', 'пар'). */
export function plural(n: number, one: string, few: string, many: string): string {
  const m10 = n % 10
  const m100 = n % 100
  if (m10 === 1 && m100 !== 11) return one
  if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return few
  return many
}

export function monthTitle(d: Date): string {
  return `${MONTHS[d.getMonth()]} ${d.getFullYear()}`
}

export function dayMonth(d: Date): string {
  return `${d.getDate()} ${MONTHS_GEN[d.getMonth()]}`
}

/** «14 – 20 декабря 2026» или «29 декабря – 4 января 2027». */
export function rangeTitle(from: Date, to: Date): string {
  if (from.getMonth() === to.getMonth()) return `${from.getDate()} – ${to.getDate()} ${MONTHS_GEN[to.getMonth()]} ${to.getFullYear()}`
  const left = from.getFullYear() === to.getFullYear() ? dayMonth(from) : `${dayMonth(from)} ${from.getFullYear()}`
  return `${left} – ${dayMonth(to)} ${to.getFullYear()}`
}

export function time(d: Date): string {
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

/** «сегодня, 14:05», «вчера, 21:05», «12 декабря». */
export function when(isoString: string, now = new Date()): string {
  const d = new Date(isoString)
  const days = Math.round((startOf(now) - startOf(d)) / 86_400_000)
  if (days === 0) return `сегодня, ${time(d)}`
  if (days === 1) return `вчера, ${time(d)}`
  if (d.getFullYear() === now.getFullYear()) return dayMonth(d)
  return `${dayMonth(d)} ${d.getFullYear()}`
}

function startOf(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
}

/** Срок относительно сегодняшнего дня: «завтра, 23:59», «через 5 дней». */
export function dueText(isoString: string, now = new Date()): string {
  const d = new Date(isoString)
  const days = Math.round((startOf(d) - startOf(now)) / 86_400_000)
  const t = time(d)
  if (days === 0) return `сегодня до ${t}`
  if (days === 1) return `завтра до ${t}`
  if (days === -1) return `вчера, ${t}`
  if (days < 0) return `${-days} ${plural(-days, 'день', 'дня', 'дней')} назад`
  if (days < 7) {
    const w = WEEKDAYS_ACC[(d.getDay() + 6) % 7]!
    return `${w === 'вторник' ? 'во' : 'в'} ${w} до ${t}`
  }
  return `${dayMonth(d)}, ${t}`
}

export function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join('')
}

/** Устойчивый цвет аватара по имени (из набора с достаточным контрастом). */
const AVATAR = ['#4355b9', '#006a60', '#8b5000', '#7d5260', '#4f6354', '#6b4fa0', '#a23c2f', '#00658f']
export function avatarColor(name: string): string {
  let h = 0
  for (const ch of name) h = (h * 31 + ch.codePointAt(0)!) >>> 0
  return AVATAR[h % AVATAR.length]!
}

export const KIND_LABEL = { lecture: 'Лекция', practice: 'Практика', lab: 'Лабораторная' } as const
export const PARITY_LABEL = { all: 'Каждую неделю', odd: 'По нечётным', even: 'По чётным' } as const
