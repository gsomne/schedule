<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { state, isStarosta } from '../lib/store'
import { DAY_END, DAY_START, PAIRS, dayOccurrences, deadlinesOn, hm, parseISO, sameDay, weekday, type Occurrence } from '../lib/week'
import { KIND_LABEL, WEEKDAYS, WEEKDAYS_SHORT } from '../lib/format'
import type { Deadline } from '../lib/types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ days: Date[] }>()
const emit = defineEmits<{
  select: [occ: Occurrence]
  create: [preset: { weekday: number; pair: number }]
  pickDay: [d: Date]
  deadline: [d: Deadline]
}>()

/** Пикселей на минуту: час занимает 52 px. */
const K = 52 / 60
const height = (DAY_END - DAY_START) * K

const now = ref(new Date())
const timer = window.setInterval(() => (now.value = new Date()), 60_000)
onBeforeUnmount(() => clearInterval(timer))

const columns = computed(() =>
  props.days.map((d) => ({
    date: d,
    today: sameDay(d, now.value),
    items: state.group ? dayOccurrences(d, state.group.term_start, state.lessons, state.changes) : [],
    deadlines: deadlinesOn(d, state.deadlines),
  })),
)

const hasDeadlines = computed(() => columns.value.some((c) => c.deadlines.length > 0))

const nowTop = computed(() => {
  const m = now.value.getHours() * 60 + now.value.getMinutes()
  return m >= DAY_START && m <= DAY_END ? (m - DAY_START) * K : null
})

function top(pair: number) {
  return (PAIRS[pair - 1]!.start - DAY_START) * K
}

const pairHeight = 90 * K

function short(occ: Occurrence): string {
  const kind = { lecture: 'Лекция', practice: 'Практика', lab: 'Лаба' }[occ.lesson.kind]
  return [kind, occ.room].filter(Boolean).join(' · ')
}

function statusText(occ: Occurrence): string {
  const c = occ.change
  switch (occ.status) {
    case 'cancelled':
      return 'Отменена'
    case 'room':
      return `Аудитория ${occ.room}`
    case 'moved-out': {
      if (!c?.new_date || !c.new_pair) return 'Перенесена'
      const d = parseISO(c.new_date)
      return `На ${WEEKDAYS_SHORT[weekday(d) - 1]!.toLowerCase()}, ${c.new_pair} пару`
    }
    case 'moved-in':
      return 'Перенос'
    default:
      return ''
  }
}

function label(occ: Occurrence): string {
  const s = statusText(occ)
  return `${occ.pair} пара, ${hm(PAIRS[occ.pair - 1]!.start)}. ${occ.lesson.subject}. ${KIND_LABEL[occ.lesson.kind]}, ${occ.room || 'аудитория не указана'}${s ? '. ' + s : ''}`
}

/** Щелчок по пустому месту в колонке: староста создаёт пару в этом слоте. */
function onColumnClick(e: MouseEvent, d: Date) {
  if (!isStarosta.value || weekday(d) === 7) return
  const rect = (e.currentTarget as HTMLElement).getBoundingClientRect()
  const minute = DAY_START + (e.clientY - rect.top) / K
  const idx = PAIRS.findIndex((p) => minute >= p.start - 5 && minute <= p.end + 5)
  if (idx >= 0) emit('create', { weekday: weekday(d), pair: idx + 1 })
}
</script>

<template>
  <div class="grid" :class="{ single: days.length === 1 }" :style="{ '--cols': days.length }">
    <div class="head" role="row">
      <div class="gutter-head" />
      <div v-for="c in columns" :key="c.date.getTime()" class="day-head" :class="{ today: c.today }">
        <span class="dow">{{ days.length === 1 ? WEEKDAYS[weekday(c.date) - 1] : WEEKDAYS_SHORT[weekday(c.date) - 1] }}</span>
        <button
          type="button"
          class="date"
          :aria-label="`Открыть ${c.date.toLocaleDateString('ru-RU', { weekday: 'long', day: 'numeric', month: 'long' })}`"
          @click="emit('pickDay', c.date)"
        >
          {{ c.date.getDate() }}
        </button>
      </div>
    </div>

    <div v-if="hasDeadlines" class="allday">
      <div class="gutter-head allday-label">сроки</div>
      <div v-for="c in columns" :key="c.date.getTime()" class="allday-cell">
        <button v-for="d in c.deadlines" :key="d.id" type="button" class="deadline-chip" :class="{ done: state.marks.get(d.id) }" @click="emit('deadline', d)">
          <AppIcon :name="state.marks.get(d.id) ? 'task_alt' : 'assignment'" :size="16" />
          <span>{{ d.title }}</span>
        </button>
      </div>
    </div>

    <div class="body">
      <div class="gutter" :style="{ height: `${height}px` }">
        <div v-for="(p, i) in PAIRS" :key="i" class="pair-label" :style="{ top: `${top(i + 1)}px`, height: `${pairHeight}px` }">
          <span class="pair-n">{{ i + 1 }}</span>
          <span class="pair-t">{{ hm(p.start) }}</span>
        </div>
      </div>
      <div
        v-for="c in columns"
        :key="c.date.getTime()"
        class="col"
        :class="{ today: c.today, starosta: isStarosta }"
        :style="{ height: `${height}px` }"
        @click.self="onColumnClick($event, c.date)"
      >
        <div v-for="(_, i) in PAIRS" :key="i" class="slot" :style="{ top: `${top(i + 1)}px`, height: `${pairHeight}px` }" aria-hidden="true" />
        <button
          v-for="occ in c.items"
          :key="occ.key"
          type="button"
          class="event"
          :class="[occ.lesson.kind, occ.status]"
          :style="{ top: `${top(occ.pair)}px`, height: `${pairHeight - 2}px` }"
          :aria-label="label(occ)"
          @click="emit('select', occ)"
        >
          <span class="ev-title">{{ occ.lesson.subject }}</span>
          <span class="ev-meta">{{ short(occ) }}</span>
          <span v-if="statusText(occ)" class="ev-status">
            <AppIcon :name="occ.status === 'cancelled' ? 'event_busy' : occ.status === 'room' ? 'meeting_room' : 'swap_horiz'" :size="14" />
            {{ statusText(occ) }}
          </span>
        </button>
        <div v-if="c.today && nowTop !== null" class="now" :style="{ top: `${nowTop}px` }" aria-hidden="true" />
        <p v-if="!c.items.length && weekday(c.date) === 7 && days.length === 1" class="rest">В воскресенье пар нет</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.grid {
  --gutter: 56px;
  min-width: calc(var(--gutter) + var(--cols) * 104px);
}

.grid.single {
  min-width: 0;
}

.head,
.allday,
.body {
  display: grid;
  grid-template-columns: var(--gutter) repeat(var(--cols), minmax(0, 1fr));
}

.head {
  position: sticky;
  top: 0;
  z-index: 3;
  background: var(--surface);
  padding-top: 8px;
}

.day-head {
  display: grid;
  justify-items: center;
  gap: 2px;
  padding-bottom: 8px;
  border-left: 1px solid transparent;
}

.single .head {
  display: none;
}

.dow {
  font-size: 11px;
  line-height: 16px;
  font-weight: 500;
  letter-spacing: 0.8px;
  text-transform: uppercase;
  color: var(--on-surface-variant);
}

.date {
  width: 44px;
  height: 44px;
  border: 0;
  border-radius: 50%;
  background: transparent;
  font-size: 24px;
  line-height: 32px;
}

.date:hover {
  background: rgb(27 27 33 / 0.08);
}

.today .dow {
  color: var(--primary);
}

.today .date {
  background: var(--primary);
  color: var(--on-primary);
}

.allday {
  border-bottom: 1px solid var(--outline-variant);
  padding-bottom: 4px;
}

.allday-label {
  font-size: 10px;
  color: var(--on-surface-variant);
  text-align: right;
  padding-right: 8px;
  align-self: center;
}

.allday-cell {
  display: grid;
  gap: 2px;
  padding: 0 4px;
  align-content: start;
  min-width: 0;
}

.deadline-chip {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  height: 24px;
  padding: 0 6px;
  border: 0;
  border-radius: 6px;
  background: var(--error-container);
  color: var(--on-error-container);
  font-size: 12px;
  font-weight: 500;
  text-align: left;
}

.deadline-chip span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.deadline-chip.done {
  background: var(--surface-high);
  color: var(--on-surface-variant);
}

.deadline-chip.done span {
  text-decoration: line-through;
}

.body {
  position: relative;
  border-top: 1px solid var(--outline-variant);
  margin-top: -1px;
}

.gutter {
  position: relative;
}

.pair-label {
  position: absolute;
  right: 8px;
  display: grid;
  justify-items: end;
  align-content: start;
  padding-top: 4px;
  color: var(--on-surface-variant);
}

.pair-n {
  font-size: 15px;
  line-height: 20px;
  font-weight: 600;
  color: var(--on-surface);
}

.pair-t {
  font-size: 11px;
  line-height: 14px;
}

.col {
  position: relative;
  border-left: 1px solid var(--outline-variant);
}

.col.starosta {
  cursor: copy;
}

.slot {
  position: absolute;
  left: 0;
  right: 0;
  border-top: 1px solid var(--outline-variant);
  border-bottom: 1px dashed var(--surface-high);
  pointer-events: none;
}

.event {
  position: absolute;
  left: 3px;
  right: 6px;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 1px;
  padding: 4px 8px 4px 10px;
  overflow: hidden;
  border: 0;
  border-radius: var(--radius-s);
  text-align: left;
  font-size: 12px;
  line-height: 16px;
  cursor: pointer;
  box-shadow: inset 4px 0 0 var(--bar);
  transition: box-shadow 150ms var(--ease);
}

.event:hover {
  box-shadow: inset 4px 0 0 var(--bar), var(--elev-2);
  z-index: 2;
}

.event.lecture {
  --bar: var(--lecture-bar);
  background: var(--lecture-bg);
  color: var(--lecture-fg);
}

.event.practice {
  --bar: var(--practice-bar);
  background: var(--practice-bg);
  color: var(--practice-fg);
}

.event.lab {
  --bar: var(--lab-bar);
  background: var(--lab-bg);
  color: var(--lab-fg);
}

.ev-title {
  font-weight: 600;
  font-size: 13px;
  line-height: 17px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.ev-meta {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.ev-status {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  margin-top: auto;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
}

.event.cancelled {
  --bar: var(--outline);
  background: var(--surface-container);
  color: var(--on-surface-variant);
}

.event.cancelled .ev-title {
  text-decoration: line-through;
}

.event.cancelled .ev-status {
  color: var(--error);
}

.event.moved-out {
  --bar: var(--outline);
  background: var(--surface);
  color: var(--on-surface-variant);
  outline: 1px dashed var(--outline);
  outline-offset: -1px;
}

.event.room .ev-status {
  background: var(--surface);
  border-radius: 4px;
  padding: 0 4px;
  align-self: flex-start;
}

.now {
  position: absolute;
  left: -1px;
  right: 0;
  z-index: 2;
  height: 2px;
  background: var(--now);
  pointer-events: none;
}

.now::before {
  content: '';
  position: absolute;
  left: -6px;
  top: -5px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--now);
}

.rest {
  position: absolute;
  inset: 40px 16px auto;
  text-align: center;
  color: var(--on-surface-variant);
}

.single .event {
  font-size: 13px;
  padding: 6px 12px 6px 14px;
}

.single .ev-title {
  font-size: 15px;
  line-height: 20px;
}
</style>
