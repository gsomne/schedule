<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ui } from '../lib/ui'
import { state } from '../lib/store'
import { addDays, iso, mondayOf, sameDay, weekNumber } from '../lib/week'
import { WEEKDAYS_SHORT, monthTitle } from '../lib/format'
import AppIcon from './AppIcon.vue'

const shown = ref(new Date(ui.date.getFullYear(), ui.date.getMonth(), 1))
watch(
  () => ui.date,
  (d) => (shown.value = new Date(d.getFullYear(), d.getMonth(), 1)),
)

const today = new Date()

// Шесть недель, начиная с понедельника недели, в которую попадает 1-е число.
const weeks = computed(() => {
  const start = mondayOf(shown.value)
  return Array.from({ length: 6 }, (_, w) => {
    const days = Array.from({ length: 7 }, (_, i) => addDays(start, w * 7 + i))
    const n = state.group ? weekNumber(state.group.term_start, days[0]!) : 0
    return { n, days }
  })
})

const selectedWeek = computed(() => iso(mondayOf(ui.date)))

function move(delta: number) {
  shown.value = new Date(shown.value.getFullYear(), shown.value.getMonth() + delta, 1)
}
</script>

<template>
  <section class="mini" aria-label="Календарь на месяц">
    <header class="mini-head">
      <h2>{{ monthTitle(shown) }}</h2>
      <button type="button" class="icon-btn small" aria-label="Предыдущий месяц" @click="move(-1)"><AppIcon name="chevron_left" :size="20" /></button>
      <button type="button" class="icon-btn small" aria-label="Следующий месяц" @click="move(1)"><AppIcon name="chevron_right" :size="20" /></button>
    </header>
    <table class="mini-grid">
      <thead>
        <tr>
          <th scope="col" class="wk" title="Учебная неделя">Н</th>
          <th v-for="d in WEEKDAYS_SHORT" :key="d" scope="col">{{ d[0] }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="w in weeks" :key="w.days[0]!.getTime()" :class="{ current: iso(w.days[0]!) === selectedWeek && ui.mode === 'week' }">
          <td class="wk">{{ w.n > 0 && w.n < 30 ? w.n : '' }}</td>
          <td v-for="d in w.days" :key="d.getTime()">
            <button
              type="button"
              class="day"
              :class="{ other: d.getMonth() !== shown.getMonth(), today: sameDay(d, today), selected: sameDay(d, ui.date) }"
              :aria-label="d.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })"
              :aria-current="sameDay(d, today) ? 'date' : undefined"
              @click="ui.date = d"
            >
              {{ d.getDate() }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<style scoped>
.mini {
  padding: 0 8px 0 16px;
}

.mini-head {
  display: flex;
  align-items: center;
  gap: 2px;
  padding-left: 8px;
}

.mini-head h2 {
  flex: 1;
  font-size: 14px;
  font-weight: 500;
}

.icon-btn.small {
  width: 32px;
  height: 32px;
}

.mini-grid {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0 2px;
  font-size: 11px;
  text-align: center;
}

.mini-grid th {
  font-weight: 500;
  color: var(--on-surface-variant);
  height: 28px;
}

.mini-grid .wk {
  color: var(--on-surface-variant);
  font-size: 10px;
  width: 22px;
}

.mini-grid tr.current td:not(.wk) {
  background: var(--surface-high);
}

.mini-grid tr.current td:nth-child(2) {
  border-radius: 14px 0 0 14px;
}

.mini-grid tr.current td:last-child {
  border-radius: 0 14px 14px 0;
}

.day {
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: 50%;
  background: transparent;
  font-size: 11px;
  font-weight: 500;
}

.day:hover {
  background: rgb(27 27 33 / 0.08);
}

.day.other {
  color: var(--on-surface-variant);
  font-weight: 400;
}

.day.today {
  background: var(--primary);
  color: var(--on-primary);
}

.day.selected:not(.today) {
  background: var(--primary-container);
  color: var(--on-primary-container);
}
</style>
